package practices

import (
	"math/rand/v2"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const sessionKey = "practice"

type StartForm struct {
	ExamID      int64   `json:"exam_id"`
	CategoryIDs []int64 `json:"category_ids"`
	Count       int     `json:"count"`
	Mode        string  `json:"mode"`
}

func (f *StartForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ExamID,
			rule.Required.Message("試験を選んでください。"),
			model.Exists[models.Exam]().Message("試験を選んでください。"),
		),
		rule.Field(&f.CategoryIDs, rule.Required.Message("分野を 1 つ以上選んでください。")),
		rule.Field(&f.Count, rule.In(0, 10, 20).Message("出題数を選んでください。")),
		rule.Field(&f.Mode, rule.In("", actions.ModeCategory, actions.ModeReview, actions.ModeWeak, actions.ModeBookmarked).Message("出題のしかたを選んでください。")),
	)
}

func Create(r *web.Request) *web.Response {
	exams, err := model.Query[models.Exam]().
		WithQuery("categories", func(q *model.Builder[models.Category]) *model.Builder[models.Category] {
			return q.WithCount("active_questions").OrderBy("name")
		}).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	setups := make([]examSetup, 0, len(exams))
	for _, exam := range exams {
		reviews, err := actions.ReviewCounts(r, exam.ID)
		if err != nil {
			return web.Fail(err)
		}
		bookmarks, err := actions.BookmarkCounts(r, exam.ID)
		if err != nil {
			return web.Fail(err)
		}
		setup := examSetup{ID: exam.ID, Name: exam.Name}
		for _, c := range exam.Categories {
			setup.Categories = append(setup.Categories, categorySetup{
				ID:             c.ID,
				Name:           c.Name,
				QuestionsCount: *c.ActiveQuestionsCount,
				ReviewCount:    reviews[c.ID],
				BookmarkCount:  bookmarks[c.ID],
			})
		}
		setups = append(setups, setup)
	}

	selected, err := r.Query[Selection]()
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Practice/Create", inertia.Props{"exams": setups, "selected": selected})
}

// Selection は、ホーム画面などから開いたときに最初に選んでおく試験と出題のしかた。
type Selection struct {
	ExamID int64  `json:"exam_id"`
	Mode   string `json:"mode"`
}

type examSetup struct {
	ID         int64           `json:"id"`
	Name       string          `json:"name"`
	Categories []categorySetup `json:"categories"`
}

type categorySetup struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	QuestionsCount int    `json:"questions_count"`
	ReviewCount    int    `json:"review_count"`
	BookmarkCount  int    `json:"bookmark_count"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StartForm]()
	if err != nil {
		return web.Fail(err)
	}

	practice, err := actions.StartPractice(r, form.ExamID, form.CategoryIDs, form.Count, form.Mode)
	if err != nil {
		return web.Fail(err)
	}
	if len(practice.QuestionIDs) == 0 {
		switch practice.Mode {
		case actions.ModeReview:
			return web.Invalid("mode", "選んだ分野には復習する問題がありません。")
		case actions.ModeBookmarked:
			return web.Invalid("mode", "選んだ分野には見直す印の付いた問題がありません。")
		}

		return web.Invalid("category_ids", "選んだ分野には出題できる問題がありません。")
	}

	r.Session().Put(sessionKey, practice)

	return web.RedirectRoute("practice.show")
}

type practiceQuestion struct {
	ID         int64                 `json:"id"`
	Category   string                `json:"category"`
	Format     models.QuestionFormat `json:"format"`
	Body       string                `json:"body"`
	Choices    []practiceChoice      `json:"choices"`
	Bookmarked bool                  `json:"bookmarked"`
}

type practiceChoice struct {
	Key  string `json:"key"`
	Body string `json:"body"`
}

func Show(r *web.Request) *web.Response {
	practice, ok := r.Session().Value[actions.Practice](sessionKey)
	if !ok || len(practice.QuestionIDs) == 0 {
		return web.RedirectRoute("practice.create")
	}

	exam, err := model.Find[models.Exam](r, practice.ExamID)
	if err != nil {
		return web.Fail(err)
	}
	questions, err := model.Query[models.Question]().
		With("category").
		WithQuery("choices", func(q *model.Builder[models.Choice]) *model.Builder[models.Choice] {
			return q.OrderBy("position")
		}).
		FindMany(r, practice.QuestionIDs)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Practice/Show", inertia.Props{
		"id":        practice.ID,
		"exam":      exam.Name,
		"mode":      practice.Mode,
		"questions": inOrder(questions, practice.QuestionIDs),
	})
}

// inOrder は、選んだ順に並べ直し、正解や解説を除いて選択肢をシャッフルする。
func inOrder(questions []models.Question, ids []int64) []practiceQuestion {
	out := make([]practiceQuestion, 0, len(ids))
	for _, id := range ids {
		i := slices.IndexFunc(questions, func(q models.Question) bool { return q.ID == id })
		if i < 0 {
			continue
		}
		q := questions[i]

		choices := make([]practiceChoice, len(q.Choices))
		for j, c := range q.Choices {
			choices[j] = practiceChoice{Key: c.Key, Body: c.Body}
		}
		if !q.FixedChoiceOrder {
			rand.Shuffle(len(choices), func(a, b int) { choices[a], choices[b] = choices[b], choices[a] })
		}

		out = append(out, practiceQuestion{
			ID:         q.ID,
			Category:   q.Category.Name,
			Format:     q.Format,
			Body:       q.Body,
			Choices:    choices,
			Bookmarked: q.BookmarkedAt != nil,
		})
	}

	return out
}
