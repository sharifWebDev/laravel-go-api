package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRefreshTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "refresh_tokens", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
		// Links a rotation chain: replaying a spent token revokes the whole family.
		table.UUID("family_id").Index()
		table.Char("token_hash").Length(64).Unique()
		table.Timestamp("expires_at").Index()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()
	})
}
