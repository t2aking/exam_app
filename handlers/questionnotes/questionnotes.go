package questionnotes

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const maxLength = 10000

type NoteForm struct {
	Note string `json:"note"`
}

func (f *NoteForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Note, rule.Max(maxLength).Message("メモは 10000 文字までです。")),
	)
}

// Update はメモを保存する。空にすると消す。
func Update(r *web.Request) *web.Response {
	question, err := model.FromRoute[models.Question](r, "question")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NoteForm]()
	if err != nil {
		return web.Fail(err)
	}

	var note *string
	if text := strings.TrimSpace(form.Note); text != "" {
		note = &text
	}
	if err := model.Update(r, &question, db.Values{"note": note}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
