package vat

import (
	"fmt"
	"strings"
	"testing"

	"app/support/tax/country"
)

func TestAnnualSettlementIncludesTheFinalPeriodOnceAndKeepsTheProvisionalCoefficient(t *testing.T) {
	t.Parallel()
	docs := []Document{{Kind: Received, PartyCountry: "CZ", PartyVatNo: "CZ12345678", Date: "2026-12-01", VATCoefficient: new(60), Rows: []Row{row(21, "1000", "210")}}}
	for _, tc := range []struct {
		coefficient                int
		effective, change, allowed int64
	}{
		{70, 70, 39, 165}, {94, 94, 140, 266}, {95, 100, 165, 291}, {0, 0, -255, -129},
	} {
		opts := EPOOptions{Form: FormReturn, Documents: docs, Period: Period{Year: 2026, Month: 12}, Taxpayer: testTaxpayer, FiledOn: "2027-01-21", Settlement: &country.VATSettlement{Coefficient: tc.coefficient, PreviousBase: 210, PreviousClaim: 126, Adjustment: -3}}
		xml := string(mustEPO(t, opts))
		for _, want := range []string{`koef_p20_nov="60"`, `odp_uprav_kf="126"`, fmt.Sprintf(`koef_p20_vypor="%d"`, tc.effective), fmt.Sprintf(`vypor_odp="%d"`, tc.change), fmt.Sprintf(`odp_zocelk="%d"`, tc.allowed)} {
			if !strings.Contains(xml, want) {
				t.Fatalf("missing %s: %s", want, xml)
			}
		}
	}
}
