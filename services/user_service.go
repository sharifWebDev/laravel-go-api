package services

import (
	"context"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/pagination"

	"app/apperrors"
	"app/models"
	"app/repositories"
)

type UserService struct {
	users  *repositories.UserRepository
	tokens *TokenService
}

func NewUserService(users *repositories.UserRepository, tokens *TokenService) *UserService {
	return &UserService{users: users, tokens: tokens}
}

func (s *UserService) Paginate(ctx context.Context, page pagination.Page) (*pagination.Paginator[models.User], error) {
	return s.users.Paginate(ctx, page)
}

// Find returns the user with roles and permissions loaded; a missing user is a 404.
func (s *UserService) Find(ctx context.Context, id uuid.UUID) (models.User, error) {
	return s.users.FindWithAccess(ctx, id)
}

func (s *UserService) Create(ctx context.Context, fullName, email, password string, roleIDs []uuid.UUID) (models.User, error) {
	passwordHash, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, err
	}

	var id uuid.UUID

	// Atomicity: the user row and its role links commit together or not at all.
	err = db.Transaction(ctx, func(ctx context.Context) error {
		user, err := s.users.Create(ctx, fullName, email, passwordHash)
		if err != nil {
			return err
		}
		id = user.ID

		return s.users.AttachRoles(ctx, &user, roleIDs)
	})
	if err != nil {
		return models.User{}, err
	}

	return s.Find(ctx, id)
}

func (s *UserService) Update(ctx context.Context, actorID uuid.UUID, user models.User, fullName, email string, enabled, accountNonLocked bool) (models.User, error) {
	disabling := !enabled || !accountNonLocked
	if actorID == user.ID && disabling {
		return models.User{}, apperrors.ErrCannotDisableSelf
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := s.users.UpdateProfile(ctx, user.ID, fullName, email, enabled, !accountNonLocked); err != nil {
			return err
		}

		// A disabled or locked account must not keep any live session.
		if disabling {
			return s.tokens.RevokeAll(ctx, user.ID)
		}

		return nil
	})
	if err != nil {
		return models.User{}, err
	}

	return s.Find(ctx, user.ID)
}

func (s *UserService) AssignRoles(ctx context.Context, user models.User, roleIDs []uuid.UUID) (models.User, error) {
	if err := s.users.SyncRoles(ctx, &user, roleIDs); err != nil {
		return models.User{}, err
	}

	return s.Find(ctx, user.ID)
}

func (s *UserService) Delete(ctx context.Context, actorID uuid.UUID, user models.User) error {
	if actorID == user.ID {
		return apperrors.ErrCannotDeleteSelf
	}

	return s.users.Delete(ctx, user.ID)
}
