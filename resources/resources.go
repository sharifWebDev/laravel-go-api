// Package resources defines the exact JSON shape of each model. Models are never serialised
// directly, so a new column can't leak to clients by accident.
package resources

import (
	"slices"
	"time"
	"uuid"

	"app/models"
	"app/services"
)

type User struct {
	ID               uuid.UUID `json:"id"`
	FullName         string    `json:"full_name"`
	Email            string    `json:"email"`
	Enabled          bool      `json:"enabled"`
	AccountNonLocked bool      `json:"account_non_locked"`
	Roles            []string  `json:"roles"`
	Permissions      []string  `json:"permissions"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// NewUser expects user.Roles (and each role's Permissions) to be eager-loaded.
func NewUser(user models.User) User {
	roles := make([]string, 0, len(user.Roles))
	permissions := []string{}

	for _, role := range user.Roles {
		roles = append(roles, role.Name)
		for _, permission := range role.Permissions {
			permissions = append(permissions, permission.Name)
		}
	}
	slices.Sort(roles)
	slices.Sort(permissions)

	return User{
		ID:               user.ID,
		FullName:         user.FullName,
		Email:            user.Email,
		Enabled:          user.IsActive,
		AccountNonLocked: !user.IsLocked,
		Roles:            roles,
		Permissions:      slices.Compact(permissions),
		CreatedAt:        user.CreatedAt,
		UpdatedAt:        user.UpdatedAt,
	}
}

type Role struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Permissions []string  `json:"permissions"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NewRole expects role.Permissions to be eager-loaded.
func NewRole(role models.Role) Role {
	permissions := make([]string, 0, len(role.Permissions))
	for _, permission := range role.Permissions {
		permissions = append(permissions, permission.Name)
	}
	slices.Sort(permissions)

	return Role{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
		Permissions: permissions,
		CreatedAt:   role.CreatedAt,
		UpdatedAt:   role.UpdatedAt,
	}
}

type Permission struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewPermission(permission models.Permission) Permission {
	return Permission{
		ID:          permission.ID,
		Name:        permission.Name,
		Description: permission.Description,
		CreatedAt:   permission.CreatedAt,
		UpdatedAt:   permission.UpdatedAt,
	}
}

type Auth struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresInMS  int64  `json:"expires_in_ms"`
	User         User   `json:"user"`
}

func NewAuth(authenticated services.AuthenticatedSession) Auth {
	return Auth{
		AccessToken:  authenticated.Session.AccessToken,
		RefreshToken: authenticated.Session.RefreshToken,
		TokenType:    "Bearer",
		ExpiresInMS:  authenticated.Session.ExpiresInMS,
		User:         NewUser(authenticated.User),
	}
}
