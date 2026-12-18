package feature_test

import (
	"net/url"
	"slices"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestThePracticeSetupCountsActiveQuestionsPerCategory(t *testing.T) {
	client := tests.LoggedIn(t)
	exam := client.Create(factories.Exam, func(e *models.Exam) { e.Name = "AWS SAA" })
	network := client.Create(factories.Category.For("exam", exam), func(c *models.Category) { c.Name = "ネットワーク" })
	client.CreateMany(2, factories.Question.For("category", network))
	client.Create(factories.Question.For("category", network), retired)

	client.Get("/practice/create").
		AssertOK().
		AssertInertia("Practice/Create").
		AssertProp("exams.0.name", "AWS SAA").
		AssertProp("exams.0.categories.0.name", "ネットワーク").
		AssertProp("exams.0.categories.0.questions_count", 2)
}

func TestStartingPracticePicksActiveQuestionsFromTheChosenCategories(t *testing.T) {
	client := tests.LoggedIn(t)
	exam := client.Create(factories.Exam)
	chosen := client.Create(factories.Category.For("exam", exam))
	other := client.Create(factories.Category.For("exam", exam))
	active := client.CreateMany(3, factories.Question.For("category", chosen).Has("choices", 4, factories.Choice))
	client.Create(factories.Question.For("category", chosen), retired)
	client.CreateMany(2, factories.Question.For("category", other))

	page := start(client, exam, 0, chosen).AssertRedirect("/practice").AssertInertia("Practice/Show")

	questions := page.Prop[[]map[string]any]("questions")
	if len(questions) != 3 {
		t.Fatalf("got %d questions, want the 3 active ones in the chosen category", len(questions))
	}
	for _, q := range questions {
		if !slices.ContainsFunc(active, func(a models.Question) bool { return float64(a.ID) == q["id"] }) {
			t.Errorf("question %v is not an active question of the chosen category", q["id"])
		}
	}
	page.AssertPropMissing("questions.0.choices.0.correct").
		AssertPropMissing("questions.0.explanation").
		AssertPropMissing("questions.0.choices.0.explanation")
}

func TestPracticeLimitsTheNumberOfQuestions(t *testing.T) {
	client := tests.LoggedIn(t)
	exam := client.Create(factories.Exam)
	category := client.Create(factories.Category.For("exam", exam))
	client.CreateMany(15, factories.Question.For("category", category))

	start(client, exam, 10, category).AssertInertia("Practice/Show").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("questions", 10).Etc()
	})
}

func TestStartingPracticeNeedsQuestionsInTheChosenCategories(t *testing.T) {
	client := tests.LoggedIn(t)
	exam := client.Create(factories.Exam)
	empty := client.Create(factories.Category.For("exam", exam))
	otherExam := client.Create(factories.Category)
	client.Create(factories.Question.For("category", otherExam))

	client.From("/practice/create").
		Post("/practice", url.Values{"exam_id": {id(exam.ID)}, "category_ids[]": {id(empty.ID), id(otherExam.ID)}, "count": {"10"}}).
		AssertRedirectBackWithErrors("category_ids")
}

func TestChoicesKeepTheirOrderOnlyWhenFixed(t *testing.T) {
	client := tests.LoggedIn(t)
	exam := client.Create(factories.Exam)
	category := client.Create(factories.Category.For("exam", exam))
	question := client.Create(factories.Question.For("category", category), func(q *models.Question) { q.FixedChoiceOrder = true })
	shuffled := client.Create(factories.Question.For("category", category))
	keys := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	for i, key := range keys {
		client.Create(factories.Choice.For("question", question), positionedChoice(key, i))
		client.Create(factories.Choice.For("question", shuffled), positionedChoice(key, i))
	}

	everShuffled := false
	for range 5 {
		page := start(client, exam, 0, category)
		for _, q := range page.Prop[[]practiceQuestion]("questions") {
			got := q.keys()
			if q.ID == question.ID && !slices.Equal(got, keys) {
				t.Fatalf("fixed-order choices = %v, want %v", got, keys)
			}
			if q.ID == shuffled.ID && !slices.Equal(got, keys) {
				everShuffled = true
			}
		}
	}
	if !everShuffled {
		t.Error("the choices of the other question were never shuffled in 5 starts")
	}
}

func TestAnsweringRecordsTheAttemptAndRevealsTheAnswer(t *testing.T) {
	client := tests.LoggedIn(t)
	question := singleChoiceQuestion(client)
	startWith(t, client, question)

	client.PostJSON("/practice/answers", map[string]any{"question_id": question.ID, "choice_keys": []string{"b"}}).
		AssertOK().
		AssertJSON(map[string]any{
			"correct":      true,
			"correct_keys": []string{"b"},
			"explanation":  "全体の解説",
			"choices": []map[string]any{
				{"key": "a", "correct": false, "explanation": "a の解説"},
				{"key": "b", "correct": true, "explanation": nil},
			},
		})

	client.AssertDatabaseHas("attempts", db.Values{"question_id": question.ID, "correct": true})
}

