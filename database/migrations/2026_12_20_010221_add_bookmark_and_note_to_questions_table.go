package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// 印とメモは問題の行に持つ。取り込み直しは同じ行を更新し、この 2 列には触れないので消えない
func addBookmarkAndNoteToQuestionsTable(ctx context.Context) error {
	return schema.Alter(ctx, "questions", func(table *schema.Blueprint) {
		table.Timestamp("bookmarked_at").Nullable()
		table.Text("note").Nullable()
	})
}
