package services

import (
	"context"
	"slices"

	"app/models"
	"app/repositories"
)

type AccessService struct {
	users *repositories.UserRepository
}

func NewAccessService(users *repositories.UserRepository) *AccessService {
	return &AccessService{users: users}
}

// Allows reports whether any of the user's roles grants permission.
//
// Permissions are read from the database on every check - never from the token - so a role
// change or a disabled account takes effect on the very next request.
func (s *AccessService) Allows(ctx context.Context, user models.User, permission string) (bool, error) {
	loaded, err := s.users.FindWithAccess(ctx, user.ID)
	if err != nil {
		return false, err
	}

	for _, role := range loaded.Roles {
		if slices.ContainsFunc(role.Permissions, func(granted models.Permission) bool { return granted.Name == permission }) {
			return true, nil
		}
	}

	return false, nil
}
