package factories

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var ExpenseGenerator = factory.New(func(fake *factory.Faker) models.ExpenseGenerator {
	return models.ExpenseGenerator{
		Name: fake.Words(2), Draft: true, Active: true, DocumentType: models.ExpenseTypeInvoice, StartOn: date.Of(fake.Now()), PeriodCount: 1,
		PeriodUnit: models.RecurrenceMonth, Due: 14, RemindDueDate: true, TaxDeductible: true, PaymentMethod: models.PaymentMethodBank,
		Currency: "CZK", ExchangeRate: numeric.FromInt(1), VatPriceMode: models.VatPriceWithoutVat,
		Lines: db.NewJSON([]models.DocumentLine{}), LineSummaries: db.NewJSON([]models.LineSummary{}), VatRows: db.NewJSON([]models.VatRow{}),
	}
}).For(Account)
