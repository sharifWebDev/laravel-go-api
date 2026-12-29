package feature_test

import (
	"fmt"
	"net/http"
	"testing"

	"app/tests"
)

func TestPermissionsGateEveryManagementEndpoint(t *testing.T) {
	api := tests.New(t)
	user := api.Register("plain@example.com")["access_token"].(string)
	admin := api.AdminToken()

	for _, uri := range []string{"/api/v1/users", "/api/v1/roles", "/api/v1/permissions"} {
		status, _ := api.Get(uri, "")
		eq(t, status, http.StatusUnauthorized, uri+" unauthenticated")
		status, _ = api.Get(uri, user)
		eq(t, status, http.StatusForbidden, uri+" without permission")
		status, _ = api.Get(uri, admin)
		eq(t, status, http.StatusOK, uri+" as admin")
	}
}

func TestUnprivilegedCallersGet403BeforeAnyValidation(t *testing.T) {
	api := tests.New(t)
	user := api.Register("prober@example.com")["access_token"].(string)

	// An empty body would be a 422 for an authorised caller - the 403 proves authorisation runs
	// first, so a low-privilege account can't probe uniqueness rules.
	status, _ := api.Post("/api/v1/users", user, map[string]any{})
	eq(t, status, http.StatusForbidden, "create user")
}

func TestRoleChangesTakeEffectImmediatelyWithoutANewToken(t *testing.T) {
	api := tests.New(t)
	admin := api.AdminToken()
	data := api.Register("promote@example.com")
	token, id := data["access_token"].(string), data["user"].(map[string]any)["id"].(string)

	status, _ := api.Get("/api/v1/users", token)
	eq(t, status, http.StatusForbidden, "before promotion")

	adminRole := api.RoleID(admin, "ROLE_ADMIN")
	status, body := api.Patch("/api/v1/users/"+id+"/roles", admin, map[string]any{"role_ids": []string{adminRole}})
	eq(t, status, http.StatusOK, fmt.Sprint("assign roles ", body))

	status, _ = api.Get("/api/v1/users", token)
	eq(t, status, http.StatusOK, "same token, new privileges")
}

func TestDisablingAUserKillsTheirAccessAndSessions(t *testing.T) {
	api := tests.New(t)
	admin := api.AdminToken()
	data := api.Register("disable@example.com")
	token, refresh, id := data["access_token"].(string), data["refresh_token"].(string), data["user"].(map[string]any)["id"].(string)

	status, body := api.Put("/api/v1/users/"+id, admin, map[string]any{
		"full_name": "Disabled", "email": "disable@example.com", "enabled": false, "account_non_locked": true,
	})
	eq(t, status, http.StatusOK, fmt.Sprint("disable ", body))

	status, _ = api.Get("/api/v1/auth/me", token)
	eq(t, status, http.StatusUnauthorized, "access token")
	status, _ = api.Post("/api/v1/auth/refresh-token", "", map[string]any{"refresh_token": refresh})
	eq(t, status, http.StatusUnauthorized, "refresh token")
	status, _ = api.Login("disable@example.com", tests.UserPassword)
	eq(t, status, http.StatusForbidden, "login")
}

func TestAdminManagesUsersEndToEnd(t *testing.T) {
	api := tests.New(t)
	admin := api.AdminToken()
	userRole := api.RoleID(admin, "ROLE_USER")

	status, created := api.Post("/api/v1/users", admin, map[string]any{
		"full_name": "Created", "email": "created@example.com", "password": tests.UserPassword, "role_ids": []string{userRole},
	})
	eq(t, status, http.StatusCreated, fmt.Sprint("create ", created))
	eq(t, created.StatusCode(), http.StatusCreated, "envelope status_code")
	eq(t, created.Message(), "User created successfully.", "message")
	id := created.String("id")

	status, updated := api.Put("/api/v1/users/"+id, admin, map[string]any{
		"full_name": "Renamed", "email": "created@example.com", "enabled": true, "account_non_locked": true,
	})
	eq(t, status, http.StatusOK, fmt.Sprint("update ", updated))
	eq(t, updated.String("full_name"), "Renamed", "renamed")

	status, _ = api.Delete("/api/v1/users/"+id, admin)
	eq(t, status, http.StatusOK, "delete")
	status, _ = api.Get("/api/v1/users/"+id, admin)
	eq(t, status, http.StatusNotFound, "gone")
}

func TestAdminCannotDeleteThemselvesAndUnknownIDsAre404(t *testing.T) {
	api := tests.New(t)
	admin := api.AdminToken()
	_, me := api.Get("/api/v1/auth/me", admin)

	status, body := api.Delete("/api/v1/users/"+me.String("id"), admin)
	eq(t, status, http.StatusBadRequest, "delete self")
	eq(t, body.Message(), "You cannot delete your own account.", "message")

	status, _ = api.Get("/api/v1/users/6f1b6a4e-5d3c-4e9e-9a41-0f5f2d6a9b11", admin)
	eq(t, status, http.StatusNotFound, "unknown id")
}

func TestPaginationIsBounded(t *testing.T) {
	api := tests.New(t)
	admin := api.AdminToken()
	for i := range 3 {
		api.Register(fmt.Sprintf("page%d@example.com", i))
	}

	status, body := api.Get("/api/v1/users?page=1&size=2", admin)
	eq(t, status, http.StatusOK, "page 1")
	eq(t, len(body.ResultList()), 2, "items")
	eq(t, body.Pagination()["total"].(float64), 4.0, "total")
	eq(t, body.Pagination()["last_page"].(float64), 2.0, "last page")
	eq(t, body.Pagination()["has_more_pages"].(bool), true, "has more")

	_, body = api.Get("/api/v1/users?size=100000", admin)
	eq(t, body.Pagination()["per_page"].(float64), 100.0, "page size is clamped")
}

