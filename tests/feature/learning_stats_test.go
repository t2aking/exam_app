package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// 2026-12-18（金）12:00 日本時間。
var statsNow = time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)

func TestDailyCountsAreSplitAtMidnightInJapan(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	question := client.Create(factories.Question.For("category", category))
	answerAt(client, question, time.Date(2026, 12, 17, 14, 59, 0, 0, time.UTC), true)  // 日本時間 12/17 23:59
	answerAt(client, question, time.Date(2026, 12, 17, 15, 30, 0, 0, time.UTC), false) // 日本時間 12/18 00:30
	answerAt(client, question, time.Date(2026, 12, 18, 2, 0, 0, 0, time.UTC), true)    // 日本時間 12/18 11:00

	stats := learningStats(t, client, exam)

	if len(stats.Days) != actions.StatsDays {
		t.Fatalf("got %d days, want %d", len(stats.Days), actions.StatsDays)
	}
	last, beforeLast := stats.Days[len(stats.Days)-1], stats.Days[len(stats.Days)-2]
	if last.Date != "2026-12-18" || last.Answered != 2 || last.Correct != 1 {
		t.Errorf("today = %+v, want 2026-12-18 with 2 answered and 1 correct", last)
	}
	if beforeLast.Date != "2026-12-17" || beforeLast.Answered != 1 || beforeLast.Correct != 1 {
		t.Errorf("yesterday = %+v, want 2026-12-17 with 1 answered and 1 correct", beforeLast)
	}
	if first := stats.Days[0]; first.Date != "2025-12-19" || first.Answered != 0 {
		t.Errorf("first day = %+v, want an empty 2025-12-19", first)
	}
}

func TestDailyCountsLeaveOutAnswersOlderThanAYear(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	question := client.Create(factories.Question.For("category", category))
	answerAt(client, question, time.Date(2025, 12, 18, 3, 0, 0, 0, time.UTC), true) // ちょうど 1 年前（範囲外）

	stats := learningStats(t, client, exam)

	for _, day := range stats.Days {
		if day.Answered != 0 {
			t.Errorf("day %s has %d answers, want none", day.Date, day.Answered)
		}
	}
	if stats.Categories[0].Mastered != 1 {
		t.Errorf("mastery = %+v, want the old correct answer to count as mastered", stats.Categories[0])
	}
}

func TestWeeklyAccuracyStartsOnMondayInJapan(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	question := client.Create(factories.Question.For("category", category))
	answerAt(client, question, time.Date(2026, 12, 13, 15, 30, 0, 0, time.UTC), true) // 日本時間 12/14（月）00:30 → 今週
	answerAt(client, question, time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC), false)  // 日本時間 12/14（月）09:00 → 今週
	answerAt(client, question, time.Date(2026, 12, 13, 14, 0, 0, 0, time.UTC), true)  // 日本時間 12/13（日）23:00 → 先週
	answerAt(client, question, time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC), false)  // 日本時間 11/30（月）→ 3 週前

	stats := learningStats(t, client, exam)

	if len(stats.Weeks) != actions.StatsWeeks {
		t.Fatalf("got %d weeks, want %d", len(stats.Weeks), actions.StatsWeeks)
	}
	n := len(stats.Weeks)
	assertWeek(t, stats.Weeks[n-1], "2026-12-14", 2, 1)
	assertWeek(t, stats.Weeks[n-2], "2026-12-07", 1, 1)
	assertWeek(t, stats.Weeks[n-3], "2026-11-30", 1, 0)
	assertWeek(t, stats.Weeks[n-4], "2026-11-23", 0, 0)
	if acc := stats.Weeks[n-3].Accuracy; acc == nil || *acc != 0 {
		t.Errorf("accuracy of the week of 11/30 = %v, want 0", acc)
	}
	if stats.Weeks[n-4].Accuracy != nil {
		t.Errorf("a week without answers has accuracy %v, want none", *stats.Weeks[n-4].Accuracy)
	}
	if acc := stats.Weeks[n-1].Accuracy; acc == nil || *acc != 0.5 {
		t.Errorf("this week's accuracy = %v, want 0.5", acc)
	}
	if stats.Weeks[0].Start != "2026-09-28" {
		t.Errorf("first week starts %s, want 2026-09-28", stats.Weeks[0].Start)
	}
}

