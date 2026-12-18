package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/questionbank"
)

type ImportSummary struct {
	Exam    string `json:"exam"`
	Created int    `json:"created"`
	Updated int    `json:"updated"`
	Retired int    `json:"retired"`
}

// ImportQuestionBank は問題集ファイルを取り込む。同じ「試験 + 問題 ID」は上書きし、
// ファイルにない問題は残す。途中で失敗したら何も取り込まない。
func ImportQuestionBank(ctx context.Context, file questionbank.File) (ImportSummary, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (ImportSummary, error) {
		exam, _, err := model.UpdateOrCreate[models.Exam](ctx,
			db.Values{"code": file.Exam.Code},
			db.Values{"name": file.Exam.Name},
		)
		if err != nil {
			return ImportSummary{}, err
		}

		summary := ImportSummary{Exam: exam.Name}
		categoryIDs := map[string]int64{}
		for _, q := range file.Questions {
			categoryID, ok := categoryIDs[q.Category]
			if !ok {
				category, _, err := model.FirstOrCreate[models.Category](ctx,
					db.Values{"exam_id": exam.ID, "name": q.Category}, nil,
				)
				if err != nil {
					return ImportSummary{}, err
				}
				categoryID = category.ID
				categoryIDs[q.Category] = categoryID
			}

			created, err := importQuestion(ctx, exam.ID, categoryID, q)
			if err != nil {
				return ImportSummary{}, err
			}

			switch {
			case q.Retired:
				summary.Retired++
			case created:
				summary.Created++
			default:
				summary.Updated++
			}
		}

		return summary, nil
	})
}

func importQuestion(ctx context.Context, examID, categoryID int64, q questionbank.Question) (created bool, err error) {
	question, err := model.Query[models.Question]().
		WhereEq("exam_id", examID).
		WhereEq("external_id", q.ID).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return false, err
	}
	created = db.IsNotFound(err)

	if created {
		question = models.Question{
			CategoryID:       categoryID,
			ExternalID:       q.ID,
			Format:           models.QuestionFormat(q.Format),
			Body:             q.Body,
			Explanation:      optional(q.Explanation),
			FixedChoiceOrder: q.FixedChoiceOrder,
			RetiredAt:        retiredAt(ctx, q, nil),
		}
		if err := model.Create(ctx, &question); err != nil {
			return false, err
		}
	} else {
		err := model.Update(ctx, &question, db.Values{
			"category_id":        categoryID,
			"format":             models.QuestionFormat(q.Format),
			"body":               q.Body,
			"explanation":        optional(q.Explanation),
			"fixed_choice_order": q.FixedChoiceOrder,
			"retired_at":         retiredAt(ctx, q, question.RetiredAt),
		})
		if err != nil {
			return false, err
		}
		if _, err := model.Query[models.Choice]().WhereEq("question_id", question.ID).Delete(ctx); err != nil {
			return false, err
		}
	}

	for i, c := range q.Choices {
		choice := models.Choice{
			QuestionID:  question.ID,
			Key:         c.Key,
			Body:        c.Body,
			Correct:     c.Correct,
			Explanation: optional(c.Explanation),
			Position:    int64(i + 1),
		}
		if err := model.Create(ctx, &choice); err != nil {
			return false, err
		}
	}

	return created, nil
}

// retiredAt は、すでに廃止済みの問題なら最初に廃止した日時を残す...
func retiredAt(ctx context.Context, q questionbank.Question, current *time.Time) *time.Time {
	if !q.Retired {
		return nil
	}
	if current != nil {
		return current
	}
	now := date.Now(ctx)

	return &now
}

func optional(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}
