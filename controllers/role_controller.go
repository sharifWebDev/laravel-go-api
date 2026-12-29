package controllers

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/enums"
	"app/models"
	"app/policies"
	"app/requests"
	"app/resources"
	"app/response"
	"app/services"
)

type RoleController struct{}

func (RoleController) Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyRole()); err != nil {
		return web.Fail(err)
	}

	roles, err := services.From(r).Roles.Paginate(r, page(r))
	if err != nil {
		return web.Fail(err)
	}

	return response.Paginated(enums.RolesFetched, roles.Map(resources.NewRole))
}

func (RoleController) Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyRole()); err != nil {
		return web.Fail(err)
	}

	routed, err := model.FromRoute[models.Role](r)
	if err != nil {
		return web.Fail(err)
	}

	role, err := services.From(r).Roles.Find(r, routed.ID)
	if err != nil {
		return web.Fail(err)
	}

	return response.OK(enums.RoleFetched, resources.NewRole(role))
}

func (RoleController) Store(r *web.Request) *web.Response {
	form, err := r.Validate[requests.StoreRole]()
	if err != nil {
		return web.Fail(err)
	}

	role, err := services.From(r).Roles.Create(r, form.Name, form.Description)
	if err != nil {
		return web.Fail(err)
	}

	return response.Created(enums.RoleCreated, resources.NewRole(role))
}

func (RoleController) Update(r *web.Request) *web.Response {
	form, err := r.Validate[requests.UpdateRole]()
	if err != nil {
		return web.Fail(err)
	}

	routed, err := model.FromRoute[models.Role](r)
	if err != nil {
		return web.Fail(err)
	}

	role, err := services.From(r).Roles.Update(r, routed, form.Name, form.Description)
	if err != nil {
		return web.Fail(err)
	}

	return response.OK(enums.RoleUpdated, resources.NewRole(role))
}

func (RoleController) AssignPermissions(r *web.Request) *web.Response {
	form, err := r.Validate[requests.AssignPermissions]()
	if err != nil {
		return web.Fail(err)
	}

	routed, err := model.FromRoute[models.Role](r)
	if err != nil {
		return web.Fail(err)
	}

	role, err := services.From(r).Roles.AssignPermissions(r, routed, form.PermissionIDs)
	if err != nil {
		return web.Fail(err)
	}

	return response.OK(enums.RolePermissionsAssigned, resources.NewRole(role))
}

func (RoleController) Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.DeleteRole()); err != nil {
		return web.Fail(err)
	}

	routed, err := model.FromRoute[models.Role](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Roles.Delete(r, routed); err != nil {
		return web.Fail(err)
	}

	return response.Message(enums.RoleDeleted)
}
