package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createQuestionsTable(ctx context.Context) error {
	return schema.Create(ctx, "questions", func(table *schema.Blueprint) {
		table.ID()
		// 問題 ID を「試験ごとに一意」にするため、categories.exam_id と同じ値をここにも持つ
		table.ForeignID("exam_id").Constrained().CascadeOnDelete()
		table.ForeignID("category_id").Constrained().CascadeOnDelete()
		table.String("external_id")
		table.Enum("format", "single", "multiple")
		table.Text("body")
		table.Text("explanation").Nullable()
		table.Boolean("fixed_choice_order").Default(false)
		table.Timestamp("retired_at").Nullable()
		table.Timestamps()

		table.Unique("exam_id", "external_id")
		table.Index("category_id")
	})
}
