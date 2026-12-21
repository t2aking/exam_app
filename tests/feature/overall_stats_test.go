package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOverallStatsAddUpEveryExam(t *testing.T) {
	client := tests.LoggedIn(t)
	client.TravelTo(statsNow)
	aws, network := examWithCategory(client, "ネットワーク")
	security := client.Create(factories.Category.For("exam", aws), func(c *models.Category) { c.Name = "セキュリティ" })
	ipa, basics := examWithCategory(client, "基礎理論")
	setName(client, &aws, "AWS SAA")
	setName(client, &ipa, "基本情報")

	q1 := client.Create(factories.Question.For("category", network))
	answerAt(client, q1, time.Date(2026, 12, 17, 15, 30, 0, 0, time.UTC), false) // 日本時間 12/18（今日）
	answerAt(client, q1, time.Date(2026, 12, 10, 3, 0, 0, 0, time.UTC), true)
	q2 := client.Create(factories.Question.For("category", security))
	answerAt(client, q2, time.Date(2026, 12, 17, 23, 0, 0, 0, time.UTC), true)
	client.Create(factories.Question.For("category", security))
	q3 := client.Create(factories.Question.For("category", basics))
	answerAt(client, q3, time.Date(2026, 12, 18, 1, 0, 0, 0, time.UTC), true)
	answerAt(client, q3, time.Date(2026, 11, 30, 3, 0, 0, 0, time.UTC), false)

	overall := overallStats(t, client)
	perExam := []actions.LearningStats{learningStats(t, client, aws), learningStats(t, client, ipa)}

	for i, day := range overall.Days {
		var want actions.Tally
		for _, s := range perExam {
			want.Answered += s.Days[i].Answered
			want.Correct += s.Days[i].Correct
		}
		if day.Tally != want || day.Date != perExam[0].Days[i].Date {
			t.Fatalf("day %s = %+v, want %+v", day.Date, day.Tally, want)
		}
	}
	for i, week := range overall.Weeks {
		var want actions.Tally
		for _, s := range perExam {
			want.Answered += s.Weeks[i].Answered
			want.Correct += s.Weeks[i].Correct
		}
		if week.Tally != want || week.Start != perExam[0].Weeks[i].Start {
			t.Fatalf("week %s = %+v, want %+v", week.Start, week.Tally, want)
		}
	}
	if today := overall.Days[len(overall.Days)-1]; today.Answered != 3 || today.Correct != 2 {
		t.Errorf("today = %+v, want 3 answered and 2 correct", today)
	}

	if len(overall.Exams) != 2 {
		t.Fatalf("exams = %+v, want 2", overall.Exams)
	}
	for i, s := range perExam {
		row := overall.Exams[i]
		var mastery actions.Mastery
		var tally actions.Tally
		for _, c := range s.Categories {
			mastery.Unanswered += c.Unanswered
			mastery.Review += c.Review
			mastery.Mastered += c.Mastered
			tally.Answered += c.Answered
			tally.Correct += c.Correct
		}
		if row.Mastery != mastery || row.Tally != tally {
			t.Errorf("exam %s = %+v, want mastery %+v and %+v", row.Name, row, mastery, tally)
		}
	}
	if aws := overall.Exams[0]; aws.Name != "AWS SAA" || aws.Answered != 3 || *aws.Accuracy != 2.0/3 {
		t.Errorf("AWS SAA = %+v, want 3 answers at 2/3", aws)
	}
}

func TestOverallStatsLeaveOutRetiredQuestions(t *testing.T) {
	client := tests.LoggedIn(t)
	client.TravelTo(statsNow)
	_, category := examWithCategory(client)
	old := client.Create(factories.Question.For("category", category), retired)
	answerAt(client, old, time.Date(2026, 12, 17, 15, 30, 0, 0, time.UTC), true)

	overall := overallStats(t, client)

	if today := overall.Days[len(overall.Days)-1]; today.Answered != 0 {
		t.Errorf("today = %+v, want no answers", today)
	}
	if e := overall.Exams[0]; e.Answered != 0 || e.Unanswered+e.Review+e.Mastered != 0 || e.Accuracy != nil {
		t.Errorf("exam = %+v, want nothing counted", e)
	}
}

func TestTheOverallStatsPageShowsEveryExam(t *testing.T) {
	client := tests.LoggedIn(t)
	client.TravelTo(statsNow)
	exam, category := examWithCategory(client)
	question := client.Create(factories.Question.For("category", category))
	answerAt(client, question, time.Date(2026, 12, 17, 15, 30, 0, 0, time.UTC), true)

	client.Get("/stats").
		AssertOK().
		AssertInertia("Stats").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Scope("stats", func(stats *webtest.JSON) {
				stats.Count("days", actions.StatsDays).
					Count("weeks", actions.StatsWeeks).
					Count("exams", 1).
					Etc()
			}).Etc()
		}).
		AssertProp("stats.days.364", map[string]any{"date": "2026-12-18", "answered": 1, "correct": 1}).
		AssertProp("stats.exams.0.id", exam.ID).
		AssertProp("stats.exams.0.mastered", 1)
}

func TestTheOverallStatsPageWithoutExams(t *testing.T) {
	client := tests.LoggedIn(t)

	client.Get("/stats").AssertOK().AssertProp("stats.exams", []any{}).AssertProp("stats.days.0.answered", 0)
}

func overallStats(t *testing.T, client *laraveltest.Client) actions.OverallStats {
	t.Helper()
	stats, err := actions.OverallStatsFor(client.Context(), statsNow)
	if err != nil {
		t.Fatal(err)
	}

	return stats
}

func setName(client *laraveltest.Client, exam *models.Exam, name string) {
	if err := model.Update(client.Context(), exam, db.Values{"name": name}); err != nil {
		panic(err)
	}
}
