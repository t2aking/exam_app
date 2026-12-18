package actions

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"

	"app/models"
)

// 苦手優先モードの重み。問題ごとに次を足した重みに比例した確率で、重複なしに抽選する。
//
//   - 基本: 1
//   - まだ解いたことがない: +3
//   - 最後の解答が不正解: +4
//   - 分野の正答率が低いほど、最大 +4（正答率 0% で +4、50% で +2、100% で 0）。
//     解答がまだない分野は 50% として扱う
//
// 例: 得意な分野で正解済みの問題は 1、初めての分野の未解答の問題は 6、
// 苦手な分野（0%）で直近に間違えた問題は 9。
const (
	baseWeight          = 1.0
	unansweredWeight    = 3.0
	lastWrongWeight     = 4.0
	weakCategoryWeight  = 4.0
	unknownCategoryRate = 0.5
)

func weaknessWeight(q models.Question, categoryAccuracy float64) float64 {
	weight := baseWeight + weakCategoryWeight*(1-categoryAccuracy)
	if len(q.Attempts) == 0 {
		return weight + unansweredWeight
	}
	if !q.Attempts[len(q.Attempts)-1].Correct {
		weight += lastWrongWeight
	}

	return weight
}

// categoryAccuracy は、分野ごとの正答率（全解答のうち正解の割合）を返す。
func categoryAccuracy(questions []models.Question) map[int64]float64 {
	correct := map[int64]int{}
	total := map[int64]int{}
	for _, q := range questions {
		for _, a := range q.Attempts {
			total[q.CategoryID]++
			if a.Correct {
				correct[q.CategoryID]++
			}
		}
	}

	accuracy := map[int64]float64{}
	for _, q := range questions {
		if total[q.CategoryID] == 0 {
			accuracy[q.CategoryID] = unknownCategoryRate
			continue
		}
		accuracy[q.CategoryID] = float64(correct[q.CategoryID]) / float64(total[q.CategoryID])
	}

	return accuracy
}

// pickWeak は、解答履歴（古い順）を読み込んだ問題から、苦手なものほど選ばれやすいように
// limit 問（0 なら全部）を選び、選んだ順に ID を返す。
func pickWeak(questions []models.Question, limit int, rng *rand.Rand) []int64 {
	accuracy := categoryAccuracy(questions)

	// 重み付きの重複なし抽選（Efraimidis–Spirakis）: u^(1/重み) の大きい順に取る...
	type candidate struct {
		id  int64
		key float64
	}
	candidates := make([]candidate, len(questions))
	for i, q := range questions {
		weight := weaknessWeight(q, accuracy[q.CategoryID])
		candidates[i] = candidate{id: q.ID, key: math.Pow(rng.Float64(), 1/weight)}
	}
	slices.SortFunc(candidates, func(a, b candidate) int { return cmp.Compare(b.key, a.key) })

	if limit > 0 && len(candidates) > limit {
		candidates = candidates[:limit]
	}
	ids := make([]int64, len(candidates))
	for i, c := range candidates {
		ids[i] = c.id
	}

	return ids
}
