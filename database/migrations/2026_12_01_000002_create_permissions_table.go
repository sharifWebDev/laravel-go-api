package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPermissionsTable(ctx context.Context) error {
	return schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name").Length(100).Unique()
		table.String("description").Default("")
		table.Timestamps()
	})
}
