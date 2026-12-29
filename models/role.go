package models

import (
	"time"
	"uuid"

	"go.laravel.com/model"
)

// Built-in roles are part of the code contract: they can't be renamed or deleted.
const (
	RoleAdmin = "ROLE_ADMIN"
	RoleUser  = "ROLE_USER"
)

// Role is a named, reusable bundle of permissions.
type Role struct {
	model.Model

	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Permissions []Permission `json:"permissions,omitzero" model:"belongs_to_many"`
}

// IsSystem reports whether this is a built-in role.
func (r Role) IsSystem() bool { return r.Name == RoleAdmin || r.Name == RoleUser }
