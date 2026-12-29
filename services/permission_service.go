package services

import (
	"context"

	"go.laravel.com/pagination"

	"app/apperrors"
	"app/models"
	"app/repositories"
)

type PermissionService struct {
	permissions *repositories.PermissionRepository
}

func NewPermissionService(permissions *repositories.PermissionRepository) *PermissionService {
	return &PermissionService{permissions: permissions}
}

func (s *PermissionService) Paginate(ctx context.Context, page pagination.Page) (*pagination.Paginator[models.Permission], error) {
	return s.permissions.Paginate(ctx, page)
}

func (s *PermissionService) Create(ctx context.Context, name, description string) (models.Permission, error) {
	return s.permissions.Create(ctx, name, description)
}

func (s *PermissionService) Update(ctx context.Context, permission models.Permission, name, description string) (models.Permission, error) {
	// Renaming a permission the API itself checks would silently disable an endpoint's authorization.
	if permission.IsSystem() && permission.Name != name {
		return models.Permission{}, apperrors.ErrProtectedResource
	}

	if err := s.permissions.Update(ctx, permission.ID, name, description); err != nil {
		return models.Permission{}, err
	}

	return s.permissions.Find(ctx, permission.ID)
}

func (s *PermissionService) Delete(ctx context.Context, permission models.Permission) error {
	if permission.IsSystem() {
		return apperrors.ErrProtectedResource
	}

	return s.permissions.Delete(ctx, permission.ID)
}
