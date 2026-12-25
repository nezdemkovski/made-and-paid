package accounting

import (
	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
)

func PostingSplits(rows []models.VatRow, total, vat numeric.Decimal) []Split {
	if len(rows) == 0 && vat.IsZero() {
		return []Split{{Rate: "0", Gross: money.MustAmount(total)}}
	}
	var result []Split
	for _, r := range rows {
		result = append(result, Split{Rate: money.Plain(r.Rate), Gross: money.MustAmount(r.Total), VAT: money.MustAmount(r.Vat)})
	}
	return result
}
