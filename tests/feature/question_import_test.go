package feature_test

import (
	"encoding/json"
	"os"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const importPage = "/question-imports/create"

func TestTheImportPageListsTheExams(t *testing.T) {
	client := tests.LoggedIn(t)
	exam := client.Create(factories.Exam, func(e *models.Exam) { e.Name = "AWS SAA" })
	category := client.Create(factories.Category.For("exam", exam))
	client.CreateMany(2, factories.Question.For("category", category))

	client.Get(importPage).
		AssertOK().
		AssertInertia("QuestionImports/Create").
		AssertProp("exams.0.name", "AWS SAA").
		AssertProp("exams.0.questions_count", 2)
}

func TestImportingTheSampleFileCreatesItsQuestions(t *testing.T) {
	client := tests.LoggedIn(t)

	upload(t, client, sampleFile(t)).
		AssertRedirect(importPage).
		AssertFlash("importSummary", map[string]any{"exam": "サンプル問題集（情報処理の基礎）", "created": 5, "updated": 0, "retired": 1})

	client.AssertDatabaseCount("exams", 1)
	client.AssertDatabaseCount("categories", 4)
	client.AssertDatabaseCount("questions", 6)
	client.AssertDatabaseCount("choices", 23)
	client.AssertDatabaseHas("questions", db.Values{"external_id": "net-002", "fixed_choice_order": true, "retired_at": nil})
	client.AssertDatabaseMissing("questions", db.Values{"external_id": "net-000", "retired_at": nil})

	question := findQuestion(t, client, "sec-001")
	if question.Format != models.MultipleChoice || question.Category.Name != "セキュリティ" || len(question.Choices) != 4 {
		t.Errorf("sec-001 = %+v, want a multiple-choice security question with 4 choices", question)
	}
	if c := question.Choices[2]; c.Key != "c" || !c.Correct || c.Position != 3 || c.Explanation == nil {
		t.Errorf("third choice of sec-001 = %+v, want key c, correct, position 3, with an explanation", c)
	}
}

func TestReimportingOverwritesQuestionsAndKeepsTheirAttempts(t *testing.T) {
	client := tests.LoggedIn(t)
	file := sampleFile(t)
	upload(t, client, file)
	attempt := client.Create(factories.Attempt.For("question", findQuestion(t, client, "net-001")))

	first := questionAt(file, 0)
	first["body"] = "書き直した問題文"
	first["choices"] = first["choices"].([]any)[:3]
	choiceAt(file, 0, 0)["correct"] = true
	choiceAt(file, 0, 1)["correct"] = false
	questionAt(file, 5)["retired"] = false

	upload(t, client, file).
		AssertRedirect(importPage).
		AssertFlash("importSummary", map[string]any{"exam": "サンプル問題集（情報処理の基礎）", "created": 0, "updated": 6, "retired": 0})

	client.AssertDatabaseCount("questions", 6)
	client.AssertModelExists(&attempt)
	rewritten := findQuestion(t, client, "net-001")
	if rewritten.Body != "書き直した問題文" || len(rewritten.Choices) != 3 || !rewritten.Choices[0].Correct || rewritten.Choices[1].Correct {
		t.Errorf("net-001 = %+v, want the rewritten body and 3 choices with a correct", rewritten)
	}
	client.AssertDatabaseHas("questions", db.Values{"external_id": "net-000", "retired_at": nil})
}

func TestReimportingKeepsQuestionsLeftOutOfTheFile(t *testing.T) {
	client := tests.LoggedIn(t)
	file := sampleFile(t)
	upload(t, client, file)

	file["questions"] = file["questions"].([]any)[:1]
	upload(t, client, file).
		AssertFlash("importSummary", map[string]any{"exam": "サンプル問題集（情報処理の基礎）", "created": 0, "updated": 1, "retired": 0})

	client.AssertDatabaseCount("questions", 6)
}

func TestAnInvalidFileImportsNothingAndNamesTheQuestion(t *testing.T) {
	client := tests.LoggedIn(t)
	file := sampleFile(t)
	questionAt(file, 2)["id"] = "net-001"
	delete(choiceAt(file, 3, 0), "body")

	upload(t, client, file).
		AssertRedirect(importPage).
		AssertFlash("importProblems", []map[string]any{
			{"question_id": "logic-001", "location": "choices[0]", "message": "必須の項目がありません: body"},
			{"question_id": "net-001", "location": "", "message": "問題 ID が重複しています（1 問目と 3 問目）"},
		})

	client.AssertDatabaseEmpty("exams")
	client.AssertDatabaseEmpty("questions")
}

func TestDuplicateQuestionIDsImportNothing(t *testing.T) {
	client := tests.LoggedIn(t)
	file := sampleFile(t)
	questionAt(file, 2)["id"] = "net-001"

	upload(t, client, file).
		AssertRedirect(importPage).
		AssertFlash("importProblems", []map[string]any{
			{"question_id": "net-001", "location": "", "message": "問題 ID が重複しています（1 問目と 3 問目）"},
		})

	client.AssertDatabaseEmpty("questions")
}

func TestAFileThatIsNotJSONImportsNothing(t *testing.T) {
	client := tests.LoggedIn(t)

	client.Upload("/question-imports", nil, webtest.File{Field: "file", Name: "questions.json", Content: []byte("not json")}).
		AssertRedirect(importPage)

	client.AssertDatabaseEmpty("questions")
}

func TestImportingNeedsAFile(t *testing.T) {
	client := tests.LoggedIn(t)

	client.From(importPage).Upload("/question-imports", nil).AssertRedirectBackWithErrors("file")
}

func upload(t *testing.T, client *laraveltest.Client, file map[string]any) *webtest.Response {
	t.Helper()
	content, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}

	return client.Upload("/question-imports", nil, webtest.File{Field: "file", Name: "questions.json", Content: content})
}

func sampleFile(t *testing.T) map[string]any {
	t.Helper()
	data, err := os.ReadFile("../../questionbank/examples/sample.json")
	if err != nil {
		t.Fatal(err)
	}
	var file map[string]any
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}

	return file
}

func questionAt(file map[string]any, i int) map[string]any {
	return file["questions"].([]any)[i].(map[string]any)
}

func choiceAt(file map[string]any, q, c int) map[string]any {
	return questionAt(file, q)["choices"].([]any)[c].(map[string]any)
}

func findQuestion(t *testing.T, client *laraveltest.Client, externalID string) models.Question {
	t.Helper()
	question, err := model.Query[models.Question]().
		With("category").
		WithQuery("choices", func(q *model.Builder[models.Choice]) *model.Builder[models.Choice] {
			return q.OrderBy("position")
		}).
		WhereEq("external_id", externalID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return question
}
