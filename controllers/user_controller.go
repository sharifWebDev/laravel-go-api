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

type UserController struct{}

func (UserController) Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyUser()); err != nil {
		return web.Fail(err)
	}

	users, err := services.From(r).Users.Paginate(r, page(r))
	if err != nil {
		return web.Fail(err)
	}

	return response.Paginated(enums.UsersFetched, users.Map(resources.NewUser))
}

func (UserController) Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyUser()); err != nil {
		return web.Fail(err)
	}

	routed, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	user, err := services.From(r).Users.Find(r, routed.ID)
	if err != nil {
		return web.Fail(err)
	}

	return response.OK(enums.UserFetched, resources.NewUser(user))
}

func (UserController) Store(r *web.Request) *web.Response {
	form, err := r.Validate[requests.StoreUser]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := services.From(r).Users.Create(r, form.FullName, form.Email, form.Password, form.RoleIDs)
	if err != nil {
		return web.Fail(err)
	}

	return response.Created(enums.UserCreated, resources.NewUser(user))
}

func (UserController) Update(r *web.Request) *web.Response {
	form, err := r.Validate[requests.UpdateUser]()
	if err != nil {
		return web.Fail(err)
	}

	routed, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	user, err := services.From(r).Users.Update(r, actor(r).ID, routed, form.FullName, form.Email, form.Enabled, form.AccountNonLocked)
	if err != nil {
		return web.Fail(err)
	}

	return response.OK(enums.UserUpdated, resources.NewUser(user))
}

func (UserController) AssignRoles(r *web.Request) *web.Response {
	form, err := r.Validate[requests.AssignRoles]()
	if err != nil {
		return web.Fail(err)
	}

	routed, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	user, err := services.From(r).Users.AssignRoles(r, routed, form.RoleIDs)
	if err != nil {
		return web.Fail(err)
	}

	return response.OK(enums.UserRolesAssigned, resources.NewUser(user))
}

func (UserController) Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.DeleteUser()); err != nil {
		return web.Fail(err)
	}

	routed, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Users.Delete(r, actor(r).ID, routed); err != nil {
		return web.Fail(err)
	}

	return response.Message(enums.UserDeleted)
}
