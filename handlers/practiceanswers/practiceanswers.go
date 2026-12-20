package practiceanswers

import (
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
)

type AnswerForm struct {
	QuestionID int64    `json:"question_id"`
	ChoiceKeys []string `json:"choice_keys"`
}

func (f *AnswerForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.QuestionID, rule.Required),
		rule.Field(&f.ChoiceKeys, rule.Required.Message("選択肢を選んでください。"), rule.Max(26)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[AnswerForm]()
	if err != nil {
		return web.Fail(err)
	}

	practice, ok := r.Session().Value[actions.Practice]("practice")
	if !ok || !practice.Includes(form.QuestionID) {
		return web.Abort(http.StatusNotFound)
	}

	result, err := actions.AnswerQuestion(r, form.QuestionID, form.ChoiceKeys)
	if err != nil {
		return web.Fail(err)
	}
	practice.Record(form.QuestionID, result.Correct)
	r.Session().Put("practice", practice)

	return web.JSON(result)
}
