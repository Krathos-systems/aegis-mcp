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

// User is a person who receives context, as GET /users lists them.
type User struct {
	ID     int     `json:"id"`
	Name   string  `json:"name"`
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
