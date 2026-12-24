package documents

import (
	"github.com/invopop/gobl/num"

	"app/models"
	"app/support/money"
	"app/support/tax/decimal"
)

func settlementSummary(base, vat num.Amount, original models.DocumentLine, inclusive bool) models.LineSummary {
	subtotal := money.FromAmount(base)
	gross := money.FromAmount(decimal.Add(base, vat))
	amount, net := subtotal, original.UnitPrice
	if inclusive {
		amount = gross
		net = money.FromAmount(decimal.ProportionAt(decimal.Share{Amount: decimal.Int(1), Part: base, Total: money.MustAmount(money.Trim(original.Quantity))}, 4))
	}
	return models.LineSummary{Amount: amount, Base: subtotal, NetUnitPrice: net, WithVat: gross}
}
