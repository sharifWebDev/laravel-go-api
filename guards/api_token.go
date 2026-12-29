// Package guards holds the request guards that authenticate API calls.
package guards

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// APIToken is stateless bearer-token authentication: it resolves the presented token to an
// active user. Disabled or locked accounts never authenticate, so an administrator's decision
// takes effect on the very next request.
var APIToken = auth.Via(func(r *web.Request) (*models.User, error) {
	bearer := r.BearerToken()
	if bearer == "" {
		return nil, nil
	}

	return services.From(r).Tokens.Authenticate(r, bearer)
})
