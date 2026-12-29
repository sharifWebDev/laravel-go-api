package models

import (
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// User is a registered account. The password column always holds a bcrypt hash.
type User struct {
	model.Model

	ID                  uuid.UUID  `json:"id"`
	FullName            string     `json:"full_name"`
	Email               string     `json:"email"`
	Password            string     `json:"-"`
	RememberToken       *string    `json:"-"`
	IsActive            bool       `json:"is_active"`
	IsLocked            bool       `json:"is_locked"`
	FailedLoginAttempts int        `json:"-"`
	LockedUntil         *time.Time `json:"-"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`

	Roles []Role `json:"roles,omitzero" model:"belongs_to_many"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string { return u.ID.String() }

func (u User) AuthPassword() string { return u.Password }

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

// CanAuthenticate reports whether the account may sign in: a disabled or locked account is
// refused everywhere, whatever its credentials.
func (u User) CanAuthenticate() bool { return u.IsActive && !u.IsLocked }

// IsTemporarilyLocked reports whether the brute-force lockout window is open.
func (u User) IsTemporarilyLocked() bool {
	return u.LockedUntil != nil && u.LockedUntil.After(time.Now())
}
