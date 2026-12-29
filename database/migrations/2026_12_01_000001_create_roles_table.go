package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRolesTable(ctx context.Context) error {
	return schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name").Length(60).Unique()
		table.String("description").Default("")
		table.Timestamps()
	})
}
