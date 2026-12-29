package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAccessTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "access_tokens", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
		// Only the SHA-256 of the token is stored: a database leak yields no usable credentials.
		table.Char("token_hash").Length(64).Unique()
		table.Timestamp("expires_at").Index()
		table.Timestamps()
	})
}
