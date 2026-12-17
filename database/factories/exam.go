package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Exam = factory.New(func(fake *factory.Faker) models.Exam {
	return models.Exam{
		Code: fake.Unique().Slug(),
		Name: fake.Sentence(),
	}
})
