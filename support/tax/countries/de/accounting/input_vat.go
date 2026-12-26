package accounting

import (
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
)

func DomesticInputVAT(country string, tax num.Amount) bool {
	return tax.IsZero() || country == l10n.DE.String()
}
