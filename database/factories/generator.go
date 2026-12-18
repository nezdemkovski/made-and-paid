package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var Generator = factory.New(func(fake *factory.Faker) models.Generator {
	return models.Generator{
		Name: fake.Words(2), DocumentType: models.DocumentTypeInvoice, PaymentMethod: models.PaymentMethodBank, Due: 14,
		Currency: "CZK", ExchangeRate: numeric.FromInt(1), Language: models.LanguageCzech, IbanVisibility: models.IbanAutomatically,
		Theme: models.ThemeFolio, VatPriceMode: models.VatPriceWithoutVat, Active: true, PeriodUnit: models.RecurrenceMonth,
		PeriodCount: 1, Lines: db.NewJSON([]models.DocumentLine{}), LineSummaries: db.NewJSON([]models.LineSummary{}),
	}
}).For(Account)
