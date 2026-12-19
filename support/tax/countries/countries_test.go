package countries

import (
	"testing"

	"app/models"
	"app/support/tax/country"
)

func TestTheIncomeTaxFlagMatchesTheContractTheAppUses(t *testing.T) {
	t.Parallel()
	r := country.NewRegistry()
	Register(r)
	for _, code := range r.Codes() {
		_, implements := country.Capability[models.IncomeTaxModule](r, code)
		if flag := r.Profile(code).Capabilities.IncomeTax; flag != implements {
			t.Errorf("%s: incomeTax capability %v, implements models.IncomeTaxModule %v", code, flag, implements)
		}
	}
}
