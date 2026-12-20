package examquestions

import (
	"net/url"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filter struct {
	actions.QuestionFilter
}

func (f *Filter) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(actions.StatusUnanswered, actions.StatusReview, actions.StatusMastered)),
	)
}

func Index(r *web.Request) *web.Response {
	exam, err := model.FromRoute[models.Exam](r, "exam")
	if err != nil {
		return web.Fail(err)
	}
	filter, err := r.Query[Filter]()
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().WhereEq("exam_id", exam.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := actions.ListQuestions(r, exam.ID, filter.QuestionFilter)
	if err != nil {
		return web.Fail(err)
	}

	page := r.Page(actions.QuestionsPerPage)
	from := min(page.Offset(), len(rows))
	to := min(from+page.Size, len(rows))
	questions := pagination.New(rows[from:to], len(rows), page).Appends(url.Values{
		"category":   {categoryParam(filter.CategoryID)},
		"status":     {filter.Status},
		"retired":    {flagParam(filter.Retired)},
		"bookmarked": {flagParam(filter.Bookmarked)},
		"q":          {filter.Search},
	})

	options := make([]map[string]any, len(categories))
	for i, c := range categories {
		options[i] = map[string]any{"id": c.ID, "name": c.Name}
	}

	return inertia.Render("Exams/Questions", inertia.Props{
		"exam":       map[string]any{"id": exam.ID, "name": exam.Name},
		"categories": options,
		"filters":    filter.QuestionFilter,
		"questions":  questions,
	})
}

func categoryParam(id int64) string {
	if id == 0 {
		return ""
	}

	return strconv.FormatInt(id, 10)
}

func flagParam(on bool) string {
	if on {
		return "1"
	}

	return ""
}
