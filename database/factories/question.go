package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Question は単一選択の問題を作る。試験は分野から決まる
var Question = factory.New(func(fake *factory.Faker) models.Question {
	return models.Question{
		ExternalID:  fake.UUID(),
		Format:      models.SingleChoice,
		Body:        fake.Paragraph(),
		Explanation: new(fake.Paragraph()),
	}
}).For("category", Category)

func MultipleChoice(_ *factory.Faker, q *models.Question) {
	q.Format = models.MultipleChoice
}
