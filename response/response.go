// Package response builds the one envelope every endpoint answers with, success or failure:
//
//	{
//	  "status_code": 200,
//	  "message": "Users retrieved successfully.",
//	  "data": { "result": [ ... ], "pagination": { ... } }
//	}
//
// "data.result" carries the payload (null when there is none), "data.pagination" is present
// on lists and "data.errors" on validation failures. "status_code" always equals the HTTP status.
package response

import (
	"net/http"

	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/enums"
)

type envelope[T any] struct {
	StatusCode int     `json:"status_code"`
	Message    string  `json:"message"`
	Data       data[T] `json:"data"`
}

type data[T any] struct {
	Result     T                 `json:"result"`
	Pagination *Pagination       `json:"pagination,omitzero"`
	Errors     validation.Errors `json:"errors,omitzero"`
}

// Pagination describes the page a list response carries.
type Pagination struct {
	CurrentPage  int    `json:"current_page"`
	PerPage      int    `json:"per_page"`
	Total        int    `json:"total"`
	LastPage     int    `json:"last_page"`
	HasMorePages bool   `json:"has_more_pages"`
	NextPageURL  string `json:"next_page_url,omitzero"`
	PrevPageURL  string `json:"prev_page_url,omitzero"`
}

func build[T any](status int, message enums.Message, result T, page *Pagination, errs validation.Errors) *web.Response {
	body := envelope[T]{
		StatusCode: status,
		Message:    message.String(),
		Data:       data[T]{Result: result, Pagination: page, Errors: errs},
	}

	return web.JSON(body).WithStatus(status)
}

// OK is a 200 response carrying result.
func OK[T any](message enums.Message, result T) *web.Response {
	return build(http.StatusOK, message, result, nil, nil)
}

// Created is a 201 response carrying result.
func Created[T any](message enums.Message, result T) *web.Response {
	return build(http.StatusCreated, message, result, nil, nil)
}

// Message is a 200 response with "data.result" null (deletes, logout, ...).
func Message(message enums.Message) *web.Response {
	return build[any](http.StatusOK, message, nil, nil, nil)
}

// Paginated is a 200 response with the page's items as "data.result" and the page meta as
// "data.pagination".
func Paginated[T any](message enums.Message, page *pagination.Paginator[T]) *web.Response {
	items := page.Items()
	if items == nil {
		items = []T{}
	}

	meta := &Pagination{
		CurrentPage:  page.CurrentPage(),
		PerPage:      page.PerPage(),
		Total:        page.Total(),
		LastPage:     page.LastPage(),
		HasMorePages: page.HasMorePages(),
		NextPageURL:  page.NextPageURL(),
		PrevPageURL:  page.PreviousPageURL(),
	}

	return build(http.StatusOK, message, items, meta, nil)
}

// Failure is an error envelope: "data.result" is null, plus field errors for validation failures.
func Failure(status int, message enums.Message, errs validation.Errors) *web.Response {
	return build[any](status, message, nil, nil, errs)
}
