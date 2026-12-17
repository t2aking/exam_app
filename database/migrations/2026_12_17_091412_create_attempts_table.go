package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAttemptsTable(ctx context.Context) error {
	return schema.Create(ctx, "attempts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		table.Boolean("correct")
		// 選択肢 ID ではなくキーで持つ。再取り込みで選択肢の行が作り直されても履歴が壊れないようにするため
		table.JSON("selected_choice_keys")
		table.Timestamp("answered_at")

		table.Index("question_id", "answered_at")
	})
}
