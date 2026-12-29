package requests

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// permissionName is "resource:action", e.g. users:read.
const permissionName = `^[a-z]+(:[a-z]+)+$`

type StorePermission struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (StorePermission) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.CreatePermission())
}

func (f *StorePermission) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(3), rule.Max(100), rule.Regex(permissionName), model.Unique[models.Permission]()),
		rule.Field(&f.Description, rule.Max(255)),
	)
}

type UpdatePermission struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (UpdatePermission) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdatePermission())
}

func (f *UpdatePermission) Rules(r *web.Request) (validation.Rules, error) {
	permission, err := model.FromRoute[models.Permission](r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(3), rule.Max(100), rule.Regex(permissionName), model.Unique[models.Permission]().Ignore(permission)),
		rule.Field(&f.Description, rule.Max(255)),
	), nil
}
