package tools

import (
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

const agentJSON = `{"id":9,"api_key":"aeg_k","token":"aegt_t","token_expires_at":"2027-01-01T00:00:00Z"}`

// agentsAegis records the last request that changed something.
type agentsAegis struct {
	routes
	sent string
}

func (a *agentsAegis) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		data, _ := io.ReadAll(r.Body)
		a.sent = strings.TrimSpace(r.Method + " " + r.URL.Path + " " + string(data))
	}
	a.routes.ServeHTTP(w, r)
}

// newAgentsAegis has the teams and roles of newPeopleAegis, the person ada and
// the agent bot. status answers every change to an agent.
func newAgentsAegis(status int, body string) *agentsAegis {
	return &agentsAegis{routes: routes{
		"GET /api/users":           {200, `[{"id":7,"name":"ada","kind":"person","scopes":[]},{"id":9,"name":"bot","kind":"agent","scopes":[{"type":"role","value":"fe"}]}]`},
		"GET /api/content/files":   {200, `["teams/pay/common/CLAUDE.md","roles/fe/common/CLAUDE.md"]`},
		"GET /api/config/files":    {200, `[]`},
		"POST /api/agents":         {status, body},
		"POST /api/agents/9/key":   {status, body},
		"POST /api/agents/9/token": {status, body},
		"DELETE /api/agents/9":     {status, body},
	}}
}

var agentCalls = []struct {
	tool string
	args map[string]any
	sent string
}{
	{"aegis_create_agent", map[string]any{"name": "bot2", "teams": []string{"pay"}, "role": "fe", "access_level": "editor", "delivery": "repo"},
		`POST /api/agents {"name":"bot2","scopes":[{"type":"team","value":"pay"},{"type":"role","value":"fe"}],"provisioning_mode":"repo","level":"editor"}`},
	{"aegis_new_agent_key", map[string]any{"agent": "bot", "grace_hours": 0}, `POST /api/agents/9/key {"grace_hours":0}`},
	{"aegis_new_agent_token", map[string]any{"agent": "bot", "access_level": "collaborator"}, `POST /api/agents/9/token {"level":"collaborator"}`},
	{"aegis_delete_agent", map[string]any{"agent": "bot"}, `DELETE /api/agents/9`},
}

func TestAgentTools(t *testing.T) {
	for _, c := range agentCalls {
		fake := newAgentsAegis(200, agentJSON)
		out, text, isErr := call(t, connectWith(t, fake, "x", Options{AssignPeople: true}), c.tool, c.args)
		if isErr || fake.sent != c.sent {
			t.Errorf("%s: sent %s, got %s", c.tool, fake.sent, text)
		}
		if c.tool != "aegis_delete_agent" && (out["api_key"] != "aeg_k" || out["token"] != "aegt_t") {
			t.Errorf("%s: %v", c.tool, out)
		}
	}
}

func TestAgentToolsRefusals(t *testing.T) {
	for _, c := range agentCalls {
		cs := connectWith(t, newAgentsAegis(402, `{"error":"no room"}`), "x", Options{AssignPeople: true})
		if _, text, isErr := call(t, cs, c.tool, c.args); !isErr || !strings.Contains(text, "no room") {
			t.Errorf("%s: %s", c.tool, text)
		}
		if c.tool == "aegis_create_agent" {
			continue
		}
		for name, want := range map[string]string{"ada": "is a person", "nobody": "there is no agent"} {
			fake := newAgentsAegis(200, agentJSON)
			args := map[string]any{"agent": name}
			if c.tool == "aegis_new_agent_token" {
				args["access_level"] = "editor"
			}
			_, text, isErr := call(t, connectWith(t, fake, "x", Options{AssignPeople: true}), c.tool, args)
			if !isErr || !strings.Contains(text, want) || fake.sent != "" {
				t.Errorf("%s %s: sent %q, %s", c.tool, name, fake.sent, text)
			}
		}
	}

	cs := connectWith(t, failing(401, `{"error":"an API token cannot be used for this"}`), "x", Options{AssignPeople: true})
	if _, text, isErr := call(t, cs, "aegis_delete_agent", map[string]any{"agent": "bot"}); !isErr || !strings.Contains(text, "assign people") {
		t.Errorf("list refused: %s", text)
	}
}

func TestCreateAgentRefusals(t *testing.T) {
	for want, change := range map[string]map[string]any{
		"not available":  {},
		`no role "typo"`: {"role": "typo"},
		`no team "typo"`: {"teams": []string{"typo"}},
		"administrator":  {"access_level": "administrator"},
	} {
		args := map[string]any{"name": "bot2", "teams": []string{"pay"}, "role": "fe"}
		for k, v := range change {
			args[k] = v
		}
		cs := connectWith(t, newAgentsAegis(404, `{}`), "x", Options{AssignPeople: true})
		if _, text, isErr := call(t, cs, "aegis_create_agent", args); !isErr || !strings.Contains(text, want) {
			t.Errorf("%s: %s", want, text)
		}
	}
}

func TestAgentToolsOnlyWithTheOption(t *testing.T) {
	for opts, want := range map[Options]bool{
		{}:                                   false,
		{AssignPeople: true}:                 true,
		{AssignPeople: true, ReadOnly: true}: false,
	} {
		names := toolNames(t, connectWith(t, routes{}, "x", opts))
		for _, c := range agentCalls {
			if slices.Contains(names, c.tool) != want {
				t.Errorf("%+v %s: %v", opts, c.tool, !want)
			}
		}
	}
}

func TestListPeopleTellsAgentsApart(t *testing.T) {
	out, _, _ := call(t, connectWith(t, newAgentsAegis(200, ""), "x", Options{AssignPeople: true}), "aegis_list_people", nil)
	if got := fmt.Sprint(out["people"]); !strings.Contains(got, "kind:agent name:bot") || !strings.Contains(got, "kind:person name:ada") {
		t.Errorf("people %s", got)
	}
}
