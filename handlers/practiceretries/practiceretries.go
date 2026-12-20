package practiceretries

import (
	"go.laravel.com/web"

	"app/actions"
)

// Store は、いまの回で間違えた問題だけで新しい回を始める。
func Store(r *web.Request) *web.Response {
	practice, ok := r.Session().Value[actions.Practice]("practice")
	if !ok || len(practice.WrongIDs) == 0 {
		return web.RedirectRoute("practice.create")
	}

	r.Session().Put("practice", practice.Retry())

	return web.RedirectRoute("practice.show")
}
