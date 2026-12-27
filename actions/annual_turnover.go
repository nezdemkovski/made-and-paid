package actions

import (
	"app/support/documents"
	"app/support/tax/country"
	"context"
)

func SupportsAnnualTurnover(ctx context.Context) bool {
	provider, ok := country.Capability[country.AnnualTurnover](documents.Registry(), currentCountry(ctx))
	return ok && provider.AnnualTurnoverRule() == country.GermanSmallBusiness
}
