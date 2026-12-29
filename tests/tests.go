// Package tests holds the feature-test helpers.
package tests

import (
	"encoding/json"
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

const (
	AdminEmail    = "admin@example.com"
	AdminPassword = "Admin@12345"
	UserPassword  = "Passw0rd123"
)

// Body is a decoded JSON response body.
type Body map[string]any

// Result is "data.result" of an API envelope.
func (b Body) Result() any { return b.data()["result"] }

// ResultMap is "data.result" as an object.
func (b Body) ResultMap() map[string]any {
	result, _ := b.Result().(map[string]any)

	return result
}

// ResultList is "data.result" as an array.
func (b Body) ResultList() []any {
	result, _ := b.Result().([]any)

	return result
}

func (b Body) data() map[string]any {
	data, _ := b["data"].(map[string]any)

	return data
}

// Pagination is "data.pagination".
func (b Body) Pagination() map[string]any {
	pagination, _ := b.data()["pagination"].(map[string]any)

	return pagination
}

// Errors is "data.errors".
func (b Body) Errors() map[string]any {
	errs, _ := b.data()["errors"].(map[string]any)

	return errs
}

func (b Body) Message() string {
	message, _ := b["message"].(string)

	return message
}

// StatusCode is the envelope's "status_code".
func (b Body) StatusCode() int {
	code, _ := b["status_code"].(float64)

	return int(code)
}

func (b Body) String(key string) string {
	value, _ := b.ResultMap()[key].(string)

	return value
}

// API drives the application over HTTP with a fresh, rolled-back database per test.
type API struct {
	t      testing.TB
	client *laraveltest.Client
}

// New boots the application with the RBAC seed data (roles, permissions, admin) in place.
func New(t testing.TB, with ...laraveltest.Option) *API {
	t.Helper()

	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":           "testing",
			"APP_DEBUG":         "true",
			"BCRYPT_ROUNDS":     "4",
			"CACHE_STORE":       "memory",
			"OTEL_SDK_DISABLED": "true",
			"QUEUE_CONNECTION":  "sync",
			"SESSION_DRIVER":    "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	client := laraveltest.New(t, bootstrap.Options(), with...)
	client.Seed("rbac")

	return &API{t: t, client: client}
}

// Do sends one request and returns the status, headers and decoded body.
func (a *API) Do(method, path, token string, body any) (int, http.Header, Body) {
	a.t.Helper()

	client := a.client
	if token != "" {
		client = client.WithToken(token)
	}

	var (
		status int
		header http.Header
		raw    string
	)

	switch method {
	case http.MethodGet:
		r := client.GetJSON(path)
		status, header, raw = r.Status, r.Header, r.Body
	case http.MethodPost:
		r := client.PostJSON(path, body)
		status, header, raw = r.Status, r.Header, r.Body
	case http.MethodPut:
		r := client.PutJSON(path, body)
		status, header, raw = r.Status, r.Header, r.Body
	case http.MethodPatch:
		r := client.PatchJSON(path, body)
		status, header, raw = r.Status, r.Header, r.Body
	case http.MethodDelete:
		r := client.DeleteJSON(path)
		status, header, raw = r.Status, r.Header, r.Body
	default:
		a.t.Fatalf("unsupported method %s", method)
	}

	var decoded Body
	_ = json.Unmarshal([]byte(raw), &decoded)

	return status, header, decoded
}

func (a *API) Get(path, token string) (int, Body) {
	status, _, body := a.Do(http.MethodGet, path, token, nil)

	return status, body
}

func (a *API) Post(path, token string, payload any) (int, Body) {
	status, _, body := a.Do(http.MethodPost, path, token, payload)

	return status, body
}

func (a *API) Put(path, token string, payload any) (int, Body) {
	status, _, body := a.Do(http.MethodPut, path, token, payload)

	return status, body
}

func (a *API) Patch(path, token string, payload any) (int, Body) {
	status, _, body := a.Do(http.MethodPatch, path, token, payload)

	return status, body
}

func (a *API) Delete(path, token string) (int, Body) {
	status, _, body := a.Do(http.MethodDelete, path, token, nil)

	return status, body
}

func (a *API) Login(email, password string) (int, Body) {
	return a.Post("/api/v1/auth/login", "", map[string]any{"email": email, "password": password})
}

// AdminToken logs in as the seeded administrator.
func (a *API) AdminToken() string {
	a.t.Helper()

	status, body := a.Login(AdminEmail, AdminPassword)
	if status != http.StatusOK {
		a.t.Fatalf("admin login failed: %d %v", status, body)
	}

	return body.String("access_token")
}

// Register creates a user and returns the "data.result" payload (tokens + user).
func (a *API) Register(email string) map[string]any {
	a.t.Helper()

	status, body := a.Post("/api/v1/auth/register", "", map[string]any{
		"full_name": "Test User", "email": email, "password": UserPassword,
	})
	if status != http.StatusCreated {
		a.t.Fatalf("register failed: %d %v", status, body)
	}

	return body.ResultMap()
}

// RoleID finds a role's id by name.
func (a *API) RoleID(adminToken, name string) string {
	a.t.Helper()

	_, body := a.Get("/api/v1/roles?size=100", adminToken)
	for _, item := range body.ResultList() {
		role, _ := item.(map[string]any)
		if role["name"] == name {
			return role["id"].(string)
		}
	}
	a.t.Fatalf("role %s not found", name)

	return ""
}
