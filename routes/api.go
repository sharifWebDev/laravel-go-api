// Package routes declares the HTTP routes. Served under /api.
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/controllers"
	"app/guards"
)

func API(route *routing.Router, cfg *config.Config) {
	auth := controllers.AuthController{}
	users := controllers.UserController{}
	roles := controllers.RoleController{}
	permissions := controllers.PermissionController{}
	docs := controllers.DocsController{}

	// Interactive docs (Swagger UI) - only when DOCS_ENABLED=true.
	route.Get("/docs", docs.UI)
	route.Get("/docs/init.js", docs.Init)
	route.Get("/docs/openapi.yaml", docs.Spec)

	route.Prefix("/v1").Group(func(route *routing.Router) {
		// Public credential endpoints: strict per-client throttle.
		route.Prefix("/auth").Middleware(middleware.ThrottlePerMinute(10).WithBucket("auth")).Group(func(route *routing.Router) {
			route.Post("/register", auth.Register)
			route.Post("/login", auth.Login)
			route.Post("/refresh-token", auth.Refresh)
			route.Post("/logout", auth.Logout)
		})

		// Everything below needs a valid, unexpired access token of an active account.
		route.Middleware(guards.APIToken, middleware.ThrottlePerMinute(120).WithBucket("api")).Group(func(route *routing.Router) {
			route.Get("/auth/me", auth.Me)
			route.Post("/auth/change-password", auth.ChangePassword)

			route.Get("/users", users.Index)
			route.Post("/users", users.Store)
			route.Get("/users/{user}", users.Show)
			route.Put("/users/{user}", users.Update)
			route.Patch("/users/{user}/roles", users.AssignRoles)
			route.Delete("/users/{user}", users.Destroy)

			route.Get("/roles", roles.Index)
			route.Post("/roles", roles.Store)
			route.Get("/roles/{role}", roles.Show)
			route.Put("/roles/{role}", roles.Update)
			route.Patch("/roles/{role}/permissions", roles.AssignPermissions)
			route.Delete("/roles/{role}", roles.Destroy)

			route.Get("/permissions", permissions.Index)
			route.Post("/permissions", permissions.Store)
			route.Get("/permissions/{permission}", permissions.Show)
			route.Put("/permissions/{permission}", permissions.Update)
			route.Delete("/permissions/{permission}", permissions.Destroy)
		})
	})
}
