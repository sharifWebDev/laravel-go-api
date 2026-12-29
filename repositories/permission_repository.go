package repositories

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

type PermissionRepository struct{}

func NewPermissionRepository() *PermissionRepository { return &PermissionRepository{} }

func (PermissionRepository) Paginate(ctx context.Context, page pagination.Page) (*pagination.Paginator[models.Permission], error) {
	return model.Query[models.Permission]().OrderBy("name").Paginate(ctx, page)
}

// Find returns the permission; a missing one is a 404.
func (PermissionRepository) Find(ctx context.Context, id uuid.UUID) (models.Permission, error) {
	return model.Find[models.Permission](ctx, id)
}

// FindByName returns nil when there is no such permission.
func (PermissionRepository) FindByName(ctx context.Context, name string) (*models.Permission, error) {
	return orNil(model.Query[models.Permission]().WhereEq("name", name).First(ctx))
}

func (PermissionRepository) Create(ctx context.Context, name, description string) (models.Permission, error) {
	permission := models.Permission{Name: name, Description: description}
	err := model.Create(ctx, &permission)

	return permission, err
}

func (PermissionRepository) Update(ctx context.Context, id uuid.UUID, name, description string) error {
	_, err := model.Query[models.Permission]().WhereEq("id", id).Update(ctx, db.Values{
		"name":        name,
		"description": description,
		"updated_at":  time.Now(),
	})

	return err
}

func (PermissionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := model.Query[models.Permission]().WhereEq("id", id).Delete(ctx)

	return err
}

// NameTaken reports whether another permission (not `except`) already uses the name.
func (PermissionRepository) NameTaken(ctx context.Context, name string, except uuid.UUID) (bool, error) {
	query := model.Query[models.Permission]().WhereEq("name", name)
	if except != (uuid.UUID{}) {
		query = query.Where("id", "!=", except)
	}

	return query.Exists(ctx)
}
