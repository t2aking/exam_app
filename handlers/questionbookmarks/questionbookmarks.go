package questionbookmarks

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	return mark(r, new(date.Now(r)))
}

func Destroy(r *web.Request) *web.Response {
	return mark(r, nil)
}

// mark は「あとで見直す」印を付け外しする。解答画面からは JSON で、ほかの画面からは元のページに戻す。
func mark(r *web.Request, at *time.Time) *web.Response {
	question, err := model.FromRoute[models.Question](r, "question")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &question, db.Values{"bookmarked_at": at}); err != nil {
		return web.Fail(err)
	}

	if r.ExpectsJSON() {
		return web.JSON(map[string]bool{"bookmarked": at != nil})
	}

	return web.Back()
}
