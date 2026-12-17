package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCategoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("exam_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Timestamps()

		table.Unique("exam_id", "name")
	})
}
