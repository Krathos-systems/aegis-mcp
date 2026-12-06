package tools

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

const usersJSON = `[{"id":7,"name":"ada","scopes":[{"type":"client","value":"acme"},{"type":"team","value":"pay"},{"type":"role","value":"fe"}]},{"id":8,"name":"bo","scopes":[]}]`

// peopleAegis serves the layers of layersFake (teams: pay; roles: fe, qa),
// the users above, and records the last scopes PATCH body.
type peopleAegis struct {
	routes
	patched string
}

func newPeopleAegis(patch int) *peopleAegis {
	return &peopleAegis{routes: routes{
		"GET /api/users":            {200, usersJSON},
		"PATCH /api/users/7/scopes": {patch, `{"message":"scopes updated","error":"a user must belong to at least one team"}`},
		"GET /api/content/files":    {200, `["teams/pay/claude/CLAUDE.md","roles/fe/claude/CLAUDE.md","repos/app/roles/qa/claude/CLAUDE.md"]`},
		"GET /api/config/files":     {200, `[]`},
	}}
}

func (p *peopleAegis) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPatch {
		data, _ := io.ReadAll(r.Body)
		p.patched = string(data)
	}
	p.routes.ServeHTTP(w, r)
}

func TestAssignPeopleAllowed(t *testing.T) {
	for me, want := range map[string]bool{
		`{"highest_level":"administrator","api_token":null}`:                    true,
		`{"highest_level":"editor","api_token":null}`:                           false,
		`{"highest_level":"administrator","api_token":{"id":"a"}}`:              false,
		`{"highest_level":"administrator","api_token":{"assign_people":false}}`: false,
		`{"highest_level":"administrator","api_token":{"assign_people":true}}`:  true,
	} {
		var m map[string]any
		json.Unmarshal([]byte(me), &m)
		if got := AssignPeopleAllowed(m); got != want {
			t.Errorf("%s: %v", me, got)
		}
	}
}

func TestPeopleToolsOnlyWithTheOption(t *testing.T) {
	cases := []struct {
		opts       Options
		list, edit bool
	}{
		{Options{}, false, false},
		{Options{AssignPeople: true}, true, true},
		{Options{AssignPeople: true, ReadOnly: true}, true, false},
	}
	for _, c := range cases {
		names := toolNames(t, connectWith(t, routes{}, "x", c.opts))
		if slices.Contains(names, "aegis_list_people") != c.list || slices.Contains(names, "aegis_assign_person") != c.edit {
			t.Errorf("%+v: %v", c.opts, names)
		}
	}
}

func TestListPeople(t *testing.T) {
	cs := connectWith(t, newPeopleAegis(200), "x", Options{AssignPeople: true})
	out, text, isErr := call(t, cs, "aegis_list_people", nil)
	if isErr {
		t.Fatal(text)
	}
	if got := fmt.Sprint(out["people"]); got != "[map[name:ada role:fe teams:[pay]] map[name:bo role: teams:[]]]" {
		t.Errorf("people %s", got)
	}

	cs = connectWith(t, failing(401, `{"error":"an API token cannot be used for this"}`), "x", Options{AssignPeople: true})
	if _, text, isErr := call(t, cs, "aegis_list_people", nil); !isErr || !strings.Contains(text, "assign people") {
		t.Errorf("refusal: %s", text)
	}
}

func TestAssignPerson(t *testing.T) {
	fake := newPeopleAegis(200)
	cs := connectWith(t, fake, "x", Options{AssignPeople: true})
	out, text, isErr := call(t, cs, "aegis_assign_person", map[string]any{
		"person": "ada", "current_teams": []string{"pay"}, "current_role": "fe", "role": "qa",
	})
	if isErr {
		t.Fatal(text)
	}
	if fmt.Sprint(out) != "map[name:ada role:qa teams:[pay]]" {
		t.Errorf("out %v", out)
	}
	// The client scope is kept; only the role changed.
	if fake.patched != `{"scopes":[{"type":"client","value":"acme"},{"type":"team","value":"pay"},{"type":"role","value":"qa"}]}` {
		t.Errorf("patched %s", fake.patched)
	}
}

func TestAssignPersonRefusals(t *testing.T) {
	base := map[string]any{"person": "ada", "current_teams": []string{"pay"}, "current_role": "fe"}
	with := func(kv ...any) map[string]any {
		m := map[string]any{}
		for k, v := range base {
			m[k] = v
		}
		for i := 0; i+1 < len(kv); i += 2 {
			m[kv[i].(string)] = kv[i+1]
		}
		return m
	}
	cases := []struct {
		name    string
		h       http.Handler
		args    map[string]any
		want    string
		patched bool
	}{
		{"users", failing(401, `{"error":"an API token cannot be used for this"}`), base, "assign people", false},
		{"nobody", newPeopleAegis(200), with("person", "cy"), "nobody is called", false},
		{"stale teams", newPeopleAegis(200), with("current_teams", []string{}), "changed since", false},
		{"stale role", newPeopleAegis(200), with("current_role", ""), "changed since", false},
		{"no team", newPeopleAegis(200), with("teams", []string{"pay", "ops"}), `no team "ops"`, false},
		{"no role", newPeopleAegis(200), with("role", "ops"), `no role "ops"`, false},
		{"layers", routes{"GET /api/users": {200, usersJSON}}, base, "refused", false},
		{"server rule", newPeopleAegis(400), with("teams", []string{}, "role", ""), "at least one team", true},
	}
	for _, c := range cases {
		cs := connectWith(t, c.h, "x", Options{AssignPeople: true})
		_, text, isErr := call(t, cs, "aegis_assign_person", c.args)
		if !isErr || !strings.Contains(text, c.want) {
			t.Errorf("%s: %v %s", c.name, isErr, text)
		}
		if p, ok := c.h.(*peopleAegis); ok && (p.patched != "") != c.patched {
			t.Errorf("%s: patched %q", c.name, p.patched)
		}
	}
}
