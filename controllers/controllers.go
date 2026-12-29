// Package controllers handles the request: validate and authorise it, delegate to a service,
// and wrap the result in a resource and the API envelope. No business rules and no queries.
package controllers

import (
	"strconv"

	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/models"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

// page reads ?page= and ?size=, clamping the size so a client can't ask for an unbounded page.
func page(r *web.Request) pagination.Page {
	size, err := strconv.Atoi(r.URL.Query().Get("size"))
	if err != nil || size < 1 {
		size = defaultPageSize
	}

	return r.Page(min(size, maxPageSize))
}

// actor is the authenticated user. Routes behind the API guard always have one.
func actor(r *web.Request) *models.User { return r.User[models.User]() }
