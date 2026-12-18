package feature_test

import "testing"

func TestTheVatStatementsOfTheEarliestYearOpen(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	vatPeriods(client, "1990")
	vatFile(t, client, "/vat-statements/1990/vat-return?period=1m", "DPH-1990-01.xml")
}
