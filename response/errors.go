package response

import (
	"errors"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/apperrors"
	"app/enums"
)

// RenderError turns *every* error - ours, the validator's, the router's, the framework's - into
// the same envelope, so clients parse one shape for success and failure alike. Register it as
// the application's web.Errors Respond hook.
func RenderError(r *web.Request, original *web.Response, err error) *web.Response {
	status := original.Status

	var (
		domain  *apperrors.Error
		invalid *web.InputError
	)

	var rendered *web.Response

	switch {
	case errors.As(err, &invalid):
		rendered = Failure(status, enums.ValidationFailed, validationErrors(invalid))
	case errors.As(err, &domain):
		rendered = Failure(status, domain.Message(), nil)
	default:
		// Server failures never leak internals: they get the generic message for their status.
		rendered = Failure(status, enums.ForStatus(status), nil)
	}

	if status == http.StatusUnauthorized {
		rendered.Header.Set("WWW-Authenticate", "Bearer")
	}

	// Keep headers clients rely on (Retry-After, X-RateLimit-*, WWW-Authenticate).
	for _, name := range []string{"Retry-After", "X-RateLimit-Limit", "X-RateLimit-Remaining", "WWW-Authenticate"} {
		if value := original.Header.Get(name); value != "" {
			rendered.Header.Set(name, value)
		}
	}

	return rendered
}

func validationErrors(invalid *web.InputError) validation.Errors { return invalid.Fields }
