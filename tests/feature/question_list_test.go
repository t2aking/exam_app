package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheQuestionListShowsTheExamsActiveQuestionsInOrder(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, network := examWithCategory(client, "ネットワーク")
	security := client.Create(factories.Category.For("exam", exam), func(c *models.Category) { c.Name = "セキュリティ" })
	client.Create(factories.Question.For("category", network), externalID("net-002"))
	client.Create(factories.Question.For("category", security), externalID("sec-001"))
	client.Create(factories.Question.For("category", network), externalID("net-001"))
	client.Create(factories.Question.For("category", network), externalID("net-003"), retired)
	_, other := examWithCategory(client)
	client.Create(factories.Question.For("category", other), externalID("other-001"))

	client.Get(questionsURL(exam, "")).
		AssertOK().
		AssertInertia("Exams/Questions").
		AssertProp("exam.name", exam.Name).
		AssertProp("categories", []any{
			map[string]any{"id": security.ID, "name": "セキュリティ"},
			map[string]any{"id": network.ID, "name": "ネットワーク"},
		}).
		AssertProp("questions.total", 3)

	if got := listedIDs(client, questionsURL(exam, "")); fmt.Sprint(got) != "[sec-001 net-001 net-002]" {
		t.Errorf("questions = %v, want セキュリティ then ネットワーク, each by ID", got)
	}
}

func TestEachRowShowsTheQuestionsRecord(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client, "ネットワーク")
	question := client.Create(factories.Question.For("category", category), externalID("net-001"), func(q *models.Question) {
		q.Body = "**OSI 参照モデル**の\n\n第 3 層は\nどれか。"
	})
	answerAt(client, question, time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC), false)
	answerAt(client, question, time.Date(2026, 12, 17, 15, 30, 0, 0, time.UTC), true) // 日本時間 12/18

	client.Get(questionsURL(exam, "")).
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.First("questions.data", func(row *webtest.JSON) {
				row.Equals("id", question.ID).
					Equals("external_id", "net-001").
					Equals("category", "ネットワーク").
					Equals("excerpt", "OSI 参照モデルの 第 3 層は どれか。").
					Equals("status", actions.StatusReview).
					Equals("answered", 2).
					Equals("correct", 1).
					Equals("accuracy", 0.5).
					Equals("last_answered_on", "2026-12-18").
					Equals("retired", false).
					Equals("bookmarked", false)
			}).Etc()
		})
}

func TestTheQuestionListFiltersByCategory(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, network := examWithCategory(client)
	security := client.Create(factories.Category.For("exam", exam))
	client.Create(factories.Question.For("category", network), externalID("net-001"))
	client.Create(factories.Question.For("category", security), externalID("sec-001"))

	got := listedIDs(client, questionsURL(exam, fmt.Sprintf("category=%d", security.ID)))

	if fmt.Sprint(got) != "[sec-001]" {
		t.Errorf("questions = %v, want only the chosen category", got)
	}
}

func TestTheQuestionListFiltersByTheSameStatusAsMastery(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	client.Create(factories.Question.For("category", category), externalID("unanswered"))
	withHistory(client, category, "o", externalID("right-once"))
	withHistory(client, category, "xo", externalID("one-right-after-wrong"))
	withHistory(client, category, "xoo", externalID("two-right-after-wrong"))

	stats := learningStats(t, client, exam)
	byStatus := map[string]string{
		actions.StatusUnanswered: "[unanswered]",
		actions.StatusReview:     "[one-right-after-wrong]",
		actions.StatusMastered:   "[right-once two-right-after-wrong]",
	}
	for status, want := range byStatus {
		if got := listedIDs(client, questionsURL(exam, "status="+status)); fmt.Sprint(got) != want {
			t.Errorf("status %s = %v, want %s", status, got, want)
		}
	}
	if m := stats.Categories[0].Mastery; m != (actions.Mastery{Unanswered: 1, Review: 1, Mastered: 2}) {
		t.Errorf("mastery = %+v, want the same split as the list", m)
	}
}

