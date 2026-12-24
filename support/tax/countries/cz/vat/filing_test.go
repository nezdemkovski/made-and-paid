package vat

import "testing"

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

func TestReducedBandsRoundEachDeductionBeforeCombiningOnTheReturn(t *testing.T) {
	t.Parallel()
	purchase := Document{Kind: Received, Date: "2023-12-31", PartyCountry: "CZ", PartyVatNo: "CZ12345678", DeductionPercent: new(50),
		Rows: []Row{row(15, "100.05", "15.01"), row(10, "100.05", "10.01")}}
	f := Compute([]Document{purchase}, Options{})
	b := f.ControlStatement.B3
	if got := s(b.B2.Base, b.B2.VAT, b.B3.Base, b.B3.VAT); got != "50.03 7.51 50.03 5.01" {
		t.Fatalf("separate control statement bands: %s", got)
	}
	if got := s(f.Return[LinePln5], f.Return[LineOdpTuz5Nar], f.ControlStatement.C[LinePln5]); got != "100.06 12.52 100.06" {
		t.Fatalf("combined return and control statement base: %s", got)
	}
}
