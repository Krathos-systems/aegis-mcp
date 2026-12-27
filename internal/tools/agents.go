package tools

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Krathos-systems/aegis-mcp/internal/aegis"
)

// Agents are accounts for AI agents: an API key, a role and teams like a
// person's, and optionally an API token of their own. Aegis opens these routes
// to a token made with "assign people", and answers 404 for a person.

type agentIn struct {
	Name        string   `json:"name" jsonschema:"1 to 64 letters, digits, dots, underscores or hyphens"`
	Teams       []string `json:"teams" jsonschema:"at least one, from aegis_list_teams_and_roles"`
	Role        string   `json:"role" jsonschema:"from aegis_list_teams_and_roles"`
	Delivery    string   `json:"delivery,omitempty" jsonschema:"machine (the default) also covers the agent's home directory, once a person has run aegis manage there; repo writes only into repositories"`
	AccessLevel string   `json:"access_level,omitempty" jsonschema:"give it an API token at this level, so it can use the Aegis MCP server as itself; leave out when it only receives context"`
	TokenDays   int      `json:"token_days,omitempty" jsonschema:"days until the token expires, 90 when left out; never later than the token this server uses"`
}

type agentNameIn struct {
	Agent string `json:"agent" jsonschema:"the agent's name, from aegis_list_people"`
}

type agentKeyIn struct {
	Agent      string   `json:"agent" jsonschema:"the agent's name, from aegis_list_people"`
	GraceHours *float64 `json:"grace_hours,omitempty" jsonschema:"how long the old key keeps working, 24 when left out; 0 ends it now"`
}

type agentTokenIn struct {
	Agent       string `json:"agent" jsonschema:"the agent's name, from aegis_list_people"`
	AccessLevel string `json:"access_level" jsonschema:"what the agent may do in Aegis"`
	Days        int    `json:"days,omitempty" jsonschema:"days until it expires, 90 when left out; never later than the token this server uses"`
}

type agentOut struct {
	Agent string `json:"agent"`
	aegis.AgentCredentials
}

type agentDeletedOut struct {
	Deleted string `json:"deleted"`
}

func (h *handlers) createAgent(ctx context.Context, _ *mcp.CallToolRequest, in agentIn) (*mcp.CallToolResult, agentOut, error) {
	if err := h.checkTeamsAndRole(ctx, in.Teams, in.Role); err != nil {
		return nil, agentOut{}, err
	}
	made, err := h.c.CreateAgent(ctx, aegis.NewAgent{
		Name: in.Name, Scopes: scopesFor(in.Teams, in.Role), ProvisioningMode: in.Delivery,
		Level: in.AccessLevel, Days: in.TokenDays,
	})
	var se *aegis.StatusError
	if errors.As(err, &se) && se.Status == http.StatusNotFound {
		return nil, agentOut{}, errors.New("this Aegis does not have agents yet; it needs a newer version")
	}
	if err != nil {
		return nil, agentOut{}, explain(err)
	}
	return nil, agentOut{in.Name, made}, nil
}

// agentID finds an agent by name. A person of that name is refused here too, so
// the message can say so.
func (h *handlers) agentID(ctx context.Context, name string) (int, error) {
	users, err := h.c.Users(ctx)
	if err != nil {
		return 0, explain(err)
	}
	i := slices.IndexFunc(users, func(u aegis.User) bool { return u.Name == name })
	if i < 0 {
		return 0, fmt.Errorf("there is no agent %q; check the name with aegis_list_people", name)
	}
	if users[i].Kind != "agent" {
		return 0, fmt.Errorf("%s is a person, not an agent; an administrator manages people in the Aegis admin UI", name)
	}
	return users[i].ID, nil
}

func (h *handlers) newAgentKey(ctx context.Context, _ *mcp.CallToolRequest, in agentKeyIn) (*mcp.CallToolResult, agentOut, error) {
	id, err := h.agentID(ctx, in.Agent)
	if err != nil {
		return nil, agentOut{}, err
	}
	made, err := h.c.NewAgentKey(ctx, id, in.GraceHours)
	if err != nil {
		return nil, agentOut{}, explain(err)
	}
	return nil, agentOut{in.Agent, made}, nil
}

func (h *handlers) newAgentToken(ctx context.Context, _ *mcp.CallToolRequest, in agentTokenIn) (*mcp.CallToolResult, agentOut, error) {
	id, err := h.agentID(ctx, in.Agent)
	if err != nil {
		return nil, agentOut{}, err
	}
	made, err := h.c.NewAgentToken(ctx, id, in.AccessLevel, in.Days)
	if err != nil {
		return nil, agentOut{}, explain(err)
	}
	return nil, agentOut{in.Agent, made}, nil
}

func (h *handlers) deleteAgent(ctx context.Context, _ *mcp.CallToolRequest, in agentNameIn) (*mcp.CallToolResult, agentDeletedOut, error) {
	id, err := h.agentID(ctx, in.Agent)
	if err != nil {
		return nil, agentDeletedOut{}, err
	}
	if err := h.c.DeleteAgent(ctx, id); err != nil {
		return nil, agentDeletedOut{}, explain(err)
	}
	return nil, agentDeletedOut{in.Agent}, nil
}
