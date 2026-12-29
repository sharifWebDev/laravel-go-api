package controllers

import (
	"go.laravel.com/web"

	"app/enums"
	"app/requests"
	"app/resources"
	"app/response"
	"app/services"
)

type AuthController struct{}

func (AuthController) Register(r *web.Request) *web.Response {
	form, err := r.Validate[requests.Register]()
	if err != nil {
		return web.Fail(err)
	}

	session, err := services.From(r).Auth.Register(r, form.FullName, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	return response.Created(enums.Registered, resources.NewAuth(session))
}

func (AuthController) Login(r *web.Request) *web.Response {
	form, err := r.Validate[requests.Login]()
	if err != nil {
		return web.Fail(err)
	}

	session, err := services.From(r).Auth.Login(r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	return response.OK(enums.LoggedIn, resources.NewAuth(session))
}

func (AuthController) Refresh(r *web.Request) *web.Response {
	form, err := r.Validate[requests.TokenForm]()
	if err != nil {
		return web.Fail(err)
	}

	session, err := services.From(r).Auth.Refresh(r, form.RefreshToken)
	if err != nil {
		return web.Fail(err)
	}

	return response.OK(enums.TokenRefreshed, resources.NewAuth(session))
}

func (AuthController) Logout(r *web.Request) *web.Response {
	form, err := r.Validate[requests.TokenForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Auth.Logout(r, form.RefreshToken); err != nil {
		return web.Fail(err)
	}

	return response.Message(enums.LoggedOut)
}

func (AuthController) Me(r *web.Request) *web.Response {
	user, err := services.From(r).Auth.Profile(r, actor(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	return response.OK(enums.ProfileFetched, resources.NewUser(user))
}

func (AuthController) ChangePassword(r *web.Request) *web.Response {
	form, err := r.Validate[requests.ChangePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Auth.ChangePassword(r, actor(r).ID, form.NewPassword); err != nil {
		return web.Fail(err)
	}

	return response.Message(enums.PasswordChanged)
}
