package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createChoicesTable(ctx context.Context) error {
	return schema.Create(ctx, "choices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		table.String("key")
		table.Text("body")
		table.Boolean("correct")
		table.Text("explanation").Nullable()
		table.Integer("position")
		table.Timestamps()

		table.Unique("question_id", "key")
	})
}
