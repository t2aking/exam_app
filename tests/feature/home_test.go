package feature_test

import (
	"testing"

	"go.laravel.com/webtest"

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
