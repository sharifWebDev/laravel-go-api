// Package policies decides who may do what. Each ability checks the permission it names
// against the database (never the token), so role changes apply immediately.
package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
	"app/services"
)

// requires builds an ability that passes when the user's roles grant permission.
func requires(permission string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := services.From(ctx).Access.Allows(ctx, *user, permission)
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}

// Users
func ViewAnyUser() auth.Ability[models.User] { return requires(models.UsersRead) }
func CreateUser() auth.Ability[models.User]  { return requires(models.UsersCreate) }
func UpdateUser() auth.Ability[models.User]  { return requires(models.UsersUpdate) }
func DeleteUser() auth.Ability[models.User]  { return requires(models.UsersDelete) }

// Roles
func ViewAnyRole() auth.Ability[models.User] { return requires(models.RolesRead) }
func CreateRole() auth.Ability[models.User]  { return requires(models.RolesCreate) }
func UpdateRole() auth.Ability[models.User]  { return requires(models.RolesUpdate) }
func DeleteRole() auth.Ability[models.User]  { return requires(models.RolesDelete) }

// Permissions
func ViewAnyPermission() auth.Ability[models.User] { return requires(models.PermissionsRead) }
func CreatePermission() auth.Ability[models.User]  { return requires(models.PermissionsCreate) }
func UpdatePermission() auth.Ability[models.User]  { return requires(models.PermissionsUpdate) }
func DeletePermission() auth.Ability[models.User]  { return requires(models.PermissionsDelete) }
