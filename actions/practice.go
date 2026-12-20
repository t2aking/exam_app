package actions

import (
	"context"
	"math/rand/v2"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// 出題モード。
const (
	ModeCategory   = "category"   // 分野を指定して出題
	ModeReview     = "review"     // 復習対象（models.NeedsReview）だけを出題
	ModeWeak       = "weak"       // 苦手なものほど選ばれやすく出題（weakness.go）
	ModeBookmarked = "bookmarked" // 「あとで見直す」印の付いた問題だけを出題
)

// Practice は 1 回分の出題。HTTP セッションに入れて、解答を受け付ける問題を決める。
type Practice struct {
	ExamID      int64   `json:"exam_id"`
	Mode        string  `json:"mode"`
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

// StartPractice は、試験の指定した分野から出題する問題をランダムに選ぶ。limit が 0 なら全部。
func StartPractice(ctx context.Context, examID int64, categoryIDs []int64, limit int, mode string) (Practice, error) {
	if mode == ModeReview {
		ids, err := ReviewQuestionIDs(ctx, examID, categoryIDs)
		if err != nil {
			return Practice{}, err
		}
		rand.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
		if limit > 0 && len(ids) > limit {
			ids = ids[:limit]
		}

		return Practice{ExamID: examID, Mode: ModeReview, QuestionIDs: ids}, nil
	}

	if mode == ModeWeak {
		questions, err := withHistory(activeQuestions(examID, categoryIDs)).Get(ctx)
		if err != nil {
			return Practice{}, err
		}

		return Practice{ExamID: examID, Mode: ModeWeak, QuestionIDs: pickWeak(questions, limit, rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))}, nil
	}

	query := activeQuestions(examID, categoryIDs).InRandomOrder()
	if mode != ModeBookmarked {
		mode = ModeCategory
	} else {
		query = query.WhereNotNull("bookmarked_at")
	}
	if limit > 0 {
		query = query.Limit(limit)
	}
	ids, err := query.Pluck[int64](ctx, "id")
	if err != nil {
		return Practice{}, err
	}

	return Practice{ExamID: examID, Mode: mode, QuestionIDs: ids}, nil
}

// BookmarkCounts は、試験の分野ごとの「あとで見直す」印の付いた問題数を返す。廃止した問題は数えない。
func BookmarkCounts(ctx context.Context, examID int64) (map[int64]int, error) {
	categoryIDs, err := activeQuestions(examID, nil).WhereNotNull("bookmarked_at").Pluck[int64](ctx, "category_id")
	if err != nil {
		return nil, err
	}

	counts := map[int64]int{}
	for _, id := range categoryIDs {
		counts[id]++
	}

	return counts, nil
}

// ReviewQuestionIDs は、試験の指定した分野（空なら全分野）の復習対象の問題を返す。
func ReviewQuestionIDs(ctx context.Context, examID int64, categoryIDs []int64) ([]int64, error) {
	questions, err := awaitingReview(ctx, examID, categoryIDs)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, len(questions))
	for i, q := range questions {
		ids[i] = q.ID
	}

	return ids, nil
}

// ReviewCounts は、試験の分野ごとの復習対象の問題数を返す。
func ReviewCounts(ctx context.Context, examID int64) (map[int64]int, error) {
	questions, err := awaitingReview(ctx, examID, nil)
	if err != nil {
		return nil, err
	}

	counts := map[int64]int{}
	for _, q := range questions {
		counts[q.CategoryID]++
	}

	return counts, nil
}

func awaitingReview(ctx context.Context, examID int64, categoryIDs []int64) ([]models.Question, error) {
	questions, err := withHistory(activeQuestions(examID, categoryIDs).Has("attempts")).Get(ctx)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(questions, func(q models.Question) bool { return !models.NeedsReview(q.Attempts) }), nil
}

// withHistory は解答履歴を古い順に読み込む。
func withHistory(query *model.Builder[models.Question]) *model.Builder[models.Question] {
	return query.WithQuery("attempts", func(q *model.Builder[models.Attempt]) *model.Builder[models.Attempt] {
		return q.OrderBy("answered_at").OrderBy("id")
	})
}

func activeQuestions(examID int64, categoryIDs []int64) *model.Builder[models.Question] {
	query := models.Question{}.Active(model.Query[models.Question]()).WhereEq("exam_id", examID)
	if len(categoryIDs) > 0 {
		query = query.WhereIn("category_id", categoryIDs)
	}

	return query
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
