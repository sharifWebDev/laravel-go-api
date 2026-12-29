package models

import (
	"time"
	"uuid"

	"go.laravel.com/model"
)

// AccessToken is a short-lived bearer token. Only its SHA-256 hash is stored.
type AccessToken struct {
	model.Model

	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	TokenHash string    `json:"-"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