func TestAWrongAnswerIsRecordedAsIncorrect(t *testing.T) {
	client := tests.LoggedIn(t)
	question := singleChoiceQuestion(client)
	startWith(t, client, question)

	client.PostJSON("/practice/answers", map[string]any{"question_id": question.ID, "choice_keys": []string{"a"}}).
		AssertOK().
		AssertJSONPath("correct", false)

	client.AssertDatabaseHas("attempts", db.Values{"question_id": question.ID, "correct": false})
}

func TestAMultipleChoiceAnswerMustMatchExactly(t *testing.T) {
	client := tests.LoggedIn(t)
	question := client.Create(factories.Question.State(factories.MultipleChoice))
	for i, key := range []string{"a", "b", "c"} {
		client.Create(factories.Choice.For("question", question), positionedChoice(key, i), func(c *models.Choice) { c.Correct = key != "b" })
	}
	startWith(t, client, question)

	answers := map[string]bool{"a": false, "a,c": true, "c,a": true, "a,b,c": false}
	for keys, want := range answers {
		client.PostJSON("/practice/answers", map[string]any{"question_id": question.ID, "choice_keys": splitKeys(keys)}).
			AssertOK().
			AssertJSONPath("correct", want)
	}
	client.AssertDatabaseCount("attempts", 4)
}

func TestOnlyQuestionsInThePracticeCanBeAnswered(t *testing.T) {
	client := tests.LoggedIn(t)
	practiced := singleChoiceQuestion(client)
	startWith(t, client, practiced)
	outside := client.Create(factories.Question.Has("choices", 2, factories.Choice))

	client.PostJSON("/practice/answers", map[string]any{"question_id": outside.ID, "choice_keys": []string{"a"}}).AssertNotFound()

	client.AssertDatabaseEmpty("attempts")
}

func TestAnAnswerNeedsAChoice(t *testing.T) {
	client := tests.LoggedIn(t)
	question := singleChoiceQuestion(client)
	startWith(t, client, question)

	client.PostJSON("/practice/answers", map[string]any{"question_id": question.ID, "choice_keys": []string{}}).AssertUnprocessable()

	client.AssertDatabaseEmpty("attempts")
}

func TestThePracticePageNeedsAStartedPractice(t *testing.T) {
	client := tests.LoggedIn(t)

	client.WithoutRedirects().Get("/practice").AssertRedirect("/practice/create")
}

type practiceQuestion struct {
	ID      int64 `json:"id"`
	Choices []struct {
		Key string `json:"key"`
	} `json:"choices"`
}

func (q practiceQuestion) keys() []string {
	keys := make([]string, len(q.Choices))
	for i, c := range q.Choices {
		keys[i] = c.Key
	}

	return keys
}

func start(client *laraveltest.Client, exam models.Exam, count int, categories ...models.Category) *webtest.Response {
	form := url.Values{"exam_id": {id(exam.ID)}, "count": {strconv.Itoa(count)}}
	for _, c := range categories {
		form.Add("category_ids[]", id(c.ID))
	}

	return client.Post("/practice", form)
}

// startWith は、question の分野だけで練習を始める。
func startWith(t *testing.T, client *laraveltest.Client, question models.Question) {
	t.Helper()
	category, err := model.Find[models.Category](client.Context(), question.CategoryID)
	if err != nil {
		t.Fatal(err)
	}
	exam, err := model.Find[models.Exam](client.Context(), question.ExamID)
	if err != nil {
		t.Fatal(err)
	}

	start(client, exam, 0, category).AssertInertia("Practice/Show")
}

// singleChoiceQuestion は、b が正解で a に解説がある単一選択の問題を作る。
func singleChoiceQuestion(client *laraveltest.Client) models.Question {
	question := client.Create(factories.Question, func(q *models.Question) { q.Explanation = new("全体の解説") })
	client.Create(factories.Choice.For("question", question), positionedChoice("a", 0), func(c *models.Choice) { c.Explanation = new("a の解説") })
	client.Create(factories.Choice.For("question", question), positionedChoice("b", 1), func(c *models.Choice) {
		c.Correct = true
		c.Explanation = nil
	})

	return question
}

func positionedChoice(key string, i int) func(*models.Choice) {
	return func(c *models.Choice) {
		c.Key = key
		c.Position = int64(i + 1)
	}
}

func retired(q *models.Question) {
	now := time.Now()
	q.RetiredAt = &now
}

func splitKeys(keys string) []string {
	var out []string
	for _, k := range []rune(keys) {
		if k != ',' {
			out = append(out, string(k))
		}
	}

	return out
}

func id(n int64) string { return strconv.FormatInt(n, 10) }
