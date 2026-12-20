package actions

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/model"

	"app/models"
)

const QuestionsPerPage = 50

const (
	StatusUnanswered = "unanswered"
	StatusReview     = "review"
	StatusMastered   = "mastered"
)

const excerptLength = 80

// StatusOf は問題の習熟度の状態。習熟度の内訳と同じ判定を使う。Attempts を古い順に読み込んでおくこと。
func StatusOf(q models.Question) string {
	switch {
	case len(q.Attempts) == 0:
		return StatusUnanswered
	case models.NeedsReview(q.Attempts):
		return StatusReview
	default:
		return StatusMastered
	}
}

type QuestionFilter struct {
	CategoryID int64  `json:"category"`
	Status     string `json:"status"`
	Retired    bool   `json:"retired"`
	Bookmarked bool   `json:"bookmarked"`
	Search     string `json:"q"`
}

type QuestionRow struct {
	ID             int64    `json:"id"`
	ExternalID     string   `json:"external_id"`
	Category       string   `json:"category"`
	Excerpt        string   `json:"excerpt"`
	Status         string   `json:"status"`
	Accuracy       *float64 `json:"accuracy"`
	LastAnsweredOn *string  `json:"last_answered_on"` // 日本時間の日付
	Retired        bool     `json:"retired"`
	Bookmarked     bool     `json:"bookmarked"`
	Tally
}

// ListQuestions は試験の問題を、分野名・問題 ID の順に絞り込んで返す。
// 状態は解答履歴から決まるので、試験の問題をまとめて読み込んでから絞り込む。
func ListQuestions(ctx context.Context, examID int64, filter QuestionFilter) ([]QuestionRow, error) {
	query := model.Query[models.Question]().WhereEq("exam_id", examID).With("category").With("choices")
	if !filter.Retired {
		query = models.Question{}.Active(query)
	}
	if filter.Bookmarked {
		query = query.WhereNotNull("bookmarked_at")
	}
	if filter.CategoryID != 0 {
		query = query.WhereEq("category_id", filter.CategoryID)
	}
	questions, err := withHistory(query).Get(ctx)
	if err != nil {
		return nil, err
	}

	rows := make([]QuestionRow, 0, len(questions))
	for _, q := range questions {
		status := StatusOf(q)
		if filter.Status != "" && status != filter.Status || !matches(q, filter.Search) {
			continue
		}
		rows = append(rows, rowOf(q, status))
	}
	slices.SortFunc(rows, func(a, b QuestionRow) int {
		return cmp.Or(cmp.Compare(a.Category, b.Category), cmp.Compare(a.ExternalID, b.ExternalID))
	})

	return rows, nil
}

func rowOf(q models.Question, status string) QuestionRow {
	tally := tallyOf(q)
	row := QuestionRow{
		ID:         q.ID,
		ExternalID: q.ExternalID,
		Category:   q.Category.Name,
		Excerpt:    excerpt(q.Body),
		Status:     status,
		Accuracy:   tally.Accuracy(),
		Retired:    q.RetiredAt != nil,
		Bookmarked: q.BookmarkedAt != nil,
		Tally:      tally,
	}
	if n := len(q.Attempts); n > 0 {
		row.LastAnsweredOn = new(startOfDay(q.Attempts[n-1].AnsweredAt).Format(time.DateOnly))
	}

	return row
}

// matches は、問題文・選択肢・解説・問題 ID のどれかに検索語が含まれるかを、大文字と小文字を区別せずに調べる。
func matches(q models.Question, search string) bool {
	search = strings.ToLower(strings.TrimSpace(search))
	if search == "" {
		return true
	}
	texts := []string{q.ExternalID, q.Body, deref(q.Explanation)}
	for _, c := range q.Choices {
		texts = append(texts, c.Body, deref(c.Explanation))
	}

	return slices.ContainsFunc(texts, func(t string) bool { return strings.Contains(strings.ToLower(t), search) })
}

// excerpt は Markdown の太字とコードの記号を外し、改行を空白にまとめた問題文の冒頭。
func excerpt(body string) string {
	plain := strings.NewReplacer("**", "", "`", "").Replace(body)
	plain = strings.Join(strings.Fields(plain), " ")
	if utf8.RuneCountInString(plain) <= excerptLength {
		return plain
	}

	return string([]rune(plain)[:excerptLength]) + "…"
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
