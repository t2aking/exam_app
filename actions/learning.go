package actions

import (
	"context"
	"time"
	_ "time/tzdata" // コンテナにタイムゾーンの情報がなくても Asia/Tokyo を読めるようにする

	"go.laravel.com/model"

	"app/models"
)

const (
	StatsDays  = 365 // 日ごとの集計の日数（今日を含む）
	StatsWeeks = 12  // 週ごとの集計の週数（今週を含む）
	RecentDays = 30  // ホームに出す直近の日数（今日を含む）
)

// 日付は日本時間の 0 時で区切り、週は月曜から始める。
var japan = mustLoadLocation("Asia/Tokyo")

type LearningStats struct {
	Days       []DayStat         `json:"days"`
	Weeks      []WeekStat        `json:"weeks"`
	Categories []CategoryMastery `json:"categories"`
}

type DayStat struct {
	Date string `json:"date"` // 例: 2026-12-18
	Tally
}

type WeekStat struct {
	Start    string   `json:"start"` // その週の月曜日
	Accuracy *float64 `json:"accuracy"`
	Tally
}

// Mastery は習熟度の内訳。出題対象の問題を、未解答・復習待ち・正解済みのどれか 1 つに分けた数。
type Mastery struct {
	Unanswered int `json:"unanswered"`
	Review     int `json:"review"`
	Mastered   int `json:"mastered"`
}

func (m *Mastery) count(q models.Question) {
	switch StatusOf(q) {
	case StatusUnanswered:
		m.Unanswered++
	case StatusReview:
		m.Review++
	default:
		m.Mastered++
	}
}

// CategoryMastery は分野ごとの習熟度と、すべての解答からの正答率。
type CategoryMastery struct {
	ID       int64    `json:"id"`
	Name     string   `json:"name"`
	Accuracy *float64 `json:"accuracy"`
	Mastery
	Tally
}

// LearningStatsFor は試験の学習記録を集計する。廃止した問題とその解答は数えない。
// 日ごと・週ごとは now を含む直近の期間、分野ごとの習熟度と正答率はすべての解答から求める。
func LearningStatsFor(ctx context.Context, examID int64, now time.Time) (LearningStats, error) {
	categories, err := model.Query[models.Category]().WhereEq("exam_id", examID).OrderBy("name").Get(ctx)
	if err != nil {
		return LearningStats{}, err
	}
	questions, err := withHistory(activeQuestions(examID, nil)).Get(ctx)
	if err != nil {
		return LearningStats{}, err
	}

	days, weeks := timeline(questions, now)

	mastery := map[int64]*CategoryMastery{}
	for _, c := range categories {
		mastery[c.ID] = &CategoryMastery{ID: c.ID, Name: c.Name}
	}

	for _, q := range questions {
		m := mastery[q.CategoryID]
		m.count(q)
		m.add(tallyOf(q))
	}

	stats := LearningStats{Days: days, Weeks: weeks, Categories: make([]CategoryMastery, 0, len(categories))}
	for _, c := range categories {
		m := mastery[c.ID]
		m.Accuracy = m.Tally.Accuracy()
		stats.Categories = append(stats.Categories, *m)
	}

	return stats, nil
}

// timeline は、now を含む直近 StatsDays 日の日ごとの解答数と、直近 StatsWeeks 週の週ごとの正答率を返す（どちらも古い順）。
func timeline(questions []models.Question, now time.Time) ([]DayStat, []WeekStat) {
	today := startOfDay(now)
	thisWeek := today.AddDate(0, 0, -daysSinceMonday(today))
	weeks := make([]WeekStat, StatsWeeks)
	for i := range weeks {
		weeks[i].Start = thisWeek.AddDate(0, 0, 7*(i-StatsWeeks+1)).Format(time.DateOnly)
	}
	for _, q := range questions {
		for _, a := range q.Attempts {
			day := startOfDay(a.AnsweredAt)
			week := day.AddDate(0, 0, -daysSinceMonday(day))
			if i := StatsWeeks - 1 - daysBetween(week, thisWeek)/7; i >= 0 && i < StatsWeeks {
				weeks[i].add(tallyOfAttempt(a))
			}
		}
	}
	for i := range weeks {
		weeks[i].Accuracy = weeks[i].Tally.Accuracy()
	}

	return dailyTallies(questions, today, StatsDays), weeks
}

// dailyTallies は today までの n 日分（古い順）の日ごとの解答数と正解数を返す。解答のない日も含める。
func dailyTallies(questions []models.Question, today time.Time, n int) []DayStat {
	days := make([]DayStat, n)
	for i := range days {
		days[i].Date = today.AddDate(0, 0, i-n+1).Format(time.DateOnly)
	}
	for _, q := range questions {
		for _, a := range q.Attempts {
			if i := n - 1 - daysBetween(startOfDay(a.AnsweredAt), today); i >= 0 && i < n {
				days[i].add(tallyOfAttempt(a))
			}
		}
	}

	return days
}

func tallyOfAttempt(a models.Attempt) Tally {
	if a.Correct {
		return Tally{Answered: 1, Correct: 1}
	}

	return Tally{Answered: 1}
}

func startOfDay(t time.Time) time.Time {
	t = t.In(japan)

	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, japan)
}

func daysSinceMonday(day time.Time) int {
	return (int(day.Weekday()) + 6) % 7
}

// daysBetween は日本時間の 0 時ちょうどの 2 つの日付の日数の差（to - from）。夏時間のない地域なので 24 時間で割れる。
func daysBetween(from, to time.Time) int {
	return int(to.Sub(from).Hours() / 24)
}

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}

	return loc
}
