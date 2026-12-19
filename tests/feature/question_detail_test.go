package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheQuestionPageShowsTheQuestionWithItsAnswer(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client, "ネットワーク")
	question := client.Create(factories.Question.For("category", category), externalID("net-001"), func(q *models.Question) {
		q.Body = "第 3 層はどれか。"
		q.Explanation = new("ルーティングを行う層。")
	})
	client.Create(factories.Choice.For("question", question).State(factories.Correct), positionedChoice("b", 1), func(c *models.Choice) {
		c.Body = "ネットワーク層"
		c.Explanation = new("IP が動く層。")
	})
	client.Create(factories.Choice.For("question", question), positionedChoice("a", 0), func(c *models.Choice) {
		c.Body = "物理層"
		c.Explanation = nil
	})

	client.Get(questionURL(question)).
		AssertOK().
		AssertInertia("Questions/Show").
		AssertProp("question.external_id", "net-001").
		AssertProp("question.exam", map[string]any{"id": exam.ID, "name": exam.Name}).
		AssertProp("question.category", "ネットワーク").
		AssertProp("question.body", "第 3 層はどれか。").
		AssertProp("question.explanation", "ルーティングを行う層。").
		AssertProp("question.retired", false).
		AssertProp("question.choices", []any{
			map[string]any{"key": "a", "body": "物理層", "correct": false, "explanation": nil},
			map[string]any{"key": "b", "body": "ネットワーク層", "correct": true, "explanation": "IP が動く層。"},
		}).
		AssertProp("question.status", actions.StatusUnanswered).
		AssertProp("question.review_remaining", 0).
		AssertProp("attempts", []any{})
}

func TestTheQuestionPageListsTheAnswersNewestFirst(t *testing.T) {
	client := tests.LoggedIn(t)
	_, category := examWithCategory(client)
	question := client.Create(factories.Question.For("category", category))
	client.Create(factories.Choice.For("question", question), positionedChoice("a", 0), func(c *models.Choice) { c.Body = "選択肢 A" })
	client.Create(factories.Choice.For("question", question).State(factories.Correct), positionedChoice("b", 1), func(c *models.Choice) { c.Body = "選択肢 B" })
	answerWith(client, question, time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC), false, "a")
	answerWith(client, question, time.Date(2026, 12, 17, 15, 30, 0, 0, time.UTC), true, "b")           // 日本時間 12/18 0:30
	answerWith(client, question, time.Date(2026, 12, 10, 1, 5, 0, 0, time.UTC), false, "removed", "a") // 取り込み直しで消えた選択肢

	client.Get(questionURL(question)).
		AssertOK().
		AssertProp("question.status", actions.StatusReview).
		AssertProp("question.review_remaining", 1).
		AssertProp("question.answered", 3).
		AssertProp("question.correct", 1).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("attempts", 3).Etc()
		}).
		AssertProp("attempts.0.answered_at", "2026-12-18 00:30").
		AssertProp("attempts.0.correct", true).
		AssertProp("attempts.0.selected", []any{map[string]any{"key": "b", "body": "選択肢 B"}}).
		AssertProp("attempts.1.answered_at", "2026-12-10 10:05").
		AssertProp("attempts.1.selected", []any{
			map[string]any{"key": "removed", "body": nil},
			map[string]any{"key": "a", "body": "選択肢 A"},
		}).
		AssertProp("attempts.2.answered_at", "2026-12-01 12:00").
		AssertProp("attempts.2.correct", false)
}

func TestARetiredQuestionCanStillBeViewed(t *testing.T) {
	client := tests.LoggedIn(t)
	_, category := examWithCategory(client)
	question := client.Create(factories.Question.For("category", category), retired)

	client.Get(questionURL(question)).AssertOK().AssertProp("question.retired", true)
}

func TestAMissingQuestionIsNotFound(t *testing.T) {
	client := tests.LoggedIn(t)

	client.Get("/questions/999").AssertNotFound()
}

func questionURL(q models.Question) string {
	return fmt.Sprintf("/questions/%d", q.ID)
}

func answerWith(client *laraveltest.Client, question models.Question, at time.Time, correct bool, keys ...string) {
	client.Create(factories.Attempt.For("question", question), func(a *models.Attempt) {
		a.Correct = correct
		a.SelectedChoiceKeys = db.JSON[[]string]{V: keys}
		a.AnsweredAt = at
	})
}
