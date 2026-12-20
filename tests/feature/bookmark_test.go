package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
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

func TestAQuestionCanBeBookmarkedAndUnbookmarked(t *testing.T) {
	client := tests.LoggedIn(t)
	_, category := examWithCategory(client)
	question := client.Create(factories.Question.For("category", category))

	client.From(questionURL(question)).Post(bookmarkURL(question), nil).AssertRedirectBack()
	client.Get(questionURL(question)).AssertProp("question.bookmarked", true)

	client.From(questionURL(question)).Delete(bookmarkURL(question)).AssertRedirectBack()
	client.Get(questionURL(question)).AssertProp("question.bookmarked", false)
	client.AssertDatabaseHas("questions", db.Values{"id": question.ID, "bookmarked_at": nil})
}

func TestBookmarkingFromThePracticeAnswersWithJSON(t *testing.T) {
	client := tests.LoggedIn(t)
	_, category := examWithCategory(client)
	question := client.Create(factories.Question.For("category", category))

	client.PostJSON(bookmarkURL(question), nil).AssertOK().AssertJSONPath("bookmarked", true)
	client.DeleteJSON(bookmarkURL(question), nil).AssertOK().AssertJSONPath("bookmarked", false)
}

func TestBookmarkingAMissingQuestionIsNotFound(t *testing.T) {
	client := tests.LoggedIn(t)

	client.Post("/questions/999/bookmark", nil).AssertNotFound()
}

func TestANoteCanBeSavedAndCleared(t *testing.T) {
	client := tests.LoggedIn(t)
	_, category := examWithCategory(client)
	question := client.Create(factories.Question.For("category", category))

	client.From(questionURL(question)).
		Put(noteURL(question), url.Values{"note": {"  **ゲートウェイ型**は無料  "}}).
		AssertRedirectBack()
	client.Get(questionURL(question)).AssertProp("question.note", "**ゲートウェイ型**は無料")

	client.From(questionURL(question)).Put(noteURL(question), url.Values{"note": {""}}).AssertRedirectBack()
	client.Get(questionURL(question)).AssertProp("question.note", nil)
}

func TestANoteHasAMaximumLength(t *testing.T) {
	client := tests.LoggedIn(t)
	_, category := examWithCategory(client)
	question := client.Create(factories.Question.For("category", category))

	client.From(questionURL(question)).
		Put(noteURL(question), url.Values{"note": {strings.Repeat("あ", 10001)}}).
		AssertRedirectBackWithErrors("note")
}

func TestReimportingKeepsBookmarksAndNotes(t *testing.T) {
	client := tests.LoggedIn(t)
	file := sampleFile(t)
	upload(t, client, file)
	question := findQuestion(t, client, "net-001")
	client.Post(bookmarkURL(question), nil)
	client.Put(noteURL(question), url.Values{"note": {"覚えておく"}})

	questionAt(file, 0)["body"] = "書き直した問題文"
	upload(t, client, file)

	client.Get(questionURL(question)).
		AssertProp("question.body", "書き直した問題文").
		AssertProp("question.bookmarked", true).
		AssertProp("question.note", "覚えておく")
}

func TestBookmarkModePicksOnlyBookmarkedActiveQuestions(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	other := client.Create(factories.Category.For("exam", exam))
	marked := client.Create(factories.Question.For("category", category), bookmarked)
	client.Create(factories.Question.For("category", category))
	client.Create(factories.Question.For("category", category), bookmarked, retired)
	client.Create(factories.Question.For("category", other), bookmarked)

	page := startMode(client, exam, actions.ModeBookmarked, category).
		AssertRedirect("/practice").
		AssertProp("mode", actions.ModeBookmarked).
		AssertProp("questions.0.bookmarked", true)

	if got := ids(page.Prop[[]practiceQuestion]("questions")); !slices.Equal(got, []int64{marked.ID}) {
		t.Errorf("questions = %v, want only %d", got, marked.ID)
	}
}

func TestBookmarkModeNeedsBookmarkedQuestions(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	client.Create(factories.Question.For("category", category))

	startMode(client, exam, actions.ModeBookmarked, category).AssertRedirectBackWithErrors("mode")
}

func TestTheSetupShowsHowManyQuestionsAreBookmarked(t *testing.T) {
	client := tests.LoggedIn(t)
	_, category := examWithCategory(client)
	client.Create(factories.Question.For("category", category), bookmarked)
	client.Create(factories.Question.For("category", category), bookmarked, retired)
	client.Create(factories.Question.For("category", category))

	client.Get("/practice/create").AssertOK().AssertProp("exams.0.categories.0.bookmark_count", 1)
}

func TestThePracticeShowsWhetherEachQuestionIsBookmarked(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	client.Create(factories.Question.For("category", category))

	start(client, exam, 0, category).AssertProp("questions.0.bookmarked", false)
}

func TestTheQuestionListFiltersBookmarkedQuestions(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	client.Create(factories.Question.For("category", category), externalID("q-001"))
	client.Create(factories.Question.For("category", category), externalID("q-002"), bookmarked)

	if got := listedIDs(client, questionsURL(exam, "bookmarked=1")); fmt.Sprint(got) != "[q-002]" {
		t.Errorf("questions = %v, want only the bookmarked one", got)
	}
	client.Get(questionsURL(exam, "")).
		AssertProp("questions.data.0.bookmarked", false).
		AssertProp("questions.data.1.bookmarked", true).
		AssertProp("filters.bookmarked", false)
}

func bookmarked(q *models.Question) {
	q.BookmarkedAt = new(time.Now())
}

func bookmarkURL(q models.Question) string { return questionURL(q) + "/bookmark" }

func noteURL(q models.Question) string { return questionURL(q) + "/note" }

func startMode(client *laraveltest.Client, exam models.Exam, mode string, categories ...models.Category) *webtest.Response {
	form := url.Values{"exam_id": {id(exam.ID)}, "count": {"0"}, "mode": {mode}}
	for _, c := range categories {
		form.Add("category_ids[]", id(c.ID))
	}

	return client.From("/practice/create").Post("/practice", form)
}
