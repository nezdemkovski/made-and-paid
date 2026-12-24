package vat

import (
	"fmt"
	"strings"
	"testing"

	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

func m(s string) decimal.Money { return decimal.NewMoney(decimal.MustParse(s)) }

func pct(n int64) num.Percentage { return num.MakePercentage(n, 2) }

func row(rate int64, base, vat string) Row { return Row{Rate: pct(rate), Base: m(base), VAT: m(vat)} }

func periodDocuments() []Document {
	seq := 0
	doc := func(f func(*Document)) Document {
		seq++
		d := Document{Kind: Issued, ID: seq, Number: fmt.Sprintf("2026%04d", seq), Date: "2026-11-15",
			PartyName: "Zákazník a.s.", PartyVatNo: "CZ12345678", PartyCountry: "CZ"}
		f(&d)
		return d
	}
	return []Document{
		doc(func(d *Document) { d.Rows = []Row{row(21, "10000", "2100"), row(12, "1000.40", "120.05")} }),
		doc(func(d *Document) { d.Rows = []Row{row(21, "1000", "210")} }),
		doc(func(d *Document) { d.PartyVatNo = ""; d.Rows = []Row{row(21, "20000", "4200")} }),
		doc(func(d *Document) { d.ReverseCharge = true; d.Rows = []Row{row(21, "50000", "0")} }),
		doc(func(d *Document) {
			d.ReverseChargeCode = "3"
			d.PartyCountry, d.PartyVatNo, d.ReverseCharge = "DE", "DE123456789", true
			d.Rows = []Row{row(21, "24410.50", "0")}
		}),
		doc(func(d *Document) {
			d.ReverseChargeCode = "3"
			d.PartyCountry, d.PartyVatNo, d.ReverseCharge = "DE", "DE 123456789", true
			d.Rows = []Row{row(21, "1000", "0")}
		}),
		doc(func(d *Document) {
			d.PartyCountry, d.PartyVatNo, d.ReverseCharge = "US", "", true
			d.Rows = []Row{row(21, "3000", "0")}
		}),
		doc(func(d *Document) {
			d.Kind, d.Number, d.PartyVatNo = Received, "FV-1", "CZ87654321"
			d.Rows = []Row{row(21, "20000", "4200")}
		}),
		doc(func(d *Document) {
			d.Kind, d.Number = Received, "FV-2"
			d.Rows = []Row{row(12, "500", "60")}
		}),
		doc(func(d *Document) {
			d.Kind, d.Number, d.PartyVatNo, d.ReverseCharge = Received, "PDP-1", "CZ11122233", true
			d.Rows = []Row{row(21, "10000", "2100")}
		}),
		doc(func(d *Document) {
			d.Kind, d.Number, d.PartyCountry, d.PartyVatNo, d.ReverseCharge = Received, "EU-1", "IE", "IE6388047V", true
			d.Rows = []Row{row(21, "2441", "512.61")}
		}),
		doc(func(d *Document) {
			d.Kind, d.Number, d.PartyCountry, d.PartyVatNo, d.ReverseCharge = Received, "US-1", "US", "", true
			d.Rows = []Row{row(21, "1000", "210")}
		}),
		doc(func(d *Document) {
			d.Kind, d.PartyCountry = Received, "SK"
			d.Rows = []Row{row(20, "100", "20")}
		}),
	}
}

func s(ms ...decimal.Money) string {
	out := make([]string, len(ms))
	for i, x := range ms {
		out[i] = x.Rescale(2).String()
	}
	return strings.Join(out, " ")
}

func TestComputeListsEachDocumentByBand(t *testing.T) {
	t.Parallel()
	f := Compute([]Document{{Kind: Issued, ID: 7, Date: "2026-11-15", PartyCountry: "DE", Rows: []Row{row(21, "100", "21"), row(0, "50.5", "0")}}}, Options{})
	if len(f.Documents) != 1 || f.Documents[0].Place != EU || s(f.Documents[0].Bands.B1.Base, f.Documents[0].ZeroBase) != "100.00 50.50" {
		t.Fatalf("documents %+v", f.Documents)
	}
	if s(f.Return["pln_ost"]) != "50.50" {
		t.Fatalf("pln_ost %s", s(f.Return["pln_ost"]))
	}
}

func TestAnIdentifiedPersonCannotDeductDomesticPurchases(t *testing.T) {
	t.Parallel()
	docs := []Document{
		{Kind: Received, ID: 1, Number: "Server", Date: "2026-11-02", PartyVatNo: "CZ24680133", PartyCountry: "CZ", Rows: []Row{row(21, "20000", "4200")}},
		{Kind: Received, ID: 2, Number: "Cloud", Date: "2026-11-03", PartyCountry: "IE", PartyVatNo: "IE6388047V", ReverseCharge: true, Rows: []Row{row(21, "100", "21")}},
	}
	if payer := RoundReturn(ComputeReturn(docs, Options{})); payer.OdpZocelk != 4221 || payer.DanoNo != 4200 {
		t.Errorf("payer %+v", payer)
	}
	xml, err := EPO(EPOOptions{Form: FormReturn, Documents: docs, Period: Period{Year: 2026, Month: 11},
		Taxpayer: Taxpayer{Type: NaturalPerson, VatNo: "CZ8001011234", TaxOffice: "451", IdentifiedPerson: true}, FiledOn: "2026-12-20"})
	if err != nil {
		t.Fatal(err)
	}
	if s := string(xml); !strings.Contains(s, `dano_da="21"`) || strings.Contains(s, "odp_tuz23_nar=") || strings.Contains(s, "od_zdp23=") {
		t.Errorf("unexpected deduction in %s", s)
	}
}

func TestAnIdentifiedPersonFilesSelfAssessedVatWithoutDeduction(t *testing.T) {
	t.Parallel()
	acquisition := []Document{{Kind: Received, ID: 1, Number: "N20261212", Date: "2026-12-03", PartyVatNo: "DE123456789",
		PartyCountry: "DE", ReverseCharge: true, Rows: []Row{row(21, "1000", "210")}}}
	payer := RoundReturn(ComputeReturn(acquisition, Options{}))
	identified := RoundReturn(ComputeReturn(acquisition, Options{IdentifiedPerson: true}))
	if payer.Lines[LineDanPsl23E] != 210 || payer.Lines[LineOdZdp23] != 210 || payer.DanoDa != 0 {
		t.Errorf("payer %+v", payer)
	}
	if identified.Lines[LineDanPsl23E] != 210 || identified.Lines[LineOdZdp23] != 0 || identified.Lines[LineNarZdp23] != 0 || identified.DanoDa != 210 {
		t.Errorf("identified person %+v", identified)
	}
	xml, err := EPO(EPOOptions{Form: FormReturn, Documents: acquisition, Period: Period{Year: 2026, Month: 12},
		Taxpayer: Taxpayer{Type: NaturalPerson, VatNo: "CZ8001011234", TaxOffice: "451", IdentifiedPerson: true}, FiledOn: "2027-01-20"})
	if err != nil {
		t.Fatal(err)
	}
	if s := string(xml); !strings.Contains(s, `typ_platce="I"`) || strings.Contains(s, "od_zdp23=") || !strings.Contains(s, `dano_da="210"`) {
		t.Errorf("the identified person's return: %s", s)
	}
}

func TestDomesticPurchasesWithoutSupplierVATIDAreExcludedFromFilings(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		base, tax string
		reverse   bool
	}{
		{"10000", "2100", false},
		{"1000", "210", false},
		{"1000", "210", true},
	} {
		d := Document{Kind: Received, Date: "2026-12-13", PartyCountry: "CZ", PartyVatNo: " ",
			Rows: []Row{row(21, tc.base, tc.tax)}, DeductionPercent: new(60), ReverseCharge: tc.reverse}
		f := Compute([]Document{d}, Options{})
		k := f.ControlStatement
		if f.Rounded.DanZocelk != 0 || f.Rounded.OdpZocelk != 0 || len(k.B1)+len(k.B2) != 0 || k.B3.Any() {
			t.Errorf("unexpected VAT on %+v", tc)
		}
	}
}
