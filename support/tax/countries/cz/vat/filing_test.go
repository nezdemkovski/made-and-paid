package vat

import (
	"strings"
	"testing"
)

func TestReturnCombinesBothReducedBands(t *testing.T) {
	t.Parallel()
	purchase := Document{Kind: Received, Date: "2023-12-31", PartyCountry: "CZ", PartyVatNo: "CZ12345678", ReverseCharge: true, DeductionPercent: new(50),
		Rows: []Row{row(15, "100.00", "15.00"), row(10, "200.00", "20.00")}}
	control := ComputeControlStatement([]Document{purchase})
	if len(control.B1) != 1 {
		t.Fatalf("expected one reverse-charge purchase, got %+v", control.B1)
	}
	bands := control.B1[0].Bands
	if got := s(bands.B2.Base, bands.B2.VAT, bands.B3.Base, bands.B3.VAT); got != "100.00 15.00 200.00 20.00" {
		t.Fatal(got)
	}
	r := ComputeReturn([]Document{purchase}, Options{})
	if got := s(r[LineRezPren5], r[LineDanRpren5], r[LineNarZdp5], r[LineOdZdp5]); got != "300.00 35.00 150.00 17.50" {
		t.Fatalf("purchases and partial deduction: %s", got)
	}
}

func TestSmallTaxableSupplyKeepsItsBase(t *testing.T) {
	t.Parallel()
	opts := EPOOptions{Form: FormControlStatement, Taxpayer: testTaxpayer, Period: Period{Year: 2026, Month: 11}, FiledOn: "2026-12-12",
		Documents: []Document{{Kind: Issued, Date: "2026-11-07", PartyCountry: "CZ", Rows: []Row{row(21, "0.01", "0.00")}}}}
	if x := string(mustEPO(t, opts)); !strings.Contains(x, `<VetaA5 zakl_dane1="0.01"/>`) {
		t.Fatal(x)
	}
}

func TestReturnWithoutSupplies(t *testing.T) {
	t.Parallel()
	opts := EPOOptions{Form: FormReturn, Taxpayer: testTaxpayer, Period: Period{Year: 2026, Month: 11}, FiledOn: "2026-12-12"}
	if x := string(mustEPO(t, opts)); !strings.Contains(x, `trans="N"`) {
		t.Fatal(x)
	}
}

func TestFilingPhoneAtLengthLimit(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ phone, want string }{
		{"+420 777123456", "+420 777123456"},
		{"+421 123 456 7890", "+4211234567890"},
	} {
		tax := testTaxpayer
		tax.Phone = tc.phone
		x := string(mustEPO(t, EPOOptions{Form: FormReturn, Taxpayer: tax, Period: Period{Year: 2026, Month: 11}, FiledOn: "2026-12-12"}))
		if !strings.Contains(x, `c_telef="`+tc.want+`"`) {
			t.Errorf("phone %q: %s", tc.phone, x)
		}
	}
}

func TestOptionalFilingAttributes(t *testing.T) {
	t.Parallel()
	type rowNumber int
	var absent *string
	number := "A&B"
	got := el("VetaA4", attr{"c_radku", rowNumber(12)}, attr{"c_evid_dd", &number}, attr{"dic_odb", absent}, attr{"zakl_dane1", rowNumber(0)})
	if got != `<VetaA4 c_radku="12" c_evid_dd="A&amp;B"/>` {
		t.Fatal(got)
	}
}

func TestDomesticPurchaseCombinesHistoricalReducedBands(t *testing.T) {
	t.Parallel()
	purchase := Document{Kind: Received, Date: "2023-12-31", PartyCountry: "CZ", PartyVatNo: "CZ12345678", Rows: []Row{row(15, "100.00", "15.00"), row(10, "200.00", "20.00")}}
	r := ComputeReturn([]Document{purchase}, Options{})
	if got := s(r[LinePln5], r[LineOdpTuz5Nar]); got != "300.00 35.00" {
		t.Errorf("combined base and deductible VAT %s", got)
	}
}

func TestFullPurchaseDeductionIsNotProportional(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		percent      int
		proportional bool
		amounts      string
	}{{100, false, "10000.00 2100.00"}, {99, true, "9900.00 2079.00"}} {
		purchase := Document{Kind: Received, Date: "2026-03-01", PartyCountry: "CZ", PartyVatNo: "CZ12345678", DeductionPercent: &tc.percent, Rows: []Row{row(21, "10000.00", "2100.00")}}
		entries := ComputeControlStatement([]Document{purchase}).B2
		if len(entries) != 1 || entries[0].Proportional != tc.proportional {
			t.Fatalf("deduction %d%%: %+v", tc.percent, entries)
		}
		band := entries[0].Bands.B1
		if got := s(band.Base, band.VAT); got != tc.amounts {
			t.Errorf("deduction %d%%: got %s, want %s", tc.percent, got, tc.amounts)
		}
	}
}
