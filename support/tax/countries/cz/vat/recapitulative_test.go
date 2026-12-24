package vat

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestRecapitulative(t *testing.T) {
	t.Parallel()
	rows := ComputeRecapitulative(periodDocuments())
	if fmt.Sprint(rows) != "[{DE 123456789 3 25411 2}]" {
		t.Errorf("rows %v", rows)
	}
	x := string(mustEPO(t, EPOOptions{Form: FormRecapitulative, Documents: periodDocuments(), Period: Period{Year: 2026, Quarter: 4},
		Taxpayer: testTaxpayer, FiledOn: "2027-01-25"}))
	for _, want := range []string{
		`<VetaD dokument="SHV" k_uladis="DPH" shvies_forma="R" rok="2026" ctvrt="4"`,
		`<VetaR c_rad="1" k_stat="DE" c_vat="123456789" k_pln_eu="3" pln_pocet="2" pln_hodnota="25411"/>`,
	} {
		if !strings.Contains(x, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestEUStatementRoundsEachSupplyCodeAfterGrouping(t *testing.T) {
	t.Parallel()
	var docs []Document
	for _, sale := range []struct{ code, base string }{
		{"3", "3303"}, {"0", "1101"}, {"2", "2202"}, {"1", "2102"}, {"0", "200.15"},
	} {
		docs = append(docs, Document{
			Kind: Issued, Date: "2026-12-13", PartyCountry: "DE", PartyVatNo: "DE123456788",
			ReverseCharge: true, ReverseChargeCode: sale.code, Rows: []Row{row(0, sale.base, "0")},
		})
	}
	f := Compute(docs, Options{})
	if got := fmt.Sprint(f.Recapitulative); got != "[{DE 123456788 0 1302 2} {DE 123456788 1 2102 1} {DE 123456788 2 2202 1} {DE 123456788 3 3303 1}]" {
		t.Fatal(got)
	}
	if f.Rounded.Lines[LineDodZb] != 3403 || f.Rounded.Lines[LinePlnSluzby] != 3303 || f.Rounded.Lines[LineTriDozb] != 2202 {
		t.Fatal(f.Rounded.Lines)
	}
}

func TestRecapitulativeRoundsTheAggregatedAmountUp(t *testing.T) {
	t.Parallel()
	docs := []Document{
		{Kind: Issued, Date: "2025-02-18", ReverseCharge: true, ReverseChargeCode: "3", PartyCountry: "DE", PartyVatNo: "DE123.456,789", Rows: []Row{row(0, "600.15", "0")}},
		{Kind: Issued, Date: "2025-02-18", ReverseCharge: true, ReverseChargeCode: "3", PartyCountry: "DE", PartyVatNo: "DE123456789", Rows: []Row{row(0, "400.15", "0")}},
	}
	x := string(mustEPO(t, EPOOptions{Form: FormRecapitulative, Documents: docs, Period: Period{Year: 2025, Month: 2},
		Taxpayer: testTaxpayer, FiledOn: "2026-12-04"}))
	if !strings.Contains(x, `pln_pocet="2" pln_hodnota="1001"`) {
		t.Fatal(x)
	}
}

func TestRecapitulativeNumbersCustomersByCountryThenVATIDAfterNettingCorrections(t *testing.T) {
	t.Parallel()
	sale := func(country, vatID, base string) Document {
		return Document{Kind: Issued, Date: "2026-12-01", PartyCountry: country, PartyVatNo: vatID,
			ReverseCharge: true, ReverseChargeCode: "3", Rows: []Row{row(0, base, "0")}}
	}
	docs := []Document{
		sale("DE", "DE222222222", "10.40"),
		sale("DE", "DE111111111", "12.20"),
		sale("AT", "ATU12345678", "20.10"),
		sale("DE", "de 222222222", "-12.75"),
	}
	want := []RecapRow{
		{Country: "AT", VatID: "U12345678", Code: SupplyServices, Count: 1, Value: 21},
		{Country: "DE", VatID: "111111111", Code: SupplyServices, Count: 1, Value: 13},
		{Country: "DE", VatID: "222222222", Code: SupplyServices, Count: 2, Value: -2},
	}
	if got := ComputeRecapitulative(docs); !slices.Equal(got, want) {
		t.Fatalf("recapitulative rows %+v, want %+v", got, want)
	}
}

func TestStandaloneCreditPreservesDeclaredAffectedSuppliesAndSignedValue(t *testing.T) {
	t.Parallel()
	credit := Document{Kind: Issued, Number: "C", Date: "2026-11-18", PartyCountry: "DE", PartyVatNo: "DE123456788", ReverseCharge: true, ReverseChargeCode: "0", Rows: []Row{row(0, "-200.00", "0")}, SupplyCount: 3}
	xml := string(mustEPO(t, EPOOptions{Form: FormRecapitulative, Documents: []Document{credit}, Period: Period{Year: 2026, Month: 11}, Taxpayer: testTaxpayer, FiledOn: "2026-12-20"}))
	if !strings.Contains(xml, `k_pln_eu="0" pln_pocet="3" pln_hodnota="-200"`) || strings.Contains(xml, "k_storno=") {
		t.Fatal(xml)
	}
}

func TestRecapitulativeKeepsGroupsBeyondTheTwoDigitRowNumber(t *testing.T) {
	t.Parallel()
	docs := make([]Document, 101)
	for i := range docs {
		docs[i] = Document{Kind: Issued, Date: "2026-03-10", PartyCountry: "DE", PartyVatNo: fmt.Sprintf("DE%d", 100000101-i), ReverseCharge: true, ReverseChargeCode: string(SupplyGoods), Rows: []Row{row(0, "100", "0")}}
	}
	x := string(mustEPO(t, EPOOptions{Form: FormRecapitulative, Taxpayer: testTaxpayer, Period: Period{Year: 2026, Month: 3}, FiledOn: "2026-04-10", Documents: docs}))
	for _, want := range []string{
		`<VetaR c_rad="99" k_stat="DE" c_vat="100000099"`,
		`<VetaR k_stat="DE" c_vat="100000100" k_pln_eu="0" pln_pocet="1" pln_hodnota="100"/>`,
		`<VetaR k_stat="DE" c_vat="100000101" k_pln_eu="0" pln_pocet="1" pln_hodnota="100"/>`,
	} {
		if !strings.Contains(x, want) {
			t.Errorf("missing %s", want)
		}
	}
}
