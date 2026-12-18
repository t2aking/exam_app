package home

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	exams, err := actions.ExamSummaries(r, date.Now(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Home", inertia.Props{"exams": exams})
}
