package factories

import (
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var Estimate = factory.New(func(fake *factory.Faker) models.Estimate {
	issued := date.Of(fake.Now())
	number := "NB" + issued.Format("2006") + "-" + strconv.Itoa(fake.Unique().Number(1000, 9999))
	country := SampleCountry
	return models.Estimate{
		Number: &number, Status: models.EstimateOpen, DocumentType: models.EstimateTypeEstimate,
		IssuedOn: issued, ExpiresOn: issued.AddMonths(1), Currency: "CZK", ExchangeRate: numeric.FromInt(1),
		Language: models.LanguageCzech, VatPriceMode: models.VatPriceWithoutVat,
		Lines: db.NewJSON([]models.DocumentLine{}), LineSummaries: db.NewJSON([]models.LineSummary{}),
		Supplier: db.NewJSON(models.PartySnapshot{Name: fake.Company(), Country: &country, VatMode: models.VatModeNonPayer}),
		Client:   db.NewJSON(models.PartySnapshot{Name: fake.Company(), Country: &country}),
		VatRows:  db.NewJSON([]models.VatRow{}), Token: fake.Unique().Alphanumeric(10),
	}
}).For(Account)
