package feature_test

import (
	"slices"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestRetryingStartsAPracticeWithOnlyTheWrongAnswers(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	wrong := withHistory(client, category, "")
	right := withHistory(client, category, "")
	alsoWrong := withHistory(client, category, "")
	start(client, exam, 0, category).AssertInertia("Practice/Show")

	answer(client, wrong, "a")
	answer(client, right, "b")
	answer(client, alsoWrong, "a")

	first := client.Get("/practice").Prop[string]("id")
	page := client.Post("/practice/retries", nil).
		AssertRedirect("/practice").
		AssertInertia("Practice/Show").
		AssertProp("mode", actions.ModeRetry)
	if page.Prop[string]("id") == first {
		t.Error("the retry should be a new practice with its own id")
	}

	got := ids(page.Prop[[]practiceQuestion]("questions"))
	want := []int64{wrong.ID, alsoWrong.ID}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("retry questions = %v, want %v", got, want)
	}
}

func TestTheLastAnswerToAQuestionDecidesWhetherItIsRetried(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	fixed := withHistory(client, category, "")
	broken := withHistory(client, category, "")
	start(client, exam, 0, category)

	answer(client, fixed, "a")
	answer(client, fixed, "b")
	answer(client, broken, "b")
	answer(client, broken, "a")

	page := client.Post("/practice/retries", nil).AssertRedirect("/practice")

	if got := ids(page.Prop[[]practiceQuestion]("questions")); !slices.Equal(got, []int64{broken.ID}) {
		t.Errorf("retry questions = %v, want only %d", got, broken.ID)
	}
}

func TestRetryAnswersAreRecordedAndCountTowardTheReview(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	question := withHistory(client, category, "")
	start(client, exam, 0, category)
	answer(client, question, "a")
	client.Post("/practice/retries", nil).AssertRedirect("/practice")

	answer(client, question, "b").AssertJSONPath("correct", true)

	client.AssertDatabaseCount("attempts", 2)
	if !needsReview(t, client, question) {
		t.Error("one correct retry should keep the question in review")
	}

	// 解き直しの中で間違えた問題は、さらに解き直せる
	answer(client, question, "a")
	client.Post("/practice/retries", nil).AssertRedirect("/practice").AssertProp("questions.0.id", question.ID)
}

func TestRetryingWithoutWrongAnswersGoesBackToTheSetup(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	question := withHistory(client, category, "")
	start(client, exam, 0, category)
	answer(client, question, "b")

	client.WithoutRedirects().Post("/practice/retries", nil).AssertRedirect("/practice/create")
}

func TestRetryingWithoutAPracticeGoesBackToTheSetup(t *testing.T) {
	client := tests.LoggedIn(t)

	client.WithoutRedirects().Post("/practice/retries", nil).AssertRedirect("/practice/create")
}

func answer(client *laraveltest.Client, q models.Question, key string) *webtest.Response {
	return client.PostJSON("/practice/answers", map[string]any{"question_id": q.ID, "choice_keys": []string{key}}).AssertOK()
}

func needsReview(t *testing.T, client *laraveltest.Client, q models.Question) bool {
	t.Helper()
	attempts, err := model.Query[models.Attempt]().WhereEq("question_id", q.ID).OrderBy("answered_at").OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return models.NeedsReview(attempts)
}
