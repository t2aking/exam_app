package feature_test

import (
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheSetupShowsHowManyQuestionsAwaitReview(t *testing.T) {
	client := tests.LoggedIn(t)
	exam := client.Create(factories.Exam)
	category := client.Create(factories.Category.For("exam", exam))
	withHistory(client, category, "x")
	withHistory(client, category, "xoo")
	withHistory(client, category, "x", retired)

	client.Get("/practice/create").
		AssertOK().
		AssertProp("exams.0.categories.0.questions_count", 2).
		AssertProp("exams.0.categories.0.review_count", 1)
}

func TestReviewModePicksOnlyQuestionsAwaitingReview(t *testing.T) {
	client := tests.LoggedIn(t)
	exam := client.Create(factories.Exam)
	category := client.Create(factories.Category.For("exam", exam))
	wrong := withHistory(client, category, "x")
	once := withHistory(client, category, "xo")
	withHistory(client, category, "xoo")
	withHistory(client, category, "o")
	withHistory(client, category, "")
	withHistory(client, category, "x", retired)

	page := review(client, exam, category).AssertRedirect("/practice").AssertProp("mode", "review")

	got := ids(page.Prop[[]practiceQuestion]("questions"))
	want := []int64{wrong.ID, once.ID}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("review questions = %v, want %v", got, want)
	}
}

func TestTwoCorrectAnswersInARowLeaveTheReview(t *testing.T) {
	client := tests.LoggedIn(t)
	exam := client.Create(factories.Exam)
	category := client.Create(factories.Category.For("exam", exam))
	question := withHistory(client, category, "x")
	correct := question.CorrectKeys()

	for range models.ReviewStreak {
		review(client, exam, category).AssertProp("questions.0.id", question.ID)
		client.PostJSON("/practice/answers", map[string]any{"question_id": question.ID, "choice_keys": correct}).
			AssertJSONPath("correct", true)
	}

	review(client, exam, category).AssertRedirectBackWithErrors("mode")
}

func TestReviewNeedsSomethingToReview(t *testing.T) {
	client := tests.LoggedIn(t)
	exam := client.Create(factories.Exam)
	category := client.Create(factories.Category.For("exam", exam))
	withHistory(client, category, "o")

	client.From("/practice/create").
		Post("/practice", url.Values{"exam_id": {id(exam.ID)}, "category_ids[]": {id(category.ID)}, "count": {"10"}, "mode": {"review"}}).
		AssertRedirectBackWithErrors("mode")
}

func review(client *laraveltest.Client, exam models.Exam, categories ...models.Category) *webtest.Response {
	form := url.Values{"exam_id": {id(exam.ID)}, "count": {"0"}, "mode": {"review"}}
	for _, c := range categories {
		form.Add("category_ids[]", id(c.ID))
	}

	return client.From("/practice/create").Post("/practice", form)
}

// withHistory は、正解の選択肢 "b" を持つ問題を作り、"xo" のような履歴（x: 不正解、o: 正解。古い順）の解答を付ける。
func withHistory(client *laraveltest.Client, category models.Category, history string, overrides ...func(*models.Question)) models.Question {
	question := client.Create(factories.Question.For("category", category), overrides...)
	a := client.Create(factories.Choice.For("question", question), positionedChoice("a", 0))
	b := client.Create(factories.Choice.For("question", question), positionedChoice("b", 1), func(c *models.Choice) { c.Correct = true })
	question.Choices = []models.Choice{a, b}

	start := time.Now().Add(-time.Hour)
	for i, r := range history {
		client.Create(factories.Attempt.For("question", question), func(at *models.Attempt) {
			at.Correct = r == 'o'
			at.SelectedChoiceKeys = db.JSON[[]string]{V: []string{map[bool]string{true: "b", false: "a"}[r == 'o']}}
			at.AnsweredAt = start.Add(time.Duration(i) * time.Minute)
		})
	}

	return question
}

func ids(questions []practiceQuestion) []int64 {
	out := make([]int64, len(questions))
	for i, q := range questions {
		out[i] = q.ID
	}

	return out
}
