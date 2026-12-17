package models

import "time"

type Category struct {
	ID        int64     `json:"id"`
	ExamID    int64     `json:"exam_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Exam      *Exam      `json:"exam,omitzero" model:"belongs_to"`
	Questions []Question `json:"questions,omitzero" model:"has_many"`
}
