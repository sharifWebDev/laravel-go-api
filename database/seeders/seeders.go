package seeders

import (
	"context"
	"strings"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/hash"

	"app/models"
	"app/repositories"
	"app/services"
)

// All is the seeder list. `rbac` is the default one (`db:seed`).
var All = []laravel.Seeder{
	{Name: "rbac", Run: rbac, WithoutEvents: true},
}

const defaultAdminPassword = "Admin@12345"

// rbac is an idempotent bootstrap of baseline permissions, roles and one administrator.
// Run it deliberately: `go run . db:seed`.
func rbac(ctx context.Context) error {
	security := services.From(ctx).Security

	if config.From(ctx).App.Env == "production" && security.SeedAdminPassword == defaultAdminPassword {
		return errRefusingDefaultPassword
	}

	permissions := repositories.NewPermissionRepository()
	roles := repositories.NewRoleRepository()
	users := repositories.NewUserRepository()

	return db.Transaction(ctx, func(ctx context.Context) error {
		permissionIDs := make([]uuid.UUID, 0, len(models.AllPermissions))

		for _, name := range models.AllPermissions {
			existing, err := permissions.FindByName(ctx, name)
			if err != nil {
				return err
			}
			if existing == nil {
				resource, action, _ := strings.Cut(name, ":")
				created, err := permissions.Create(ctx, name, "Permission to "+action+" "+resource)
				if err != nil {
					return err
				}
				existing = &created
			}
			permissionIDs = append(permissionIDs, existing.ID)
		}

		// Least privilege: ROLE_ADMIN gets everything; ROLE_USER gets nothing beyond
		// authenticating and reading its own profile (GET /auth/me).
		admin, err := roles.FindByName(ctx, models.RoleAdmin)
		if err != nil {
			return err
		}
		if admin == nil {
			created, err := roles.Create(ctx, models.RoleAdmin, "Full system access")
			if err != nil {
				return err
			}
			admin = &created
		}
		if err := roles.SyncPermissions(ctx, admin, permissionIDs); err != nil {
			return err
		}

		basic, err := roles.FindByName(ctx, models.RoleUser)
		if err != nil {
			return err
		}
		if basic == nil {
			if _, err := roles.Create(ctx, models.RoleUser, "Standard authenticated user"); err != nil {
				return err
			}
		}

		email := strings.ToLower(security.SeedAdminEmail)
		existing, err := users.FindByEmail(ctx, email)
		if err != nil {
			return err
		}
		if existing != nil {
			return nil
		}

		passwordHash, err := hash.Make(ctx, security.SeedAdminPassword)
		if err != nil {
			return err
		}
		user, err := users.Create(ctx, "System Administrator", email, passwordHash)
		if err != nil {
			return err
		}

		return users.AttachRoles(ctx, &user, []uuid.UUID{admin.ID})
	})
}
