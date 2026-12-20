package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/examquestions"
	"app/handlers/examstats"
	"app/handlers/home"
	"app/handlers/practiceanswers"
	"app/handlers/practiceretries"
	"app/handlers/practices"
	"app/handlers/questionbookmarks"
	"app/handlers/questionimports"
	"app/handlers/questionnotes"
	"app/handlers/questions"
	"app/handlers/sessions"
	"app/handlers/stats"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", home.Show).Name("home")
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/stats", stats.Show).Name("stats")
		route.Get("/exams/{exam}/stats", examstats.Show).Name("exams.stats")
		route.Get("/exams/{exam}/questions", examquestions.Index).Name("exams.questions")
		route.Get("/questions/{question}", questions.Show).Name("questions.show")
		route.Post("/questions/{question}/bookmark", questionbookmarks.Store)
		route.Delete("/questions/{question}/bookmark", questionbookmarks.Destroy)
		route.Put("/questions/{question}/note", questionnotes.Update)

		route.Get("/practice/create", practices.Create).Name("practice.create")
		route.Post("/practice", practices.Store)
		route.Get("/practice", practices.Show).Name("practice.show")
		route.Post("/practice/answers", practiceanswers.Store)
		route.Post("/practice/retries", practiceretries.Store)

		route.Resource("question-imports", routing.Resource{
			Create: questionimports.Create,
			Store:  questionimports.Store,
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
