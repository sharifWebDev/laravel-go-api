// Package repositories is the data-access layer. Repositories are the only code that builds
// queries or calls the model functions; services decide *what* to do, repositories decide
// *how it is stored*.
package repositories

import (
	"errors"

	"go.laravel.com/db"
)

// isNotFound reports whether err is the framework's "no such row" error.
func isNotFound(err error) bool {
	var notFound *db.NotFoundError

	return errors.As(err, &notFound)
}

// orNil turns a not-found error into (nil, nil) so callers can branch on presence.
func orNil[T any](value T, err error) (*T, error) {
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	return &value, nil
}
