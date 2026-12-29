package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"
	"uuid"

	"go.laravel.com/db"

	"app/models"
	"app/repositories"
)

// Session is a freshly issued token pair.
type Session struct {
	AccessToken  string
	RefreshToken string
	ExpiresInMS  int64
}

// RotationOutcome says what happened to a presented refresh token.
type RotationOutcome int

const (
	// RotationInvalid: unknown or expired token.
	RotationInvalid RotationOutcome = iota
	// RotationRotated: the token was live; it is now spent and a fresh pair was issued.
	RotationRotated
	// RotationReused: an already-used token was replayed, so the whole family was revoked.
	RotationReused
	// RotationDisabled: the owner is disabled or locked, so the family was revoked.
	RotationDisabled
)

type Rotation struct {
	Outcome RotationOutcome
	User    models.User
	Session Session
}

type TokenService struct {
	security      Security
	users         *repositories.UserRepository
	accessTokens  *repositories.AccessTokenRepository
	refreshTokens *repositories.RefreshTokenRepository
}

func NewTokenService(
	security Security,
	users *repositories.UserRepository,
	accessTokens *repositories.AccessTokenRepository,
	refreshTokens *repositories.RefreshTokenRepository,
) *TokenService {
	return &TokenService{security: security, users: users, accessTokens: accessTokens, refreshTokens: refreshTokens}
}

// HashToken is the SHA-256 of a token - the only form that is ever stored.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

// generate returns 256 bits from the OS CSPRNG, hex encoded.
func generate() (string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}

	return hex.EncodeToString(buffer), nil
}

// Issue starts a session for user inside the refresh-token family familyID.
func (s *TokenService) Issue(ctx context.Context, user models.User, familyID uuid.UUID) (Session, error) {
	access, err := generate()
	if err != nil {
		return Session{}, err
	}
	refresh, err := generate()
	if err != nil {
		return Session{}, err
	}

	now := time.Now()
	if err := s.accessTokens.Create(ctx, user.ID, HashToken(access), now.Add(s.security.AccessTokenTTL)); err != nil {
		return Session{}, err
	}
	if err := s.refreshTokens.Create(ctx, user.ID, familyID, HashToken(refresh), now.Add(s.security.RefreshTokenTTL)); err != nil {
		return Session{}, err
	}

	return Session{AccessToken: access, RefreshToken: refresh, ExpiresInMS: s.security.AccessTokenTTL.Milliseconds()}, nil
}

// Authenticate resolves a bearer token to its owner. Expired tokens and disabled or locked
// accounts never authenticate. It returns nil when the token doesn't authenticate.
func (s *TokenService) Authenticate(ctx context.Context, bearer string) (*models.User, error) {
	token, err := s.accessTokens.FindByHash(ctx, HashToken(bearer))
	if err != nil || token == nil || token.ExpiresAt.Before(time.Now()) {
		return nil, err
	}

	user, err := s.users.Find(ctx, token.UserID)
	if err != nil || user == nil || !user.CanAuthenticate() {
		return nil, err
	}

	return user, nil
}

// Rotate implements single-use rotation. Replaying a spent token (which only an attacker holding
// a stolen copy would do) revokes the entire family, signing out attacker and victim alike.
func (s *TokenService) Rotate(ctx context.Context, raw string) (Rotation, error) {
	var result Rotation

	// Outcomes are returned (not raised) so the revocations commit with the transaction.
	err := db.Transaction(ctx, func(ctx context.Context) error {
		token, err := s.refreshTokens.FindByHash(ctx, HashToken(raw))
		if err != nil || token == nil {
			result.Outcome = RotationInvalid

			return err
		}

		if token.RevokedAt != nil {
			if err := s.refreshTokens.RevokeFamily(ctx, token.FamilyID); err != nil {
				return err
			}
			result.Outcome = RotationReused

			return s.accessTokens.DeleteForUser(ctx, token.UserID)
		}
		if token.ExpiresAt.Before(time.Now()) {
			result.Outcome = RotationInvalid

			return nil
		}

		user, err := s.users.Find(ctx, token.UserID)
		if err != nil || user == nil {
			result.Outcome = RotationInvalid

			return err
		}
		if !user.CanAuthenticate() {
			result.Outcome = RotationDisabled

			return s.refreshTokens.RevokeFamily(ctx, token.FamilyID)
		}

		// Conditional update: if two requests race with the same token, exactly one wins.
		spent, err := s.refreshTokens.Spend(ctx, token.ID)
		if err != nil || spent == 0 {
			result.Outcome = RotationInvalid

			return err
		}

		session, err := s.Issue(ctx, *user, token.FamilyID)
		if err != nil {
			return err
		}
		result = Rotation{Outcome: RotationRotated, User: *user, Session: session}

		return nil
	})

	return result, err
}

// RevokeFamilyOf revokes the family a refresh token belongs to. Unknown tokens are ignored
// (idempotent).
func (s *TokenService) RevokeFamilyOf(ctx context.Context, raw string) error {
	token, err := s.refreshTokens.FindByHash(ctx, HashToken(raw))
	if err != nil || token == nil {
		return err
	}

	return s.refreshTokens.RevokeFamily(ctx, token.FamilyID)
}

// RevokeAll ends every session of a user: all refresh tokens revoked, all access tokens deleted.
func (s *TokenService) RevokeAll(ctx context.Context, userID uuid.UUID) error {
	if err := s.refreshTokens.RevokeAllForUser(ctx, userID); err != nil {
		return err
	}

	return s.accessTokens.DeleteForUser(ctx, userID)
}

// PurgeExpired drops tokens that expired more than a day ago and returns how many were removed.
func (s *TokenService) PurgeExpired(ctx context.Context) (int64, error) {
	cutoff := time.Now().Add(-24 * time.Hour)

	access, err := s.accessTokens.DeleteExpiredBefore(ctx, cutoff)
	if err != nil {
		return 0, err
	}
	refresh, err := s.refreshTokens.DeleteExpiredBefore(ctx, cutoff)

	return access + refresh, err
}
