package stats

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	stats, err := actions.OverallStatsFor(r, date.Now(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Stats", inertia.Props{"stats": stats})
}