func TestMasteryDividesEveryActiveQuestion(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, network := examWithCategory(client, "ネットワーク")
	security := client.Create(factories.Category.For("exam", exam), func(c *models.Category) { c.Name = "セキュリティ" })
	withHistory(client, network, "")    // 未解答
	withHistory(client, network, "o")   // 正解済み
	withHistory(client, network, "xoo") // 正解済み（復習から外れた）
	withHistory(client, network, "xo")  // 復習待ち
	withHistory(client, network, "x")   // 復習待ち
	withHistory(client, network, "x", retired)
	withHistory(client, security, "")

	stats := learningStats(t, client, exam)

	if len(stats.Categories) != 2 {
		t.Fatalf("got %d categories, want 2", len(stats.Categories))
	}
	sec, net := stats.Categories[0], stats.Categories[1]
	if net.Name != "ネットワーク" || net.Unanswered != 1 || net.Mastered != 2 || net.Review != 2 {
		t.Errorf("network = %+v, want 1 unanswered, 2 mastered, 2 awaiting review", net)
	}
	if net.Unanswered+net.Mastered+net.Review != 5 {
		t.Errorf("network mastery adds up to %d, want its 5 active questions", net.Unanswered+net.Mastered+net.Review)
	}
	if net.Answered != 7 || net.Correct != 4 || net.Accuracy == nil {
		t.Errorf("network tally = %+v, want 4 of 7 correct", net)
	}
	if sec.Name != "セキュリティ" || sec.Unanswered != 1 || sec.Accuracy != nil {
		t.Errorf("security = %+v, want 1 unanswered and no accuracy", sec)
	}
}

func TestStatsLeaveOutRetiredQuestionsAndOtherExams(t *testing.T) {
	client := tests.LoggedIn(t)
	exam, category := examWithCategory(client)
	retiredQuestion := client.Create(factories.Question.For("category", category), retired)
	answerAt(client, retiredQuestion, statsNow.Add(-time.Hour), true)
	otherExam := client.Create(factories.Question)
	answerAt(client, otherExam, statsNow.Add(-time.Hour), true)

	stats := learningStats(t, client, exam)

	if today := stats.Days[len(stats.Days)-1]; today.Answered != 0 {
		t.Errorf("today = %+v, want no answers", today)
	}
	if week := stats.Weeks[len(stats.Weeks)-1]; week.Answered != 0 {
		t.Errorf("this week = %+v, want no answers", week)
	}
	if c := stats.Categories[0]; c.Unanswered+c.Mastered+c.Review != 0 {
		t.Errorf("category = %+v, want no active questions", c)
	}
}

func examWithCategory(client *laraveltest.Client, name ...string) (models.Exam, models.Category) {
	exam := client.Create(factories.Exam)
	category := client.Create(factories.Category.For("exam", exam), func(c *models.Category) {
		if len(name) > 0 {
			c.Name = name[0]
		}
	})

	return exam, category
}

func answerAt(client *laraveltest.Client, question models.Question, at time.Time, correct bool) {
	client.Create(factories.Attempt.For("question", question), func(a *models.Attempt) {
		a.Correct = correct
		a.SelectedChoiceKeys = db.JSON[[]string]{V: []string{"a"}}
		a.AnsweredAt = at
	})
}

func learningStats(t *testing.T, client *laraveltest.Client, exam models.Exam) actions.LearningStats {
	t.Helper()
	stats, err := actions.LearningStatsFor(client.Context(), exam.ID, statsNow)
	if err != nil {
		t.Fatal(err)
	}

	return stats
}

func assertWeek(t *testing.T, week actions.WeekStat, start string, answered, correct int) {
	t.Helper()
	if week.Start != start || week.Answered != answered || week.Correct != correct {
		t.Errorf("week = %+v, want start %s with %d answered and %d correct", week, start, answered, correct)
	}
}
