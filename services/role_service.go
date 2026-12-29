package services

import (
	"context"
	"uuid"

	"go.laravel.com/pagination"

	"app/apperrors"
	"app/models"
	"app/repositories"
)

type RoleService struct {
	roles *repositories.RoleRepository
}

func NewRoleService(roles *repositories.RoleRepository) *RoleService {
	return &RoleService{roles: roles}
}

func (s *RoleService) Paginate(ctx context.Context, page pagination.Page) (*pagination.Paginator[models.Role], error) {
	return s.roles.Paginate(ctx, page)
}

// Find returns the role with its permissions loaded; a missing role is a 404.
func (s *RoleService) Find(ctx context.Context, id uuid.UUID) (models.Role, error) {
	return s.roles.FindWithPermissions(ctx, id)
}

func (s *RoleService) Create(ctx context.Context, name, description string) (models.Role, error) {
	role, err := s.roles.Create(ctx, name, description)
	if err != nil {
		return models.Role{}, err
	}

	return s.Find(ctx, role.ID)
}

func (s *RoleService) Update(ctx context.Context, role models.Role, name, description string) (models.Role, error) {
	// Built-in roles are part of the code contract and can't be renamed.
	if role.IsSystem() && role.Name != name {
		return models.Role{}, apperrors.ErrProtectedResource
	}

	if err := s.roles.Update(ctx, role.ID, name, description); err != nil {
		return models.Role{}, err
	}

	return s.Find(ctx, role.ID)
}

func (s *RoleService) AssignPermissions(ctx context.Context, role models.Role, permissionIDs []uuid.UUID) (models.Role, error) {
	if err := s.roles.SyncPermissions(ctx, &role, permissionIDs); err != nil {
		return models.Role{}, err
	}

	return s.Find(ctx, role.ID)
}

func (s *RoleService) Delete(ctx context.Context, role models.Role) error {
	if role.IsSystem() {
		return apperrors.ErrProtectedResource
	}

	return s.roles.Delete(ctx, role.ID)
}
