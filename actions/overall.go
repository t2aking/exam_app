package actions

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
)

// OverallStats は、すべての試験をまとめた学習記録。集計のルールは試験ごとの LearningStats と同じ。
type OverallStats struct {
	Days  []DayStat     `json:"days"`
	Weeks []WeekStat    `json:"weeks"`
	Exams []ExamMastery `json:"exams"`
}

// ExamMastery は試験ごとの習熟度と、すべての解答からの正答率。
type ExamMastery struct {
	ID       int64    `json:"id"`
	Name     string   `json:"name"`
	Accuracy *float64 `json:"accuracy"`
	Mastery
	Tally
}

// OverallStatsFor は、すべての試験の学習記録を集計する。廃止した問題とその解答は数えない。
func OverallStatsFor(ctx context.Context, now time.Time) (OverallStats, error) {
	exams, err := model.Query[models.Exam]().OrderBy("name").Get(ctx)
	if err != nil {
		return OverallStats{}, err
	}
	questions, err := withHistory(models.Question{}.Active(model.Query[models.Question]())).Get(ctx)
	if err != nil {
		return OverallStats{}, err
	}

	byExam := map[int64]*ExamMastery{}
	for _, e := range exams {
		byExam[e.ID] = &ExamMastery{ID: e.ID, Name: e.Name}
	}
	for _, q := range questions {
		m := byExam[q.ExamID]
		m.count(q)
		m.add(tallyOf(q))
	}

	stats := OverallStats{Exams: make([]ExamMastery, 0, len(exams))}
	stats.Days, stats.Weeks = timeline(questions, now)
	for _, e := range exams {
		m := byExam[e.ID]
		m.Accuracy = m.Tally.Accuracy()
		stats.Exams = append(stats.Exams, *m)
	}

	return stats, nil
}
