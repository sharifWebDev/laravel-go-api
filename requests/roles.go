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

// roleName is upper-snake-case, e.g. ROLE_MANAGER.
const roleName = `^[A-Z][A-Z0-9_]*$`

type StoreRole struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (StoreRole) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.CreateRole())
}

func (f *StoreRole) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(60), rule.Regex(roleName), model.Unique[models.Role]()),
		rule.Field(&f.Description, rule.Max(255)),
	)
}

type UpdateRole struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (UpdateRole) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateRole())
}

func (f *UpdateRole) Rules(r *web.Request) (validation.Rules, error) {
	role, err := model.FromRoute[models.Role](r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(60), rule.Regex(roleName), model.Unique[models.Role]().Ignore(role)),
		rule.Field(&f.Description, rule.Max(255)),
	), nil
}

type AssignPermissions struct {
	PermissionIDs []uuid.UUID `json:"permission_ids"`
}

func (AssignPermissions) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateRole())
}

func (f *AssignPermissions) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PermissionIDs, rule.Required, rule.Min(1), rule.Max(500), rule.Distinct, rule.Each(model.Exists[models.Permission]())),
	)
}
