package questions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	question, err := actions.QuestionWithHistory().FromRoute(r, "question")
	if err != nil {
		return web.Fail(err)
	}
	detail, attempts := actions.DetailOf(question)

	return inertia.Render("Questions/Show", inertia.Props{"question": detail, "attempts": attempts})
}
