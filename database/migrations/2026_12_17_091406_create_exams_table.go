package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createExamsTable(ctx context.Context) error {
	return schema.Create(ctx, "exams", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.Timestamps()
	})
}
