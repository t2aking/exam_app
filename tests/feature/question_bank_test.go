package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAQuestionTakesItsExamFromItsCategory(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.Category)

	question := client.Create(factories.Question.For("category", category))

	if question.ExamID != category.ExamID {
		t.Errorf("question.ExamID = %d, want the category's exam %d", question.ExamID, category.ExamID)
	}
}

func TestAQuestionIDIsUniqueWithinAnExam(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.Category)
	sameExam := client.Create(factories.Category, func(c *models.Category) { c.ExamID = category.ExamID })
	otherExam := client.Create(factories.Category)
	client.Create(factories.Question.For("category", category), func(q *models.Question) { q.ExternalID = "net-001" })

	duplicate := models.Question{CategoryID: sameExam.ID, ExternalID: "net-001", Format: models.SingleChoice, Body: "?"}
	if err := model.Create(client.Context(), &duplicate); !db.IsUniqueViolation(err) {
		t.Errorf("creating the same question ID in the same exam: err = %v, want a unique violation", err)
	}

	client.Create(factories.Question.For("category", otherExam), func(q *models.Question) { q.ExternalID = "net-001" })
}

func TestACategoryNameIsUniqueWithinAnExam(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.Category, func(c *models.Category) { c.Name = "ネットワーク" })

	duplicate := models.Category{ExamID: category.ExamID, Name: "ネットワーク"}
	if err := model.Create(client.Context(), &duplicate); !db.IsUniqueViolation(err) {
		t.Errorf("creating the same category name in the same exam: err = %v, want a unique violation", err)
	}

	client.Create(factories.Category, func(c *models.Category) { c.Name = "ネットワーク" })
}

func TestAnExamCodeIsUnique(t *testing.T) {
	client := tests.New(t)
	exam := client.Create(factories.Exam)

	duplicate := models.Exam{Code: exam.Code, Name: "別名"}
	if err := model.Create(client.Context(), &duplicate); !db.IsUniqueViolation(err) {
		t.Errorf("creating the same exam code: err = %v, want a unique violation", err)
	}
}

func TestAttemptsSurviveRewritingAQuestionAndItsChoices(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	question := client.Create(factories.Question.Has("choices", 4, factories.Choice))
	attempt := client.Create(factories.Attempt.For("question", question), func(a *models.Attempt) {
		a.Correct = false
		a.SelectedChoiceKeys = db.JSON[[]string]{V: []string{"b"}}
	})

	if err := model.Update(ctx, &question, db.Values{"body": "書き直した問題文"}); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[models.Choice]().WhereEq("question_id", question.ID).Delete(ctx); err != nil {
		t.Fatal(err)
	}
	client.CreateMany(3, factories.Choice.For("question", question))

	reloaded, err := model.Find[models.Attempt](ctx, attempt.ID)
	if err != nil {
		t.Fatalf("the attempt is gone after rewriting its question: %v", err)
	}
	if reloaded.Correct || len(reloaded.SelectedChoiceKeys.V) != 1 || reloaded.SelectedChoiceKeys.V[0] != "b" {
		t.Errorf("attempt = %+v, want an incorrect answer that selected [b]", reloaded)
	}
}

func TestRetiringAQuestionKeepsItsAttempts(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	question := client.Create(factories.Question)
	client.CreateMany(2, factories.Attempt.For("question", question))

	if err := model.Update(ctx, &question, db.Values{"retired_at": time.Now()}); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("attempts", 2)
}

func TestAnExamLoadsItsCategoriesQuestionsAndChoices(t *testing.T) {
	client := tests.New(t)
	exam := client.Create(factories.Exam.Has("categories", 2,
		factories.Category.Has("questions", 3, factories.Question.Has("choices", 4, factories.Choice)),
	))

	loaded, err := model.Query[models.Exam]().With("categories.questions.choices").Find(client.Context(), exam.ID)
	if err != nil {
		t.Fatal(err)
	}

	if len(loaded.Categories) != 2 {
		t.Fatalf("got %d categories, want 2", len(loaded.Categories))
	}
	for _, category := range loaded.Categories {
		if len(category.Questions) != 3 {
			t.Fatalf("got %d questions in %q, want 3", len(category.Questions), category.Name)
		}
		for _, question := range category.Questions {
			if question.ExamID != exam.ID {
				t.Errorf("question %q has exam %d, want %d", question.ExternalID, question.ExamID, exam.ID)
			}
			if len(question.Choices) != 4 {
				t.Errorf("got %d choices on %q, want 4", len(question.Choices), question.ExternalID)
			}
		}
	}
}