func TestTheQuestionListCanIncludeRetiredQuestions(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	client.Create(factories.Question.For("category", category), externalID("q-001"))
	client.Create(factories.Question.For("category", category), externalID("q-002"), retired)

	if got := listedIDs(client, questionsURL(exam, "retired=1")); fmt.Sprint(got) != "[q-001 q-002]" {
		t.Errorf("questions = %v, want retired ones too", got)
	}
	client.Get(questionsURL(exam, "retired=1")).AssertProp("questions.data.1.retired", true)
}

func TestTheQuestionListSearchesTextAndIDs(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	client.Create(factories.Question.For("category", category), externalID("by-body"), func(q *models.Question) {
		q.Body = "Amazon S3 のストレージクラスはどれか。"
	})
	client.Create(factories.Question.For("category", category), externalID("by-explanation"), func(q *models.Question) {
		q.Explanation = new("S3 Glacier はアーカイブ向け。")
	})
	byChoice := client.Create(factories.Question.For("category", category), externalID("by-choice"))
	client.Create(factories.Choice.For("question", byChoice), func(c *models.Choice) { c.Body = "s3 Intelligent-Tiering" })
	client.Create(factories.Question.For("category", category), externalID("s3-by-id"))
	client.Create(factories.Question.For("category", category), externalID("unrelated"), func(q *models.Question) {
		q.Body = "EC2 のインスタンスタイプ"
		q.Explanation = nil
	})

	got := listedIDs(client, questionsURL(exam, "q=S3"))

	if fmt.Sprint(got) != "[by-body by-choice by-explanation s3-by-id]" {
		t.Errorf("questions = %v, want matches in body, choices, explanation and ID, ignoring case", got)
	}
}

func TestTheQuestionListIsPaginatedAndKeepsTheFilters(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	for i := range actions.QuestionsPerPage + 1 {
		client.Create(factories.Question.For("category", category), externalID(fmt.Sprintf("q-%03d", i+1)))
	}

	client.Get(questionsURL(exam, "q=q-&page=2")).
		AssertOK().
		AssertProp("questions.total", actions.QuestionsPerPage+1).
		AssertProp("questions.current_page", 2).
		AssertProp("questions.last_page", 2).
		AssertProp("questions.data.0.external_id", fmt.Sprintf("q-%03d", actions.QuestionsPerPage+1)).
		AssertProp("filters.q", "q-")

	prev := client.Get(questionsURL(exam, "q=q-&page=2")).Prop[string]("questions.prev_page_url")
	if want := "q=q-"; !strings.Contains(prev, want) {
		t.Errorf("prev_page_url = %v, want it to keep %s", prev, want)
	}
}

func TestTheQuestionListIgnoresAnUnknownStatus(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	client.Create(factories.Question.For("category", category), externalID("q-001"))

	if got := listedIDs(client, questionsURL(exam, "status=unknown")); fmt.Sprint(got) != "[q-001]" {
		t.Errorf("questions = %v, want every question", got)
	}
	client.Get(questionsURL(exam, "status=unknown")).AssertProp("filters.status", "")
}

func TestTheQuestionListOfAMissingExamIsNotFound(t *testing.T) {
	client := tests.LoggedIn(t)

	client.Get("/exams/999/questions").AssertNotFound()
}

func questionsURL(exam models.Exam, query string) string {
	url := fmt.Sprintf("/exams/%d/questions", exam.ID)
	if query != "" {
		url += "?" + query
	}

	return url
}

func listedIDs(client *laraveltest.Client, url string) []string {
	rows := client.Get(url).AssertOK().Prop[[]struct {
		ExternalID string `json:"external_id"`
	}]("questions.data")
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.ExternalID
	}

	return ids
}

func externalID(id string) func(*models.Question) {
	return func(q *models.Question) { q.ExternalID = id }
}
