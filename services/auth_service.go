package services

import (
	"context"
	"log/slog"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/hash"

	"app/apperrors"
	"app/models"
	"app/repositories"
)

// AuthenticatedSession is a user (with roles and permissions loaded) and the tokens just issued.
type AuthenticatedSession struct {
	User    models.User
	Session Session
}

type AuthService struct {
	security Security
	users    *repositories.UserRepository
	roles    *repositories.RoleRepository
	tokens   *TokenService
}

func NewAuthService(security Security, users *repositories.UserRepository, roles *repositories.RoleRepository, tokens *TokenService) *AuthService {
	return &AuthService{security: security, users: users, roles: roles, tokens: tokens}
}

func (s *AuthService) Register(ctx context.Context, fullName, email, password string) (AuthenticatedSession, error) {
	passwordHash, err := hash.Make(ctx, password)
	if err != nil {
		return AuthenticatedSession{}, err
	}

	var (
		userID  uuid.UUID
		session Session
	)

	// Atomicity: account, role assignment and first session commit together.
	err = db.Transaction(ctx, func(ctx context.Context) error {
		user, err := s.users.Create(ctx, fullName, email, passwordHash)
		if err != nil {
			return err
		}

		defaultRole, err := s.roles.FindByName(ctx, models.RoleUser)
		if err != nil {
			return err
		}
		if defaultRole == nil {
			return apperrors.ErrMissingDefaultRole
		}
		if err := s.users.AttachRoles(ctx, &user, []uuid.UUID{defaultRole.ID}); err != nil {
			return err
		}

		session, err = s.tokens.Issue(ctx, user, newID())
		userID = user.ID

		return err
	})
	if err != nil {
		return AuthenticatedSession{}, err
	}

	return s.authenticated(ctx, userID, session)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (AuthenticatedSession, error) {
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		return AuthenticatedSession{}, err
	}
	if user == nil {
		// Burn the same CPU time as a real verification so response timing can't reveal
		// whether this email is registered.
		_, _ = hash.Make(ctx, password)

		return AuthenticatedSession{}, apperrors.ErrInvalidCredentials
	}

	locked := user.IsTemporarilyLocked()
	valid := hash.Check(password, user.Password)

	if locked {
		// Same generic answer as a wrong password: a lockout is never confirmed to someone who
		// doesn't already hold the correct credentials.
		slog.Warn("login attempt while temporarily locked", "user_id", user.ID)

		return AuthenticatedSession{}, apperrors.ErrInvalidCredentials
	}

	if !valid {
		if err := s.registerFailedLogin(ctx, user.ID); err != nil {
			return AuthenticatedSession{}, err
		}

		return AuthenticatedSession{}, apperrors.ErrInvalidCredentials
	}

	if !user.CanAuthenticate() {
		return AuthenticatedSession{}, apperrors.ErrAccountDisabled
	}

	if user.FailedLoginAttempts > 0 || user.LockedUntil != nil {
		if err := s.users.ResetFailedLogins(ctx, user.ID); err != nil {
			return AuthenticatedSession{}, err
		}
	}

	var session Session
	err = db.Transaction(ctx, func(ctx context.Context) error {
		session, err = s.tokens.Issue(ctx, *user, newID())

		return err
	})
	if err != nil {
		return AuthenticatedSession{}, err
	}

	return s.authenticated(ctx, user.ID, session)
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (AuthenticatedSession, error) {
	rotation, err := s.tokens.Rotate(ctx, refreshToken)
	if err != nil {
		return AuthenticatedSession{}, err
	}

	switch rotation.Outcome {
	case RotationRotated:
		return s.authenticated(ctx, rotation.User.ID, rotation.Session)
	case RotationDisabled:
		return AuthenticatedSession{}, apperrors.ErrAccountDisabled
	default:
		return AuthenticatedSession{}, apperrors.ErrInvalidRefreshToken
	}
}

// Logout is idempotent: unknown or already-revoked tokens are silently accepted.
func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	return s.tokens.RevokeFamilyOf(ctx, refreshToken)
}

func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, newPassword string) error {
	passwordHash, err := hash.Make(ctx, newPassword)
	if err != nil {
		return err
	}

	// Atomicity + Consistency: the new credential and the revocation of every old session land
	// together, so no old session survives a password change.
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := s.users.SetPassword(ctx, userID, passwordHash); err != nil {
			return err
		}

		return s.tokens.RevokeAll(ctx, userID)
	})
}

func (s *AuthService) Profile(ctx context.Context, userID uuid.UUID) (models.User, error) {
	return s.users.FindWithAccess(ctx, userID)
}

func (s *AuthService) registerFailedLogin(ctx context.Context, userID uuid.UUID) error {
	if err := s.users.IncrementFailedLogins(ctx, userID); err != nil {
		return err
	}

	attempts, err := s.users.FailedLoginAttempts(ctx, userID)
	if err != nil {
		return err
	}
	if attempts >= s.security.MaxFailedLogins {
		return s.users.LockUntil(ctx, userID, time.Now().Add(s.security.LockoutDuration))
	}

	return nil
}

func (s *AuthService) authenticated(ctx context.Context, userID uuid.UUID, session Session) (AuthenticatedSession, error) {
	user, err := s.users.FindWithAccess(ctx, userID)

	return AuthenticatedSession{User: user, Session: session}, err
}
