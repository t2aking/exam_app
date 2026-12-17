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
