package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRoleUserTable(ctx context.Context) error {
	return schema.Create(ctx, "role_user", func(table *schema.Blueprint) {
		table.ForeignUUID("role_id").Constrained().CascadeOnDelete()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()

		// A user can hold a role only once.
		table.Primary("role_id", "user_id")
	})
}
