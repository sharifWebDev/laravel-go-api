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

type RoleRepository struct{}

func NewRoleRepository() *RoleRepository { return &RoleRepository{} }

func (RoleRepository) Paginate(ctx context.Context, page pagination.Page) (*pagination.Paginator[models.Role], error) {
	return model.Query[models.Role]().
		With("permissions").
		OrderBy("created_at").
		OrderBy("id").
		Paginate(ctx, page)
}

// FindWithPermissions returns the role with its permissions loaded; a missing role is a 404.
func (RoleRepository) FindWithPermissions(ctx context.Context, id uuid.UUID) (models.Role, error) {
	return model.Query[models.Role]().With("permissions").WhereEq("id", id).First(ctx)
}

// FindByName returns nil when there is no such role.
func (RoleRepository) FindByName(ctx context.Context, name string) (*models.Role, error) {
	return orNil(model.Query[models.Role]().WhereEq("name", name).First(ctx))
}

func (RoleRepository) Create(ctx context.Context, name, description string) (models.Role, error) {
	role := models.Role{Name: name, Description: description}
	err := model.Create(ctx, &role)

	return role, err
}

func (RoleRepository) Update(ctx context.Context, id uuid.UUID, name, description string) error {
	_, err := model.Query[models.Role]().WhereEq("id", id).Update(ctx, db.Values{
		"name":        name,
		"description": description,
		"updated_at":  time.Now(),
	})

	return err
}

func (RoleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := model.Query[models.Role]().WhereEq("id", id).Delete(ctx)

	return err
}

// NameTaken reports whether another role (not `except`) already uses the name.
func (RoleRepository) NameTaken(ctx context.Context, name string, except uuid.UUID) (bool, error) {
	query := model.Query[models.Role]().WhereEq("name", name)
	if except != (uuid.UUID{}) {
		query = query.Where("id", "!=", except)
	}

	return query.Exists(ctx)
}

// SyncPermissions replaces the role's permissions with exactly permissionIDs.
func (RoleRepository) SyncPermissions(ctx context.Context, role *models.Role, permissionIDs []uuid.UUID) error {
	_, err := model.Sync(ctx, role, "permissions", permissionIDs)

	return err
}
