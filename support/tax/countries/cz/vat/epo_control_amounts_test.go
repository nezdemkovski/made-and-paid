package vat

import (
	"strings"
	"testing"

	"app/support/tax/decimal"
)

func TestControlStatementRejectsAnOversizedAggregateBeforeWritingXML(t *testing.T) {
	opts := EPOOptions{Form: FormControlStatement, Taxpayer: testTaxpayer, Period: Period{Year: 2026, Month: 11}, FiledOn: "2026-12-12"}
	sale := Document{Kind: Issued, Date: "2026-11-07", PartyCountry: "CZ", Rows: []Row{row(21, "999999999999.99", "210000000000.00")}}
	for range 100 {
		opts.Documents = append(opts.Documents, sale)
	}
	sale.Rows = []Row{row(21, "0.99", "0.21")}
	opts.Documents = append(opts.Documents, sale)
	if x := string(mustEPO(t, opts)); !strings.Contains(x, `<VetaA5 zakl_dane1="99999999999999.99"`) {
		t.Fatal(x)
	}
	opts.Documents[100].Rows = []Row{row(21, "1.00", "0.21")}
	x, err := EPO(opts)
	if len(x) != 0 || err == nil || err.Error() != "country: filing.amount: The VAT amount exceeds the 14-digit limit." {
		t.Fatalf("expected no export and a field error, got %d bytes and %v", len(x), err)
	}
}

func TestControlAmountsUseTheWidthOfEachExportedField(t *testing.T) {
	large := m("-100000000000000.00")
	bad := Bands{B2: BandAmount{VAT: large}}
	listed := []KhListed{{Bands: bad}}
	for section, ks := range map[string]ControlStatement{
		"A1": {A1: []KhA1{{Base: large}}},
		"A2": {A2: []KhA2{{Bands: bad}}},
		"A4": {A4: listed},
		"A5": {A5: Bands{B3: BandAmount{Base: m("99999999999999.995")}}},
		"B1": {B1: listed},
		"B2": {B2: listed},
		"B3": {B3: bad},
	} {
		if err := ks.validateAmounts(); err == nil || err.Error() != "country: filing.amount: The VAT amount exceeds the 14-digit limit." {
			t.Errorf("%s: %v", section, err)
		}
	}
	ks := ControlStatement{A1: []KhA1{{Base: m("-99999999999999.994")}}, C: map[Line]decimal.Money{LineObrat23: m("9999999999999999.99")}}
	if err := ks.validateAmounts(); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"10000000000000000.00", "-10000000000000000.00"} {
		ks.C[LineObrat23] = m(value)
		if err := ks.validateAmounts(); err == nil || err.Error() != "country: filing.amount: The VAT amount exceeds the 16-digit limit." {
			t.Errorf("C %s: %v", value, err)
		}
	}
}
