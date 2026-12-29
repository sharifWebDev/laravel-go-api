// Package requests holds the form requests: each struct declares its own validation rules and,
// where a permission is needed, an Authorize method that runs *before* validation - so an
// unauthorised caller gets a 403 and can't probe uniqueness rules or field formats.
package requests

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

// strongPassword is the shared password policy: 8+ characters, mixed case and a digit.
// (bcrypt, the framework's hasher, uses at most 72 bytes.)
var strongPassword = rule.Password.Min(8).Max(72).MixedCase().Numbers()

type Register struct {
	FullName string `json:"full_name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FullName, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(190), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, strongPassword),
	)
}

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(190)),
		rule.Field(&f.Password, rule.Required, rule.Max(128)),
	)
}

// TokenForm is the body of refresh-token and logout.
type TokenForm struct {
	RefreshToken string `json:"refresh_token"`
}

func (f *TokenForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RefreshToken, rule.Required, rule.Min(20), rule.Max(256)),
	)
}

type ChangePassword struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (f *ChangePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.NewPassword, rule.Required, strongPassword),
	)
}
