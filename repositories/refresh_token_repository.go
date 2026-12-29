package repositories

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type RefreshTokenRepository struct{}

func NewRefreshTokenRepository() *RefreshTokenRepository { return &RefreshTokenRepository{} }

func (RefreshTokenRepository) Create(ctx context.Context, userID, familyID uuid.UUID, tokenHash string, expiresAt time.Time) error {
	token := models.RefreshToken{UserID: userID, FamilyID: familyID, TokenHash: tokenHash, ExpiresAt: expiresAt}

	return model.Create(ctx, &token)
}

// FindByHash returns nil when there is no such token.
func (RefreshTokenRepository) FindByHash(ctx context.Context, tokenHash string) (*models.RefreshToken, error) {
	return orNil(model.Query[models.RefreshToken]().WhereEq("token_hash", tokenHash).First(ctx))
}

// Spend marks a *live* token as used and returns how many rows changed. The condition is part
// of the UPDATE, so when two requests race with the same token exactly one gets 1.
func (RefreshTokenRepository) Spend(ctx context.Context, id uuid.UUID) (int64, error) {
	return model.Query[models.RefreshToken]().
		WhereEq("id", id).
		WhereNull("revoked_at").
		Update(ctx, db.Values{"revoked_at": time.Now(), "updated_at": time.Now()})
}

func (RefreshTokenRepository) RevokeFamily(ctx context.Context, familyID uuid.UUID) error {
	_, err := model.Query[models.RefreshToken]().
		WhereEq("family_id", familyID).
		WhereNull("revoked_at").
		Update(ctx, db.Values{"revoked_at": time.Now(), "updated_at": time.Now()})

	return err
}

func (RefreshTokenRepository) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	_, err := model.Query[models.RefreshToken]().
		WhereEq("user_id", userID).
		WhereNull("revoked_at").
		Update(ctx, db.Values{"revoked_at": time.Now(), "updated_at": time.Now()})

	return err
}

// DeleteExpiredBefore returns how many rows were removed.
func (RefreshTokenRepository) DeleteExpiredBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	return model.Query[models.RefreshToken]().Where("expires_at", "<", cutoff).Delete(ctx)
}
