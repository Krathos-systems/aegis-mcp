package tools

import (
	"context"
	"fmt"
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Krathos-systems/aegis-mcp/internal/aegis"
)

// Assigning people uses two administrator routes that Aegis opens to an API
// token only when it was made with "assign people". The route replaces the
// whole scope set and takes no etag, so the tool refuses unless the caller
// names the teams and role it last saw: a short race window, as with config
// create.

// AssignPeopleAllowed reports whether the account, as GET /admin/me describes
// it, may list people and set their teams and role: a token made with
// "assign people", or an administrator's session.
func AssignPeopleAllowed(me map[string]any) bool {
	token, isToken := me["api_token"].(map[string]any)
	if !isToken {
		level, _ := me["highest_level"].(string)
		return level == "administrator"
	}
	allowed, _ := token["assign_people"].(bool)
	return allowed
}

type personOut struct {
	Name  string   `json:"name"`
	Kind  string   `json:"kind,omitempty" jsonschema:"person or agent"`
	Teams []string `json:"teams"`
	Role  string   `json:"role"`
}

type peopleOut struct {
	People []personOut `json:"people"`
}

type assignIn struct {
	Person       string   `json:"person" jsonschema:"the person's name, from aegis_list_people"`
	CurrentTeams []string `json:"current_teams" jsonschema:"their teams as aegis_list_people last showed them; refused if they changed since"`
	CurrentRole  string   `json:"current_role" jsonschema:"their role as aegis_list_people last showed it, empty for none"`
	Teams        []string `json:"teams,omitempty" jsonschema:"the complete new set of teams; leave out to keep them"`
	Role         *string  `json:"role,omitempty" jsonschema:"the new role; leave out to keep it"`
}

func person(u aegis.User) personOut {
	p := personOut{Name: u.Name, Kind: u.Kind, Teams: []string{}}
	for _, s := range u.Scopes {
		switch s.Type {
		case "team":
			p.Teams = append(p.Teams, s.Value)
		case "role":
			p.Role = s.Value
		}
	}
	slices.Sort(p.Teams)
	return p
}

func (h *handlers) listPeople(ctx context.Context, _ *mcp.CallToolRequest, _ empty) (*mcp.CallToolResult, peopleOut, error) {
	users, err := h.c.Users(ctx)
	if err != nil {
		return nil, peopleOut{}, explain(err)
	}
	out := peopleOut{People: []personOut{}}
	for _, u := range users {
		out.People = append(out.People, person(u))
	}
	return nil, out, nil
}

func (h *handlers) assignPerson(ctx context.Context, _ *mcp.CallToolRequest, in assignIn) (*mcp.CallToolResult, personOut, error) {
	users, err := h.c.Users(ctx)
	if err != nil {
		return nil, personOut{}, explain(err)
	}
	i := slices.IndexFunc(users, func(u aegis.User) bool { return u.Name == in.Person })
	if i < 0 {
		return nil, personOut{}, fmt.Errorf("nobody is called %q; check the name with aegis_list_people", in.Person)
	}
	u := users[i]
	now := person(u)
	seen := slices.Clone(in.CurrentTeams)
	slices.Sort(seen)
	if !slices.Equal(now.Teams, seen) || now.Role != in.CurrentRole {
		return nil, personOut{}, fmt.Errorf("%s's teams or role changed since they were read (now teams %v, role %q); check the change still makes sense and retry with these", u.Name, now.Teams, now.Role)
	}

	want := now
	if in.Teams != nil {
		want.Teams = in.Teams
	}
	if in.Role != nil {
		want.Role = *in.Role
	}
	if err := h.checkTeamsAndRole(ctx, want.Teams, want.Role); err != nil {
		return nil, personOut{}, err
	}

	// Every other scope (a client) is kept as it is: the route replaces the whole set.
	scopes := []aegis.Scope{}
	for _, s := range u.Scopes {
		if s.Type != "team" && s.Type != "role" {
			scopes = append(scopes, s)
		}
	}
	scopes = append(scopes, scopesFor(want.Teams, want.Role)...)
	if err := h.c.SetScopes(ctx, u.ID, scopes); err != nil {
		return nil, personOut{}, explain(err)
	}
	slices.Sort(want.Teams)
	return nil, want, nil
}

// checkTeamsAndRole refuses a team or role that has no layer: Aegis stores any
// name, so a typo would deliver nothing.
func (h *handlers) checkTeamsAndRole(ctx context.Context, wantTeams []string, role string) error {
	teams, roles, err := h.teamsAndRoles(ctx)
	if err != nil {
		return err
	}
	has := func(layers []layerInfo, name string) bool {
		return slices.ContainsFunc(layers, func(l layerInfo) bool { return l.Name == name })
	}
	for _, t := range wantTeams {
		if !has(teams, t) {
			return fmt.Errorf("there is no team %q; see aegis_list_teams_and_roles, or create it with aegis_create_team_or_role", t)
		}
	}
	if role != "" && !has(roles, role) {
		return fmt.Errorf("there is no role %q; see aegis_list_teams_and_roles, or create it with aegis_create_team_or_role", role)
	}
	return nil
}

func scopesFor(teams []string, role string) []aegis.Scope {
	var scopes []aegis.Scope
	for _, t := range teams {
		scopes = append(scopes, aegis.Scope{Type: "team", Value: t})
	}
	if role != "" {
		scopes = append(scopes, aegis.Scope{Type: "role", Value: role})
	}
	return scopes
}
