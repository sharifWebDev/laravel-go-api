package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("full_name").Length(120)
		// Normalised to lower case on the way in; the unique index is the race-proof
		// final guard against duplicate accounts.
		table.String("email").Length(190).Unique()
		table.String("password")
		table.RememberToken()
		table.Boolean("is_active").Default(true)
		table.Boolean("is_locked").Default(false)
		table.Integer("failed_login_attempts").Default(0)
		table.Timestamp("locked_until").Nullable()
		table.Timestamps()
	})
}
