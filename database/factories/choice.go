package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Choice = factory.New(func(fake *factory.Faker) models.Choice {
	return models.Choice{
		Key:      fake.UUID(),
		Body:     fake.Sentence(),
		Position: int64(fake.Number(1, 100)),
	}
}).For("question", Question)

func Correct(_ *factory.Faker, c *models.Choice) {
	c.Correct = true
}
