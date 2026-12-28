package aegis

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// Me returns the signed-in principal and its permission levels (GET /admin/me).
func (c *Client) Me(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	_, err := c.JSON(ctx, Request{Method: http.MethodGet, Path: "/admin/me"}, &out)
	return out, err
}

// Repos lists the registered repositories (GET /repos).
func (c *Client) Repos(ctx context.Context) (any, error) {
	var out any
	_, err := c.JSON(ctx, Request{Method: http.MethodGet, Path: "/repos"}, &out)
	return out, err
}

// Variables lists variables and where they are used (GET /variables).
// Secret values are never part of this response.
func (c *Client) Variables(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	_, err := c.JSON(ctx, Request{Method: http.MethodGet, Path: "/variables"}, &out)
	return out, err
}

// PreviewRole returns what one role resolves to in one repository
// (GET /admin/preview/role), for harness, or Claude Code when it is "".
func (c *Client) PreviewRole(ctx context.Context, role, repo, harness string) (map[string]any, error) {
	q := url.Values{"role": {role}, "repo": {repo}}
	if harness != "" {
		q.Set("harness", harness)
	}
	var out map[string]any
	_, err := c.JSON(ctx, Request{
		Method: http.MethodGet,
		Path:   "/admin/preview/role",
		Query:  q,
	}, &out)
	return out, err
}

// Scope is one of a person's delivery scopes: type "team", "role" or "client".
type Scope struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// User is a person or an agent who receives context, as GET /users lists them.
// Kind is "person" or "agent"; an Aegis without agents leaves it out.
type User struct {
	ID     int     `json:"id"`
	Name   string  `json:"name"`
	Kind   string  `json:"kind"`
	Scopes []Scope `json:"scopes"`
}

// Users lists the people who receive context (GET /users). A token reaches it
// only when made with "assign people".
func (c *Client) Users(ctx context.Context) ([]User, error) {
	var out []User
	_, err := c.JSON(ctx, Request{Method: http.MethodGet, Path: "/users"}, &out)
	return out, err
}

// SetScopes replaces a person's whole scope set (PATCH /users/<id>/scopes).
func (c *Client) SetScopes(ctx context.Context, id int, scopes []Scope) error {
	_, err := c.SendJSON(ctx, Request{Method: http.MethodPatch, Path: "/users/" + strconv.Itoa(id) + "/scopes"},
		map[string]any{"scopes": scopes}, nil)
	return err
}

// AgentCredentials is what Aegis returns when it makes a key or a token for an
// agent. Neither can be read again.
type AgentCredentials struct {
	APIKey         string `json:"api_key,omitempty" jsonschema:"the agent's API key, for the aegis CLI on its machine"`
	Token          string `json:"token,omitempty" jsonschema:"the agent's API token, for the Aegis MCP server it runs"`
	TokenExpiresAt string `json:"token_expires_at,omitempty"`
}

// NewAgent is the body of POST /agents. Without a level the agent gets no token.
type NewAgent struct {
	Name             string  `json:"name"`
	Scopes           []Scope `json:"scopes"`
	ProvisioningMode string  `json:"provisioning_mode,omitempty"`
	Level            string  `json:"level,omitempty"`
	Days             int     `json:"days,omitempty"`
}

// CreateAgent makes an agent (POST /agents).
func (c *Client) CreateAgent(ctx context.Context, a NewAgent) (AgentCredentials, error) {
	var out AgentCredentials
	_, err := c.SendJSON(ctx, Request{Method: http.MethodPost, Path: "/agents"}, a, &out)
	return out, err
}

// NewAgentKey replaces an agent's API key (POST /agents/<id>/key). The old one
// works for graceHours more, or for Aegis's default when it is nil.
func (c *Client) NewAgentKey(ctx context.Context, id int, graceHours *float64) (AgentCredentials, error) {
	body := map[string]any{}
	if graceHours != nil {
		body["grace_hours"] = *graceHours
	}
	var out AgentCredentials
	_, err := c.SendJSON(ctx, Request{Method: http.MethodPost, Path: "/agents/" + strconv.Itoa(id) + "/key"}, body, &out)
	return out, err
}

// NewAgentToken gives an agent a token and ends the one it had (POST /agents/<id>/token).
func (c *Client) NewAgentToken(ctx context.Context, id int, level string, days int) (AgentCredentials, error) {
	body := map[string]any{"level": level}
	if days != 0 {
		body["days"] = days
	}
	var out AgentCredentials
	_, err := c.SendJSON(ctx, Request{Method: http.MethodPost, Path: "/agents/" + strconv.Itoa(id) + "/token"}, body, &out)
	return out, err
}

// DeleteAgent deletes an agent (DELETE /agents/<id>).
func (c *Client) DeleteAgent(ctx context.Context, id int) error {
	_, err := c.JSON(ctx, Request{Method: http.MethodDelete, Path: "/agents/" + strconv.Itoa(id)}, nil)
	return err
}
