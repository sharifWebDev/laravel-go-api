// Package middleware holds application middleware.
package middleware

import (
	"strings"

	"go.laravel.com/web"
)

const (
	apiPolicy = "default-src 'none'; frame-ancestors 'none'"
	// docsPolicy is the one place the CSP is widened: Swagger UI loads its assets from jsDelivr.
	docsPolicy = "default-src 'none'; script-src 'self' https://cdn.jsdelivr.net; " +
		"style-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; img-src 'self' data: https://cdn.jsdelivr.net; " +
		"connect-src 'self'; frame-ancestors 'none'"
)

// SecurityHeaders hardens every response (including errors) for an API that never serves HTML,
// except the opt-in Swagger UI page.
var SecurityHeaders = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	response := next(r)

	policy := apiPolicy
	if strings.HasPrefix(r.URL.Path, "/api/docs") {
		policy = docsPolicy
	}

	response.Header.Set("X-Content-Type-Options", "nosniff")
	response.Header.Set("X-Frame-Options", "DENY")
	response.Header.Set("Referrer-Policy", "no-referrer")
	response.Header.Set("Cache-Control", "no-store")
	response.Header.Set("Content-Security-Policy", policy)
	response.Header.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

	return response
})
