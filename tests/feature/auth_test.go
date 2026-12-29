package feature_test

import (
	"net/http"
	"testing"

	"app/tests"
)

func eq[T comparable](t *testing.T, got, want T, what string) {
	t.Helper()

	if got != want {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

func TestRegisterCreatesUserWithDefaultRoleAndNoPrivileges(t *testing.T) {
	api := tests.New(t)

	data := api.Register("new.user@example.com")
	user := data["user"].(map[string]any)

	eq(t, len(user["roles"].([]any)), 1, "roles")
	eq(t, user["roles"].([]any)[0].(string), "ROLE_USER", "default role")
	eq(t, len(user["permissions"].([]any)), 0, "permissions")
	eq(t, data["token_type"].(string), "Bearer", "token type")

	if _, leaked := user["password"]; leaked {
		t.Error("the password hash must never be serialised")
	}
}

func TestRegisterRejectsWeakPasswordAndDuplicateEmail(t *testing.T) {
	api := tests.New(t)

	status, body := api.Post("/api/v1/auth/register", "", map[string]any{"full_name": "X", "email": "weak@example.com", "password": "weak"})
	eq(t, status, http.StatusUnprocessableEntity, "weak password status")
	if body.Errors()["password"] == nil {
		t.Errorf("expected a password error, got %v", body)
	}

	api.Register("dupe@example.com")
	status, _ = api.Post("/api/v1/auth/register", "", map[string]any{"full_name": "X", "email": "DUPE@example.com", "password": tests.UserPassword})
	eq(t, status, http.StatusUnprocessableEntity, "email uniqueness is case-insensitive (input is lower-cased)")
}

func TestLoginFailuresAreIndistinguishable(t *testing.T) {
	api := tests.New(t)
	api.Register("login@example.com")

	status, _ := api.Login("login@example.com", tests.UserPassword)
	eq(t, status, http.StatusOK, "valid login")

	wrongStatus, wrong := api.Login("login@example.com", "WrongPassw0rd")
	unknownStatus, unknown := api.Login("nobody@example.com", tests.UserPassword)

	eq(t, wrongStatus, http.StatusUnauthorized, "wrong password")
	eq(t, unknownStatus, http.StatusUnauthorized, "unknown email")
	eq(t, wrong.Message(), unknown.Message(), "must not reveal whether the email exists")
}

func TestAccountLocksAfterRepeatedFailuresEvenForTheCorrectPassword(t *testing.T) {
	api := tests.New(t)
	api.Register("lockme@example.com")

	for range 5 {
		status, _ := api.Login("lockme@example.com", "WrongPassw0rd")
		eq(t, status, http.StatusUnauthorized, "failed attempt")
	}

	status, _ := api.Login("lockme@example.com", tests.UserPassword)
	eq(t, status, http.StatusUnauthorized, "locked out")
}

func TestRefreshRotatesAndReuseRevokesTheWholeFamily(t *testing.T) {
	api := tests.New(t)
	first := api.Register("rotate@example.com")["refresh_token"].(string)

	status, body := api.Post("/api/v1/auth/refresh-token", "", map[string]any{"refresh_token": first})
	eq(t, status, http.StatusOK, "first refresh")
	second := body.String("refresh_token")
	if second == first {
		t.Fatal("the refresh token must rotate")
	}

	// Replaying the spent token is treated as theft and burns its descendant too.
	status, _ = api.Post("/api/v1/auth/refresh-token", "", map[string]any{"refresh_token": first})
	eq(t, status, http.StatusUnauthorized, "replayed token")
	status, _ = api.Post("/api/v1/auth/refresh-token", "", map[string]any{"refresh_token": second})
	eq(t, status, http.StatusUnauthorized, "descendant token")
}

func TestRefreshRejectsGarbageTokens(t *testing.T) {
	api := tests.New(t)

	status, _ := api.Post("/api/v1/auth/refresh-token", "", map[string]any{"refresh_token": "definitely-not-a-real-refresh-token"})
	eq(t, status, http.StatusUnauthorized, "garbage token")
}

func TestLogoutRevokesTheRefreshToken(t *testing.T) {
	api := tests.New(t)
	refresh := api.Register("logout@example.com")["refresh_token"].(string)

	status, _ := api.Post("/api/v1/auth/logout", "", map[string]any{"refresh_token": refresh})
	eq(t, status, http.StatusOK, "logout")
	status, _ = api.Post("/api/v1/auth/refresh-token", "", map[string]any{"refresh_token": refresh})
	eq(t, status, http.StatusUnauthorized, "refresh after logout")
}

func TestChangePasswordRevokesEverySession(t *testing.T) {
	api := tests.New(t)
	data := api.Register("changepw@example.com")
	access, refresh := data["access_token"].(string), data["refresh_token"].(string)

	status, body := api.Post("/api/v1/auth/change-password", access, map[string]any{"current_password": tests.UserPassword, "new_password": "NewPassw0rd9"})
	eq(t, status, http.StatusOK, "change password")
	eq(t, body.Message(), "Password changed successfully. Please log in again.", "message")

	status, _ = api.Post("/api/v1/auth/refresh-token", "", map[string]any{"refresh_token": refresh})
	eq(t, status, http.StatusUnauthorized, "old refresh token")
	status, _ = api.Get("/api/v1/auth/me", access)
	eq(t, status, http.StatusUnauthorized, "old access token was deleted too")

	status, _ = api.Login("changepw@example.com", tests.UserPassword)
	eq(t, status, http.StatusUnauthorized, "old password")
	status, _ = api.Login("changepw@example.com", "NewPassw0rd9")
	eq(t, status, http.StatusOK, "new password")
}

func TestChangePasswordRequiresTheCurrentPassword(t *testing.T) {
	api := tests.New(t)
	access := api.Register("wrongcurrent@example.com")["access_token"].(string)

	status, _ := api.Post("/api/v1/auth/change-password", access, map[string]any{"current_password": "WrongPassw0rd", "new_password": "NewPassw0rd9"})
	eq(t, status, http.StatusUnprocessableEntity, "wrong current password")
}

func TestTamperedAndMissingTokensAreRejected(t *testing.T) {
	api := tests.New(t)
	token := api.Register("tamper@example.com")["access_token"].(string)

	for _, bad := range []string{token + "x", "not-a-token", ""} {
		status, _ := api.Get("/api/v1/auth/me", bad)
		eq(t, status, http.StatusUnauthorized, "bad token")
	}

	status, body := api.Get("/api/v1/auth/me", token)
	eq(t, status, http.StatusOK, "good token")
	eq(t, body.String("email"), "tamper@example.com", "email")
}

func TestResponsesCarrySecurityHeaders(t *testing.T) {
	api := tests.New(t)

	_, header, _ := api.Do(http.MethodGet, "/api/v1/auth/me", "", nil)
	eq(t, header.Get("X-Content-Type-Options"), "nosniff", "nosniff")
	eq(t, header.Get("X-Frame-Options"), "DENY", "frame options")
	eq(t, header.Get("Cache-Control"), "no-store", "cache control")
}

func TestCredentialEndpointsAreRateLimitedPerClient(t *testing.T) {
	api := tests.New(t)

	for range 10 {
		status, _ := api.Login("nobody@example.com", "WrongPassw0rd")
		eq(t, status, http.StatusUnauthorized, "within the limit")
	}

	status, body := api.Login("nobody@example.com", "WrongPassw0rd")
	eq(t, status, http.StatusTooManyRequests, "over the limit")
	eq(t, body.Message(), "Too many requests. Please slow down.", "throttle message")
}

func TestDocsAreOffByDefault(t *testing.T) {
	api := tests.New(t)

	status, _ := api.Get("/api/docs", "")
	eq(t, status, http.StatusNotFound, "docs")
	status, _ = api.Get("/api/docs/openapi.yaml", "")
	eq(t, status, http.StatusNotFound, "spec")
}
