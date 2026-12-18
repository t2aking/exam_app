package questionimports

import (
	"io"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/questionbank"
)

type ImportForm struct {
	File *web.Upload `json:"file"`
}

func (f *ImportForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File,
			rule.Required.Message("取り込む JSON ファイルを選んでください。"),
			rule.File,
			rule.Max(5120).Message("ファイルは 5 MB 以下にしてください。"),
		),
	)
}

func Create(r *web.Request) *web.Response {
	exams, err := model.Query[models.Exam]().WithCount("questions").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("QuestionImports/Create", inertia.Props{"exams": exams})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ImportForm]()
	if err != nil {
		return web.Fail(err)
	}

	data, err := read(form.File)
	if err != nil {
		return web.Fail(err)
	}

	file, problems := questionbank.Parse(data)
	if len(problems) > 0 {
		inertia.Flash(r, "importProblems", problems)

		return web.RedirectRoute("question-imports.create")
	}

	summary, err := actions.ImportQuestionBank(r, file)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "importSummary", summary)

	return web.RedirectRoute("question-imports.create")
}

func read(upload *web.Upload) ([]byte, error) {
	f, err := upload.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return io.ReadAll(f)
}
