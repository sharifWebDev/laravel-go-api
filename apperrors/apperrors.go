// Package apperrors holds the deliberate, client-facing failures. Each error carries its HTTP
// status and a message from the enums package, so wording lives in one place only.
package apperrors

import (
	"net/http"

	"app/enums"
)

// Error is a business-rule failure. The framework reads its StatusCode, so any handler that
// returns it responds with the right status without translating it.
type Error struct {
	status  int
	message enums.Message
}

func (e *Error) Error() string { return e.message.String() }

func (e *Error) StatusCode() int { return e.status }

// Message is the enum value the response envelope uses.
func (e *Error) Message() enums.Message { return e.message }

func newError(status int, message enums.Message) *Error {
	return &Error{status: status, message: message}
}

var (
	// ErrInvalidCredentials is deliberately vague: it never reveals whether the email or the
	// password was wrong.
	ErrInvalidCredentials = newError(http.StatusUnauthorized, enums.InvalidCredentials)

	ErrInvalidRefreshToken = newError(http.StatusUnauthorized, enums.InvalidRefreshToken)
	ErrAccountDisabled     = newError(http.StatusForbidden, enums.AccountDisabled)
	ErrCannotDeleteSelf    = newError(http.StatusBadRequest, enums.CannotDeleteSelf)
	ErrCannotDisableSelf   = newError(http.StatusBadRequest, enums.CannotDisableSelf)
	ErrProtectedResource   = newError(http.StatusBadRequest, enums.ProtectedResource)
	ErrMissingDefaultRole  = newError(http.StatusInternalServerError, enums.MissingDefaultRole)
)
