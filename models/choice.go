package models

import "time"

type Choice struct {
	ID          int64     `json:"id"`
	QuestionID  int64     `json:"question_id"`
	Key         string    `json:"key"`
	Body        string    `json:"body"`
	Correct     bool      `json:"correct"`
	Explanation *string   `json:"explanation"`
	Position    int64     `json:"position"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Question *Question `json:"question,omitzero" model:"belongs_to"`
}
