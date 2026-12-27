package accounting

import (
	"app/models"

	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
)

func DomesticInputVAT(country string, tax num.Amount, bands ...models.VatRow) bool {
	if country == l10n.DE.String() {
		return true
	}
	for _, band := range bands {
		if !band.Vat.IsZero() || !band.Rate.IsZero() && !band.Total.IsZero() {
			return false
		}
	}
	return tax.IsZero()
}
