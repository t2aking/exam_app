package examstats

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	exam, err := model.FromRoute[models.Exam](r, "exam")
	if err != nil {
		return web.Fail(err)
	}

	stats, err := actions.LearningStatsFor(r, exam.ID, date.Now(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Exams/Stats", inertia.Props{
		"exam":  map[string]any{"id": exam.ID, "name": exam.Name},
		"stats": stats,
	})
}
