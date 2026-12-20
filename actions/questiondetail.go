package actions

import (
	"go.laravel.com/model"

	"app/models"
)

type QuestionDetail struct {
	ID              int64          `json:"id"`
	ExternalID      string         `json:"external_id"`
	Exam            ExamRef        `json:"exam"`
	Category        string         `json:"category"`
	Format          string         `json:"format"`
	Body            string         `json:"body"`
	Explanation     *string        `json:"explanation"`
	Choices         []ChoiceDetail `json:"choices"`
	Retired         bool           `json:"retired"`
	Bookmarked      bool           `json:"bookmarked"`
	Note            *string        `json:"note"`
	Status          string         `json:"status"`
	ReviewRemaining int            `json:"review_remaining"`
	Accuracy        *float64       `json:"accuracy"`
	Tally
}

type ExamRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ChoiceDetail struct {
	Key         string  `json:"key"`
	Body        string  `json:"body"`
	Correct     bool    `json:"correct"`
	Explanation *string `json:"explanation"`
}

type AttemptDetail struct {
	ID         int64            `json:"id"`
	AnsweredAt string           `json:"answered_at"` // 日本時間。例: 2026-12-18 09:30
	Correct    bool             `json:"correct"`
	Selected   []SelectedChoice `json:"selected"`
}

// SelectedChoice は解答で選んだ選択肢。取り込み直しで選択肢がなくなっていれば Body は nil。
type SelectedChoice struct {
	Key  string  `json:"key"`
	Body *string `json:"body"`
}

// QuestionWithHistory は、詳細の表示に使う関連（試験・分野・表示順の選択肢・古い順の解答履歴）を読み込むクエリ。廃止した問題も含む。
func QuestionWithHistory() *model.Builder[models.Question] {
	return withHistory(model.Query[models.Question]().
		With("exam").
		With("category").
		WithQuery("choices", func(q *model.Builder[models.Choice]) *model.Builder[models.Choice] {
			return q.OrderBy("position")
		}))
}

// DetailOf は、問題と正解・解説、新しい順の解答履歴を返す。QuestionWithHistory で読み込んだ問題を渡すこと。
func DetailOf(q models.Question) (QuestionDetail, []AttemptDetail) {
	tally := tallyOf(q)
	detail := QuestionDetail{
		ID:              q.ID,
		ExternalID:      q.ExternalID,
		Exam:            ExamRef{ID: q.Exam.ID, Name: q.Exam.Name},
		Category:        q.Category.Name,
		Format:          string(q.Format),
		Body:            q.Body,
		Explanation:     q.Explanation,
		Choices:         make([]ChoiceDetail, len(q.Choices)),
		Retired:         q.RetiredAt != nil,
		Bookmarked:      q.BookmarkedAt != nil,
		Note:            q.Note,
		Status:          StatusOf(q),
		ReviewRemaining: models.ReviewRemaining(q.Attempts),
		Accuracy:        tally.Accuracy(),
		Tally:           tally,
	}
	bodies := map[string]string{}
	for i, c := range q.Choices {
		detail.Choices[i] = ChoiceDetail{Key: c.Key, Body: c.Body, Correct: c.Correct, Explanation: c.Explanation}
		bodies[c.Key] = c.Body
	}

	attempts := make([]AttemptDetail, len(q.Attempts))
	for i, a := range q.Attempts {
		selected := make([]SelectedChoice, len(a.SelectedChoiceKeys.V))
		for j, key := range a.SelectedChoiceKeys.V {
			selected[j] = SelectedChoice{Key: key}
			if body, ok := bodies[key]; ok {
				selected[j].Body = &body
			}
		}
		attempts[len(attempts)-1-i] = AttemptDetail{
			ID:         a.ID,
			AnsweredAt: a.AnsweredAt.In(japan).Format("2006-01-02 15:04"),
			Correct:    a.Correct,
			Selected:   selected,
		}
	}

	return detail, attempts
}
