package vat

import "testing"

func TestControlStatement(t *testing.T) {
	t.Parallel()
	ks := ComputeControlStatement(periodDocuments())
	if len(ks.A4) != 1 || ks.A4[0].Dic != "12345678" || s(ks.A4[0].Bands.B1.Base, ks.A4[0].Bands.B1.VAT) != "10000.00 2100.00" {
		t.Errorf("A.4 %+v", ks.A4)
	}
	if s(ks.A5.B1.Base, ks.A5.B1.VAT) != "21000.00 4410.00" {
		t.Errorf("A.5 %+v", ks.A5)
	}
	if len(ks.A1) != 1 || s(ks.A1[0].Base) != "50000.00" {
		t.Errorf("A.1 %+v", ks.A1)
	}
	if len(ks.A2) != 2 || ks.A2[0].Country != "IE" || ks.A2[0].VatID != "6388047V" || ks.A2[1].Country != "US" || ks.A2[1].VatID != "" {
		t.Errorf("A.2 %+v", ks.A2)
	}
	if s(ks.C["celk_zd_a2"]) != "3441.00" {
		t.Errorf("celk_zd_a2 %s", s(ks.C["celk_zd_a2"]))
	}
	if len(ks.B1) != 1 || ks.B1[0].Number != "PDP-1" || len(ks.B2) != 1 || ks.B2[0].Number != "FV-1" || s(ks.B3.B2.Base, ks.B3.B2.VAT) != "500.00 60.00" {
		t.Errorf("B %+v %+v %+v", ks.B1, ks.B2, ks.B3)
	}
	if s(ks.C["obrat23"], ks.C["obrat5"], ks.C["pln23"], ks.C["pln5"], ks.C["pln_rez_pren"], ks.C["rez_pren23"]) != "31000.00 1000.40 20000.00 500.00 50000.00 10000.00" {
		t.Errorf("C %+v", ks.C)
	}
}

func TestControlStatementAppliesTheLimitToTheAbsoluteCorrectionIncludingVAT(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		base   string
		listed bool
	}{
		{"-9090.90", false},
		{"-9090.91", false},
		{"-9090.92", true},
	} {
		t.Run(tc.base, func(t *testing.T) {
			t.Parallel()
			d := Document{Kind: Issued, Date: "2024-01-05", PartyCountry: "CZ", PartyVatNo: "CZ12345678", Rows: []Row{row(10, tc.base, "-909.09")}}
			e := d
			e.Kind = Received
			ks := ComputeControlStatement([]Document{d, e})
			output, input := ks.A5, ks.B3
			if tc.listed {
				if len(ks.A4) != 1 || len(ks.B2) != 1 || output.Any() || input.Any() {
					t.Fatalf("expected individual corrections: %+v", ks)
				}
				output, input = ks.A4[0].Bands, ks.B2[0].Bands
			} else if len(ks.A4) != 0 || len(ks.B2) != 0 {
				t.Fatalf("expected aggregate corrections: %+v", ks)
			}
			for _, b := range []Bands{output, input} {
				if got := s(b.B3.Base, b.B3.VAT); got != tc.base+" -909.09" {
					t.Errorf("third band: %s", got)
				}
			}
		})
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

func TestControlStatementSkipsExemptSalesAndListsOnlyTaxableBandsOfMixedSales(t *testing.T) {
	t.Parallel()
	exempt := Document{Kind: Issued, Number: "EXEMPT", PartyCountry: "CZ", PartyVatNo: "CZ12345678", Date: "2026-12-01", Rows: []Row{row(0, "12000", "0")}}
	mixed := exempt
	mixed.Number = "MIXED"
	mixed.Rows = []Row{row(0, "9000", "0"), row(21, "1000", "210")}
	k := ComputeControlStatement([]Document{exempt, mixed})
	if len(k.A4) != 1 || k.A4[0].Number != "MIXED" || k.A5.Any() {
		t.Fatalf("unexpected listed and grouped sales: %+v, %+v", k.A4, k.A5)
	}
	b := k.A4[0].Bands.B1
	if got := s(b.Base, b.VAT, k.C[LineObrat23]); got != "1000.00 210.00 1000.00" {
		t.Errorf("taxable base, VAT and control total: %s", got)
	}
}
