package feature_test

import (
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

func TestWeakModePicksActiveQuestionsUpToTheLimit(t *testing.T) {
	client := tests.LoggedIn(t)
	exam := client.Create(factories.Exam)
	category := client.Create(factories.Category.For("exam", exam))
	other := client.Create(factories.Category.For("exam", exam))
	var active []int64
	for _, history := range []string{"", "o", "x", "xo", "oo", "ox"} {
		active = append(active, withHistory(client, category, history).ID)
	}
	withHistory(client, category, "x", retired)
	withHistory(client, other, "x")

	page := client.Post("/practice", url.Values{
		"exam_id": {id(exam.ID)}, "category_ids[]": {id(category.ID)}, "count": {"0"}, "mode": {"weak"},
	}).AssertRedirect("/practice").AssertProp("mode", "weak")

	got := ids(page.Prop[[]practiceQuestion]("questions"))
	slices.Sort(got)
	slices.Sort(active)
	if !slices.Equal(got, active) {
		t.Errorf("weak mode questions = %v, want every active question of the chosen category %v", got, active)
	}

	client.Post("/practice", url.Values{
		"exam_id": {id(exam.ID)}, "category_ids[]": {id(category.ID)}, "count": {"10"}, "mode": {"weak"},
	}).AssertInertiaMatches(func(props *webtest.JSON) { props.Count("questions", 6).Etc() })
}
