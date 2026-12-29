package repositories

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/model"

	"app/models"
)

type AccessTokenRepository struct{}

func NewAccessTokenRepository() *AccessTokenRepository { return &AccessTokenRepository{} }

func (AccessTokenRepository) Create(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error {
	token := models.AccessToken{UserID: userID, TokenHash: tokenHash, ExpiresAt: expiresAt}

	return model.Create(ctx, &token)
}

// FindByHash returns nil when there is no such token.
func (AccessTokenRepository) FindByHash(ctx context.Context, tokenHash string) (*models.AccessToken, error) {
	return orNil(model.Query[models.AccessToken]().WhereEq("token_hash", tokenHash).First(ctx))
}

func (AccessTokenRepository) DeleteForUser(ctx context.Context, userID uuid.UUID) error {
	_, err := model.Query[models.AccessToken]().WhereEq("user_id", userID).Delete(ctx)

	return err
}

// DeleteExpiredBefore returns how many rows were removed.
func (AccessTokenRepository) DeleteExpiredBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	return model.Query[models.AccessToken]().Where("expires_at", "<", cutoff).Delete(ctx)
}
