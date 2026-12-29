package requests

import (
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type StoreUser struct {
	FullName string      `json:"full_name"`
	Email    string      `json:"email" transform:"lowercase"`
	Password string      `json:"password"`
	RoleIDs  []uuid.UUID `json:"role_ids"`
}

func (StoreUser) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.CreateUser())
}

func (f *StoreUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FullName, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(190), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, strongPassword),
		rule.Field(&f.RoleIDs, rule.Required, rule.Min(1), rule.Max(50), rule.Distinct, rule.Each(model.Exists[models.Role]())),
	)
}

// UpdateUser changes profile fields only; password and roles have their own operations.
type UpdateUser struct {
	FullName         string `json:"full_name"`
	Email            string `json:"email" transform:"lowercase"`
	Enabled          bool   `json:"enabled"`
	AccountNonLocked bool   `json:"account_non_locked"`
}

func (UpdateUser) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser())
}

func (f *UpdateUser) Rules(r *web.Request) (validation.Rules, error) {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.FullName, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(190), model.Unique[models.User]().Ignore(user)),
	), nil
}

type AssignRoles struct {
	RoleIDs []uuid.UUID `json:"role_ids"`
}

func (AssignRoles) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser())
}

func (f *AssignRoles) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RoleIDs, rule.Required, rule.Min(1), rule.Max(50), rule.Distinct, rule.Each(model.Exists[models.Role]())),
	)
}
