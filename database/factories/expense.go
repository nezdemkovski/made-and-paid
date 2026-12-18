package factories

import (
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var Expense = factory.New(func(fake *factory.Faker) models.Expense {
	issued := date.Of(fake.Now())
	number := "N" + issued.Format("200601") + strconv.Itoa(fake.Unique().Number(10, 99))
	return models.Expense{
		Number: &number, Status: models.ExpenseOpen, DocumentType: models.ExpenseTypeInvoice, IssuedOn: issued,
		ReceivedOn: &issued, TaxableFulfillmentDue: &issued, PaymentMethod: models.PaymentMethodBank,
		RemindDueDate: true, TaxDeductible: true, Currency: "CZK", ExchangeRate: numeric.FromInt(1),
		VatPriceMode: models.VatPriceWithoutVat,
		Lines:        db.NewJSON([]models.DocumentLine{}), LineSummaries: db.NewJSON([]models.LineSummary{}),
		VatRows: db.NewJSON([]models.VatRow{}),
	}
}).For(Account)
