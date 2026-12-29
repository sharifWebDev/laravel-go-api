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

type PermissionController struct{}

func (PermissionController) Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyPermission()); err != nil {
		return web.Fail(err)
	}

	permissions, err := services.From(r).Permissions.Paginate(r, page(r))
	if err != nil {
		return web.Fail(err)
	}

	return response.Paginated(enums.PermissionsFetched, permissions.Map(resources.NewPermission))
}

func (PermissionController) Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyPermission()); err != nil {
		return web.Fail(err)
	}

	permission, err := model.FromRoute[models.Permission](r)
	if err != nil {
		return web.Fail(err)
	}

	return response.OK(enums.PermissionFetched, resources.NewPermission(permission))
}

func (PermissionController) Store(r *web.Request) *web.Response {
	form, err := r.Validate[requests.StorePermission]()
	if err != nil {
		return web.Fail(err)
	}

	permission, err := services.From(r).Permissions.Create(r, form.Name, form.Description)
	if err != nil {
		return web.Fail(err)
	}

	return response.Created(enums.PermissionCreated, resources.NewPermission(permission))
}

func (PermissionController) Update(r *web.Request) *web.Response {
	form, err := r.Validate[requests.UpdatePermission]()
	if err != nil {
		return web.Fail(err)
	}

	routed, err := model.FromRoute[models.Permission](r)
	if err != nil {
		return web.Fail(err)
	}

	permission, err := services.From(r).Permissions.Update(r, routed, form.Name, form.Description)
	if err != nil {
		return web.Fail(err)
	}

	return response.OK(enums.PermissionUpdated, resources.NewPermission(permission))
}

func (PermissionController) Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.DeletePermission()); err != nil {
		return web.Fail(err)
	}

	routed, err := model.FromRoute[models.Permission](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Permissions.Delete(r, routed); err != nil {
		return web.Fail(err)
	}

	return response.Message(enums.PermissionDeleted)
}
