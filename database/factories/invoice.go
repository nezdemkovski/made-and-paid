package factories

import (
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var Invoice = factory.New(func(fake *factory.Faker) models.Invoice {
	issued := date.Of(fake.Now())
	number := issued.Format("2006") + "-" + strconv.Itoa(fake.Unique().Number(1000, 9999))
	country := SampleCountry
	return models.Invoice{
		DocumentType: models.DocumentTypeInvoice, Number: &number, PaymentReference: &number, Status: models.InvoiceOpen,
		IssuedOn: issued, TaxableFulfillmentDue: &issued, DueOn: issued.AddDays(14), Due: 14,
		PaymentMethod: models.PaymentMethodBank, Currency: "CZK", ExchangeRate: numeric.FromInt(1),
		Language: models.LanguageCzech, IbanVisibility: models.IbanAutomatically, Theme: models.ThemeFolio,
		VatPriceMode: models.VatPriceWithoutVat,
		Lines:        db.NewJSON([]models.DocumentLine{}), LineSummaries: db.NewJSON([]models.LineSummary{}),
		Supplier: db.NewJSON(models.PartySnapshot{Name: fake.Company(), Country: &country, VatMode: models.VatModeNonPayer}),
		Client:   db.NewJSON(models.PartySnapshot{Name: fake.Company(), Country: &country}),
		VatRows:  db.NewJSON([]models.VatRow{}), Advances: db.NewJSON([]models.InvoiceAdvance{}),
		Token: fake.Unique().Alphanumeric(10),
	}
}).For(Account)
