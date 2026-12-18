package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheStatsPageShowsTheExamsLearningRecord(t *testing.T) {
	client := tests.LoggedIn(t)
	client.TravelTo(statsNow)
	exam, category := examWithCategory(client, "ネットワーク")
	question := client.Create(factories.Question.For("category", category))
	answerAt(client, question, time.Date(2026, 12, 17, 15, 30, 0, 0, time.UTC), true) // 日本時間 12/18（今日）
	client.Create(factories.Question.For("category", category))

	client.Get(fmt.Sprintf("/exams/%d/stats", exam.ID)).
		AssertOK().
		AssertInertia("Exams/Stats").
		AssertProp("exam.id", exam.ID).
		AssertProp("exam.name", exam.Name).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Scope("stats", func(stats *webtest.JSON) {
				stats.Count("days", actions.StatsDays).
					Count("weeks", actions.StatsWeeks).
					Count("categories", 1).
					Etc()
			}).Etc()
		}).
		AssertProp("stats.days.364", map[string]any{"date": "2026-12-18", "answered": 1, "correct": 1}).
		AssertProp("stats.weeks.11.start", "2026-12-14").
		AssertProp("stats.categories.0.name", "ネットワーク").
		AssertProp("stats.categories.0.mastered", 1).
		AssertProp("stats.categories.0.unanswered", 1)
}

func TestTheStatsPageOfAMissingExamIsNotFound(t *testing.T) {
	client := tests.LoggedIn(t)

	client.Get("/exams/999/stats").AssertNotFound()
}

func TestTheHomePageLinksToEachExamsStats(t *testing.T) {
	client := tests.LoggedIn(t)
	exam := client.Create(factories.Exam, func(e *models.Exam) { e.Name = "AWS SAA" })

	client.Get("/").AssertOK().AssertProp("exams.0.id", exam.ID)
	client.Get(fmt.Sprintf("/exams/%d/stats", exam.ID)).AssertOK().AssertInertia("Exams/Stats")
}
