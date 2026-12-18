package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	exams, err := actions.ExamSummaries(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Home", inertia.Props{"exams": exams})
}
