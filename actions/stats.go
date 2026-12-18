package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// Tally は解答の数と正解の数。
type Tally struct {
	Answered int `json:"answered"`
	Correct  int `json:"correct"`
}

func (t *Tally) add(o Tally) {
	t.Answered += o.Answered
	t.Correct += o.Correct
}

// Accuracy は正答率。まだ解答がなければ nil。
func (t Tally) Accuracy() *float64 {
	if t.Answered == 0 {
		return nil
	}
	rate := float64(t.Correct) / float64(t.Answered)

	return &rate
}

type ExamSummary struct {
	ID             int64             `json:"id"`
	Name           string            `json:"name"`
	QuestionsCount int               `json:"questions_count"`
	ReviewCount    int               `json:"review_count"`
	Categories     []CategorySummary `json:"categories"`
	Tally
}

type CategorySummary struct {
	ID             int64    `json:"id"`
	Name           string   `json:"name"`
	QuestionsCount int      `json:"questions_count"`
	ReviewCount    int      `json:"review_count"`
	Accuracy       *float64 `json:"accuracy"`
	Tally
}

// ExamSummaries は、試験ごと・分野ごとの問題数、正答率、復習待ちの数を返す。廃止した問題は数えない。
func ExamSummaries(ctx context.Context) ([]ExamSummary, error) {
	exams, err := model.Query[models.Exam]().
		WithQuery("categories", func(q *model.Builder[models.Category]) *model.Builder[models.Category] {
			return q.OrderBy("name")
		}).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	questions, err := withHistory(models.Question{}.Active(model.Query[models.Question]())).Get(ctx)
	if err != nil {
		return nil, err
	}

	byCategory := map[int64][]models.Question{}
	for _, q := range questions {
		byCategory[q.CategoryID] = append(byCategory[q.CategoryID], q)
	}

	summaries := make([]ExamSummary, 0, len(exams))
	for _, exam := range exams {
		summary := ExamSummary{ID: exam.ID, Name: exam.Name, Categories: []CategorySummary{}}
		for _, category := range exam.Categories {
			c := CategorySummary{ID: category.ID, Name: category.Name}
			for _, q := range byCategory[category.ID] {
				c.QuestionsCount++
				c.add(tallyOf(q))
				if models.NeedsReview(q.Attempts) {
					c.ReviewCount++
				}
			}
			c.Accuracy = c.Tally.Accuracy()

			summary.QuestionsCount += c.QuestionsCount
			summary.ReviewCount += c.ReviewCount
			summary.add(c.Tally)
			summary.Categories = append(summary.Categories, c)
		}
		summaries = append(summaries, summary)
	}

	return summaries, nil
}

func tallyOf(q models.Question) Tally {
	t := Tally{Answered: len(q.Attempts)}
	for _, a := range q.Attempts {
		if a.Correct {
			t.Correct++
		}
	}

	return t
}
