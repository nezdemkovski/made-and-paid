package documents

import (
	"slices"

	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
	"app/support/tax/decimal"
)

func RemainingAdvanceBands(original []models.VatRow, previous []models.Invoice, selected *numeric.Decimal, payment numeric.Decimal) ([]models.VatRow, bool) {
	used := make(map[string]decimal.Money)
	for _, doc := range previous {
		for _, row := range doc.VatRows.V {
			key := money.Plain(row.Rate)
			used[key] = used[key].Plus(decimal.FromNumeric(row.Base)).Plus(decimal.FromNumeric(row.Vat))
		}
	}
	rows := slices.Clone(original)
	for i, row := range rows {
		gross := decimal.FromNumeric(row.Base).Plus(decimal.FromNumeric(row.Vat))
		rows[i].Base = money.FromAmount(gross.Minus(used[money.Plain(row.Rate)]).Amount)
		rows[i].Vat = numeric.Decimal{}
	}
	if selected == nil {
		return rows, true
	}
	index := slices.IndexFunc(rows, func(row models.VatRow) bool { return row.Rate.Equal(*selected) })
	if index < 0 || rows[index].Base.Cmp(payment) < 0 {
		return nil, false
	}
	return rows[index : index+1], true
}
