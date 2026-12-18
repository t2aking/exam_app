package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Practice は 1 回分の出題。HTTP セッションに入れて、解答を受け付ける問題を決める。
type Practice struct {
	ExamID      int64   `json:"exam_id"`
	QuestionIDs []int64 `json:"question_ids"`
}

func (p Practice) Includes(questionID int64) bool {
	for _, id := range p.QuestionIDs {
		if id == questionID {
			return true
		}
	}

	return false
}

// StartPractice は、試験の指定した分野から出題対象の問題をランダムに選ぶ。limit が 0 なら全部。
func StartPractice(ctx context.Context, examID int64, categoryIDs []int64, limit int) (Practice, error) {
	query := models.Question{}.Active(model.Query[models.Question]()).
		WhereEq("exam_id", examID).
		WhereIn("category_id", categoryIDs).
		InRandomOrder()
	if limit > 0 {
		query = query.Limit(limit)
	}

	ids, err := query.Pluck[int64](ctx, "id")
	if err != nil {
		return Practice{}, err
	}

	return Practice{ExamID: examID, QuestionIDs: ids}, nil
}

type AnswerResult struct {
	Correct     bool           `json:"correct"`
	CorrectKeys []string       `json:"correct_keys"`
	Explanation *string        `json:"explanation"`
	Choices     []ChoiceReview `json:"choices"`
}

type ChoiceReview struct {
	Key         string  `json:"key"`
	Correct     bool    `json:"correct"`
	Explanation *string `json:"explanation"`
}

// AnswerQuestion は解答を採点して解答履歴に残し、正解と解説を返す。
func AnswerQuestion(ctx context.Context, questionID int64, keys []string) (AnswerResult, error) {
	question, err := model.Query[models.Question]().
		WithQuery("choices", func(q *model.Builder[models.Choice]) *model.Builder[models.Choice] {
			return q.OrderBy("position")
		}).
		Find(ctx, questionID)
	if err != nil {
		return AnswerResult{}, err
	}

	result := AnswerResult{
		Correct:     question.IsAnsweredBy(keys),
		CorrectKeys: question.CorrectKeys(),
		Explanation: question.Explanation,
	}
	for _, c := range question.Choices {
		result.Choices = append(result.Choices, ChoiceReview{Key: c.Key, Correct: c.Correct, Explanation: c.Explanation})
	}

	attempt := models.Attempt{
		QuestionID:         question.ID,
		Correct:            result.Correct,
		SelectedChoiceKeys: db.JSON[[]string]{V: keys},
		AnsweredAt:         date.Now(ctx),
	}
	if err := model.Create(ctx, &attempt); err != nil {
		return AnswerResult{}, err
	}

	return result, nil
}
