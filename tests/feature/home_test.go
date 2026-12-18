package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheHomePageSummarizesEachExam(t *testing.T) {
	client := tests.LoggedIn(t)
	exam := client.Create(factories.Exam, func(e *models.Exam) { e.Name = "AWS SAA" })
	network := client.Create(factories.Category.For("exam", exam), func(c *models.Category) { c.Name = "ネットワーク" })
	security := client.Create(factories.Category.For("exam", exam), func(c *models.Category) { c.Name = "セキュリティ" })
	withHistory(client, network, "xo")  // 復習待ち
	withHistory(client, network, "xoo") // 復習から外れた
	withHistory(client, network, "")
	withHistory(client, network, "x", retired) // 廃止は数えない
	withHistory(client, security, "")

	client.Get("/").
		AssertOK().
		AssertInertia("Home").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.First("exams", func(e *webtest.JSON) {
				e.Equals("name", "AWS SAA").
					Equals("questions_count", 4).
					Equals("review_count", 1).
					Equals("answered", 5).
					Equals("correct", 3).
					Count("categories", 2).
					Etc()
			}).Etc()
		}).
		AssertProp("exams.0.categories.0.name", "セキュリティ").
		AssertProp("exams.0.categories.0.questions_count", 1).
		AssertProp("exams.0.categories.0.answered", 0).
		AssertProp("exams.0.categories.0.accuracy", nil).
		AssertProp("exams.0.categories.0.review_count", 0).
		AssertProp("exams.0.categories.1.name", "ネットワーク").
		AssertProp("exams.0.categories.1.questions_count", 3).
		AssertProp("exams.0.categories.1.answered", 5).
		AssertProp("exams.0.categories.1.correct", 3).
		AssertProp("exams.0.categories.1.accuracy", 0.6).
		AssertProp("exams.0.categories.1.review_count", 1)
}

func TestTheHomePageWithoutExams(t *testing.T) {
	tests.LoggedIn(t).Get("/").AssertOK().AssertInertia("Home").AssertProp("exams", []any{})
}

func TestThePracticeSetupCanPreselectAnExamAndMode(t *testing.T) {
	client := tests.LoggedIn(t)
	exam := client.Create(factories.Exam)

	client.Get("/practice/create?exam_id="+id(exam.ID)+"&mode=weak").
		AssertOK().
		AssertProp("selected.exam_id", exam.ID).
		AssertProp("selected.mode", "weak")
}

func TestTheHomePageShowsRecentActivityAndMastery(t *testing.T) {
	client := tests.LoggedIn(t)
	client.TravelTo(statsNow)
	_, category := examWithCategory(client)
	answered := client.Create(factories.Question.For("category", category))
	answerAt(client, answered, time.Date(2026, 12, 17, 15, 30, 0, 0, time.UTC), true) // 日本時間 12/18（今日）
	answerAt(client, answered, time.Date(2026, 11, 19, 3, 0, 0, 0, time.UTC), false)  // 日本時間 11/19（30 日前、範囲内）
	answerAt(client, answered, time.Date(2026, 11, 18, 3, 0, 0, 0, time.UTC), false)  // 日本時間 11/18（範囲外）
	wrongLongAgo := client.Create(factories.Question.For("category", category))
	answerAt(client, wrongLongAgo, time.Date(2026, 10, 1, 3, 0, 0, 0, time.UTC), false) // 範囲外だが復習待ちには数える
	client.Create(factories.Question.For("category", category))                         // 未解答

	client.Get("/").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.First("exams", func(e *webtest.JSON) {
				e.Count("recent_days", actions.RecentDays).
					Equals("mastery", map[string]any{"unanswered": 1, "review": 2, "mastered": 0}).
					Etc()
			}).Etc()
		}).
		AssertProp("exams.0.recent_days.29", map[string]any{"date": "2026-12-18", "answered": 1, "correct": 1}).
		AssertProp("exams.0.recent_days.0", map[string]any{"date": "2026-11-19", "answered": 1, "correct": 0})
}
