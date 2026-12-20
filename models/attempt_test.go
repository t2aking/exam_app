package models_test

import (
	"strings"
	"testing"

	"app/models"
)

func TestNeedsReview(t *testing.T) {
	tests := map[string]bool{
		"":      false, // まだ解いていない
		"o":     false,
		"oooo":  false,
		"x":     true,
		"xo":    true, // 1 回正解しただけではまだ対象
		"xoo":   false,
		"xooo":  false,
		"xox":   true, // 途中で間違えたらやり直し
		"xoxo":  true,
		"xoxoo": false,
		"xoox":  true, // 外れたあとに間違えたら、また対象
		"oox":   true,
	}

	for history, want := range tests {
		if got := models.NeedsReview(attempts(history)); got != want {
			t.Errorf("NeedsReview(%q) = %v, want %v", history, got, want)
		}
	}
}

func TestReviewRemaining(t *testing.T) {
	tests := map[string]int{
		"":     0, // まだ解いていない
		"o":    0,
		"x":    2,
		"xo":   1,
		"xoo":  0,
		"xoox": 2,
	}

	for history, want := range tests {
		if got := models.ReviewRemaining(attempts(history)); got != want {
			t.Errorf("ReviewRemaining(%q) = %d, want %d", history, got, want)
		}
	}
}

// attempts は "xoo" のような履歴（x: 不正解、o: 正解。古い順）から解答履歴を作る。
func attempts(history string) []models.Attempt {
	var out []models.Attempt
	for _, r := range strings.Split(history, "") {
		if r != "" {
			out = append(out, models.Attempt{Correct: r == "o"})
		}
	}

	return out
}
