// Package bootstrap assembles the application: routes, middleware, drivers, migrations,
// seeders, commands and the service container.
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/seeders"
	"app/middleware"
	"app/response"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			API:    routes.API,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Every response - including errors - carries the hardening headers.
			m.Global.Append(middleware.SecurityHeaders)
		},
		// Every error - validation, 401/403/404/405/429/500 - leaves in the API envelope.
		Errors: web.Errors{Respond: response.RenderError},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Seeders:    seeders.All,

		Commands: commands.All,
		Schedule: commands.Schedule,

		Services: laravel.BuildServices(services.New),
	}
}
