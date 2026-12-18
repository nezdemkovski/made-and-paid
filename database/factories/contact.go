package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Contact = factory.New(func(fake *factory.Faker) models.Contact {
	return models.Contact{
		Type: models.ContactCustomer, Name: fake.Company(), Country: SampleCountry, SuggestionEnabled: true,
	}
}).For(Account)
