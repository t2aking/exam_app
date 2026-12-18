package actions

import (
	"math/rand/v2"
	"slices"
	"testing"

	"app/models"
)

func TestWeaknessWeight(t *testing.T) {
	tests := []struct {
		name       string
		history    string
		accuracy   float64
		wantWeight float64
	}{
		{"正解済み・得意な分野", "o", 1.0, 1},
		{"正解済み・半々の分野", "xo", 0.5, 3},
		{"未解答・初めての分野", "", 0.5, 6},
		{"直近で不正解・苦手な分野", "ox", 0.0, 9},
		{"直近で不正解・得意な分野", "ox", 1.0, 5},
	}

	for _, tt := range tests {
		got := weaknessWeight(question(1, tt.history), tt.accuracy)
		if got != tt.wantWeight {
			t.Errorf("%s: weight = %v, want %v", tt.name, got, tt.wantWeight)
		}
	}
}

func TestCategoryAccuracy(t *testing.T) {
	questions := []models.Question{
		question(1, "oox"), question(1, "o"), // 分野 1: 4 回中 3 回正解
		question(2, ""), // 分野 2: 解答なし
	}

	got := categoryAccuracy(questions)

	if got[1] != 0.75 {
		t.Errorf("accuracy of category 1 = %v, want 0.75", got[1])
	}
	if got[2] != 0.5 {
		t.Errorf("accuracy of a category without answers = %v, want 0.5", got[2])
	}
}

func TestPickWeakFavorsWeakQuestions(t *testing.T) {
	strong := []models.Question{question(1, "oo"), question(1, "oo"), question(1, "oo"), question(1, "oo")}
	weakCategory := question(2, "xo") // 正解済みだが、苦手な分野（正答率 50%）
	recentlyWrong := question(1, "ox")
	unanswered := question(1, "")
	questions := append(slices.Clone(strong), weakCategory, recentlyWrong, unanswered)
	for i := range questions {
		questions[i].ID = int64(i + 1)
	}

	counts := map[int64]int{}
	rng := rand.New(rand.NewPCG(1, 2))
	for range 2000 {
		for _, id := range pickWeak(questions, 1, rng) {
			counts[id]++
		}
	}

	strongAverage := (counts[1] + counts[2] + counts[3] + counts[4]) / 4
	for _, q := range []struct {
		name string
		id   int64
	}{{"苦手な分野の問題", 5}, {"直近で間違えた問題", 6}, {"未解答の問題", 7}} {
		if counts[q.id] < 2*strongAverage {
			t.Errorf("%s was picked %d times, want at least twice the %d of a strong question", q.name, counts[q.id], strongAverage)
		}
	}
}

func TestPickWeakReturnsDistinctQuestionsUpToTheLimit(t *testing.T) {
	questions := []models.Question{{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}, {ID: 5}}
	rng := rand.New(rand.NewPCG(3, 4))

	picked := pickWeak(questions, 3, rng)
	all := pickWeak(questions, 0, rng)

	if len(picked) != 3 || len(slices.Compact(slices.Sorted(slices.Values(picked)))) != 3 {
		t.Errorf("pickWeak(limit 3) = %v, want 3 distinct questions", picked)
	}
	if len(all) != 5 || len(slices.Compact(slices.Sorted(slices.Values(all)))) != 5 {
		t.Errorf("pickWeak(no limit) = %v, want all 5 questions once each", all)
	}
}

// question は、分野 categoryID の問題に "xo" のような履歴（x: 不正解、o: 正解。古い順）の解答を付ける。
func question(categoryID int64, history string) models.Question {
	q := models.Question{CategoryID: categoryID}
	for _, r := range history {
		q.Attempts = append(q.Attempts, models.Attempt{Correct: r == 'o'})
	}

	return q
}
