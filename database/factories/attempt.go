package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Attempt = factory.New(func(fake *factory.Faker) models.Attempt {
	return models.Attempt{
		Correct:            fake.Boolean(50),
		SelectedChoiceKeys: db.JSON[[]string]{V: []string{}},
		AnsweredAt:         fake.Now(),
	}
}).For("question", Question)
