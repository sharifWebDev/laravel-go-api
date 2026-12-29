package models

import (
	"time"
	"uuid"

	"go.laravel.com/model"
)

// RefreshToken is a single-use, rotating token. Only its SHA-256 hash is stored.
// FamilyID links a rotation chain so replaying a spent token can revoke the whole chain.
type RefreshToken struct {
	model.Model

	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	FamilyID  uuid.UUID  `json:"family_id"`
	TokenHash string     `json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
