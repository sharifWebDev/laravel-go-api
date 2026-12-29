package models

import (
	"slices"
	"time"
	"uuid"

	"go.laravel.com/model"
)

// Every permission string the API checks. Policies reference these constants, never
// ad-hoc literals, so a typo is a compile error.
const (
	UsersRead         = "users:read"
	UsersCreate       = "users:create"
	UsersUpdate       = "users:update"
	UsersDelete       = "users:delete"
	RolesRead         = "roles:read"
	RolesCreate       = "roles:create"
	RolesUpdate       = "roles:update"
	RolesDelete       = "roles:delete"
	PermissionsRead   = "permissions:read"
	PermissionsCreate = "permissions:create"
	PermissionsUpdate = "permissions:update"
	PermissionsDelete = "permissions:delete"
)

// AllPermissions lists the permissions the API itself checks.
var AllPermissions = []string{
	UsersRead, UsersCreate, UsersUpdate, UsersDelete,
	RolesRead, RolesCreate, RolesUpdate, RolesDelete,
	PermissionsRead, PermissionsCreate, PermissionsUpdate, PermissionsDelete,
}

// Permission is a single, fine-grained capability named "resource:action".
type Permission struct {
	model.Model

	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// IsSystem reports whether the API itself checks this permission: renaming or deleting it
// would silently disable an endpoint's authorization.
func (p Permission) IsSystem() bool { return slices.Contains(AllPermissions, p.Name) }
