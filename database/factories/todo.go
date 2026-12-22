package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Todo = factory.New(func(fake *factory.Faker) models.Todo {
	return models.Todo{
		Kind: models.TodoDealNextStep, Category: models.TodoDealNextStep.Category(), Key: string(models.TodoDealNextStep) + ":" + fake.Unique().Slug(),
	}
})

func TodoOf(account models.Account) func(*factory.Faker, *models.Todo) {
	return func(_ *factory.Faker, todo *models.Todo) {
		todo.AccountID = account.ID
	}
}

func OfKind(kind models.TodoKind) func(*factory.Faker, *models.Todo) {
	return func(fake *factory.Faker, todo *models.Todo) {
		todo.Kind, todo.Category, todo.Key = kind, kind.Category(), string(kind)+":"+fake.Unique().Slug()
	}
}

func Resolved(fake *factory.Faker, todo *models.Todo) {
	now := fake.Now()
	todo.ResolvedAt = &now
}
