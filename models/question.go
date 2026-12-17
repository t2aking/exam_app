package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type QuestionFormat string

const (
	SingleChoice   QuestionFormat = "single"
	MultipleChoice QuestionFormat = "multiple"
)

type Question struct {
	ID               int64          `json:"id"`
	ExamID           int64          `json:"exam_id"`
	CategoryID       int64          `json:"category_id"`
	ExternalID       string         `json:"external_id"`
	Format           QuestionFormat `json:"format"`
	Body             string         `json:"body"`
	Explanation      *string        `json:"explanation"`
	FixedChoiceOrder bool           `json:"fixed_choice_order" db:",default"`
	RetiredAt        *time.Time     `json:"retired_at"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`

	Exam     *Exam     `json:"exam,omitzero" model:"belongs_to"`
	Category *Category `json:"category,omitzero" model:"belongs_to"`
	Choices  []Choice  `json:"choices,omitzero" model:"has_many"`
	Attempts []Attempt `json:"attempts,omitzero" model:"has_many"`
}

// exam_id は常に分野の試験と一致させる。Upsert はフックを通らないので、一括書き込みでは呼び出し側で設定すること
func (q *Question) Creating(ctx context.Context) error {
	examID, err := examOfCategory(ctx, q.CategoryID)
	if err != nil {
		return err
	}
	q.ExamID = examID

	return nil
}

func (q *Question) Updating(ctx context.Context, values db.Values) error {
	categoryID, ok := values["category_id"].(int64)
	if !ok {
		return nil
	}
	examID, err := examOfCategory(ctx, categoryID)
	if err != nil {
		return err
	}
	values["exam_id"] = examID

	return nil
}

func examOfCategory(ctx context.Context, categoryID int64) (int64, error) {
	category, err := model.Find[Category](ctx, categoryID)
	if err != nil {
		return 0, err
	}

	return category.ExamID, nil
}
