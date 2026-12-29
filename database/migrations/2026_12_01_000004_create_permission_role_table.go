package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPermissionRoleTable(ctx context.Context) error {
	return schema.Create(ctx, "permission_role", func(table *schema.Blueprint) {
		table.ForeignUUID("permission_id").Constrained().CascadeOnDelete()
		table.ForeignUUID("role_id").Constrained().CascadeOnDelete()

		table.Primary("permission_id", "role_id")
	})
}
