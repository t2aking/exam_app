package models

import (
	"time"

	"go.laravel.com/db"
)

type Attempt struct {
	ID                 int64             `json:"id"`
	QuestionID         int64             `json:"question_id"`
	Correct            bool              `json:"correct"`
	SelectedChoiceKeys db.JSON[[]string] `json:"selected_choice_keys"`
	AnsweredAt         time.Time         `json:"answered_at"`

	Question *Question `json:"question,omitzero" model:"belongs_to"`
}

// ReviewStreak は、復習対象から外れるのに必要な、最後の不正解のあとの連続正解数。
const ReviewStreak = 2

// NeedsReview は、古い順に並んだ 1 問分の解答履歴から、その問題が復習対象かを返す。
// 一度でも間違えた問題は、最後の不正解のあと ReviewStreak 回続けて正解するまで対象に残る。
func NeedsReview(attempts []Attempt) bool {
	streak := 0
	wrong := false
	for _, a := range attempts {
		if a.Correct {
			streak++
			continue
		}
		wrong = true
		streak = 0
	}

	return wrong && streak < ReviewStreak
}

// ReviewRemaining は、復習対象から外れるまでにあと何回続けて正解すればよいか。復習対象でなければ 0。
func ReviewRemaining(attempts []Attempt) int {
	if !NeedsReview(attempts) {
		return 0
	}
	streak := 0
	for _, a := range attempts {
		streak++
		if !a.Correct {
			streak = 0
		}
	}

	return ReviewStreak - streak
}