func TestRolesAndPermissionsCrudWithGuardrails(t *testing.T) {
	api := tests.New(t)
	admin := api.AdminToken()

	status, perm := api.Post("/api/v1/permissions", admin, map[string]any{"name": "reports:read", "description": "Read reports"})
	eq(t, status, http.StatusCreated, fmt.Sprint("create permission ", perm))
	permID := perm.String("id")
	status, _ = api.Post("/api/v1/permissions", admin, map[string]any{"name": "reports:read"})
	eq(t, status, http.StatusUnprocessableEntity, "duplicate permission")
	status, _ = api.Post("/api/v1/permissions", admin, map[string]any{"name": "Bad Name"})
	eq(t, status, http.StatusUnprocessableEntity, "bad permission name")

	status, role := api.Post("/api/v1/roles", admin, map[string]any{"name": "ROLE_MANAGER", "description": "Manager"})
	eq(t, status, http.StatusCreated, fmt.Sprint("create role ", role))
	roleID := role.String("id")
	status, _ = api.Post("/api/v1/roles", admin, map[string]any{"name": "role_lower"})
	eq(t, status, http.StatusUnprocessableEntity, "bad role name")

	status, assigned := api.Patch("/api/v1/roles/"+roleID+"/permissions", admin, map[string]any{"permission_ids": []string{permID}})
	eq(t, status, http.StatusOK, fmt.Sprint("assign ", assigned))
	granted, _ := assigned.ResultMap()["permissions"].([]any)
	eq(t, len(granted), 1, "granted permissions")
	eq(t, granted[0].(string), "reports:read", "granted permission")

	// Built-in roles are protected.
	adminRole := api.RoleID(admin, "ROLE_ADMIN")
	status, body := api.Delete("/api/v1/roles/"+adminRole, admin)
	eq(t, status, http.StatusBadRequest, "delete built-in role")
	eq(t, body.Message(), "Built-in roles and permissions cannot be renamed or deleted.", "message")

	// Custom ones can be deleted.
	status, _ = api.Delete("/api/v1/roles/"+roleID, admin)
	eq(t, status, http.StatusOK, "delete custom role")
	status, _ = api.Delete("/api/v1/permissions/"+permID, admin)
	eq(t, status, http.StatusOK, "delete custom permission")
}

func TestEveryResponseUsesTheStatusMessageDataResultEnvelope(t *testing.T) {
	api := tests.New(t)
	admin := api.AdminToken()

	status, body := api.Get("/api/v1/auth/me", admin)
	eq(t, status, http.StatusOK, "me")
	eq(t, body.StatusCode(), 200, "status_code")
	eq(t, body.Message(), "Profile retrieved successfully.", "message")
	eq(t, body.String("email"), tests.AdminEmail, "result")

	// A list: array result + pagination meta.
	status, body = api.Get("/api/v1/permissions?size=5", admin)
	eq(t, status, http.StatusOK, "list")
	eq(t, len(body.ResultList()), 5, "list items")
	eq(t, body.Pagination()["per_page"].(float64), 5.0, "per_page")

	// No payload: result is null.
	status, body = api.Post("/api/v1/auth/logout", "", map[string]any{"refresh_token": "x-this-is-a-long-enough-token"})
	eq(t, status, http.StatusOK, "logout")
	if body.Result() != nil {
		t.Errorf("result should be null, got %v", body.Result())
	}
	eq(t, body.Message(), "Logged out successfully.", "logout message")

	// Failures share the envelope.
	status, body = api.Post("/api/v1/auth/register", "", map[string]any{"full_name": "x", "email": "bad", "password": "weak"})
	eq(t, status, http.StatusUnprocessableEntity, "validation")
	eq(t, body.StatusCode(), 422, "validation status_code")
	eq(t, body.Message(), "The given data was invalid.", "validation message")
	if body.Result() != nil || body.Errors()["password"] == nil {
		t.Errorf("validation envelope wrong: %v", body)
	}

	status, body = api.Login(tests.AdminEmail, "WrongPassw0rd")
	eq(t, status, http.StatusUnauthorized, "bad credentials")
	eq(t, body.Message(), "Invalid email or password.", "bad credentials message")

	status, header, body := api.Do(http.MethodGet, "/api/v1/auth/me", "", nil)
	eq(t, header.Get("WWW-Authenticate"), "Bearer", "challenge header")
	eq(t, status, http.StatusUnauthorized, "no token")
	eq(t, body.StatusCode(), 401, "401 status_code")
	eq(t, body.Message(), "Authentication is required to access this resource.", "401 message")

	status, body = api.Get("/api/v1/users/6f1b6a4e-5d3c-4e9e-9a41-0f5f2d6a9b11", admin)
	eq(t, status, http.StatusNotFound, "404")
	eq(t, body.Message(), "The requested resource was not found.", "404 message")

	user := api.Register("plain.envelope@example.com")["access_token"].(string)
	status, body = api.Get("/api/v1/users", user)
	eq(t, status, http.StatusForbidden, "403")
	eq(t, body.StatusCode(), 403, "403 status_code")
	eq(t, body.Message(), "You do not have permission to perform this action.", "403 message")
}
