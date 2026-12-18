package models

import "time"

type Exam struct {
	ID        int64     `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Categories     []Category `json:"categories,omitzero" model:"has_many"`
	Questions      []Question `json:"questions,omitzero" model:"has_many"`
	QuestionsCount *int       `json:"questions_count,omitzero" model:"count"`
}
