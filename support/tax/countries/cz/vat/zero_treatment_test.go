package vat

import (
	"strings"
	"testing"

	"app/support/tax/country"
)

func TestExplicitZeroRateRoutesOnlyItsOwnBaseAndControlsEUFrequency(t *testing.T) {
	t.Parallel()
	d := Document{Kind: Issued, Number: "Z", Date: "2026-11-18", PartyCountry: "DE", PartyVatNo: "DE123456788", ZeroTreatment: country.VATIntraCommunity, Rows: []Row{row(0, "1500.40", "0"), row(21, "200", "42")}}
	opts := EPOOptions{Form: FormReturn, Taxpayer: testTaxpayer, Period: Period{Year: 2026, Month: 11}, FiledOn: "2026-12-20"}
	for _, tc := range []struct {
		treatment     country.VATTreatment
		partner, attr string
	}{
		{country.VATIntraCommunity, "DE", `dod_zb="1500"`},
		{country.VATExport, "US", `pln_vyvoz="1500"`},
		{country.VATExemptWithoutDeduction, "CZ", `<Veta5 plnosv_kf="1500"`},
	} {
		sale := d
		sale.ZeroTreatment = tc.treatment
		sale.PartyCountry = tc.partner
		opts.Documents = []Document{sale}
		xml := string(mustEPO(t, opts))
		if !strings.Contains(xml, tc.attr) || !strings.Contains(xml, `obrat23="200" dan23="42"`) || strings.Contains(xml, "pln_ost=") || len(Issues(sale)) > 0 {
			t.Errorf("%s: %s", tc.partner, xml)
		}
	}
	opts.Documents = []Document{d}
	opts.Form = FormRecapitulative
	xml := string(mustEPO(t, opts))
	if !strings.Contains(xml, `k_pln_eu="0" pln_pocet="1" pln_hodnota="1501"`) {
		t.Fatalf("recapitulative %s", xml)
	}
	opts.Period = Period{Year: 2026, Quarter: 4}
	requireFilingRestriction(t, opts, MonthlyOnly)
	d.PartyVatNo = ""
	if classifiedZeroLine(d) != "" {
		t.Error("missing VAT number qualified for intra-Community treatment")
	}
	d.ZeroTreatment = country.VATExport
	if classifiedZeroLine(d) != "" {
		t.Error("EU client automatically treated as third-country export")
	}
}

func TestDomesticReverseChargeGroupsBasesByCodeAndKeepsTheInvoiceNumber(t *testing.T) {
	t.Parallel()
	sale := Document{Kind: Issued, Number: "A1", Date: "2026-11-18", PartyCountry: "DE", PartyVatNo: "CZ25596641", DomesticRC: true, ReverseCharge: true, Rows: []Row{row(0, "1500", "0")}, CodeBases: []country.VATCodeBase{{Code: "5", Base: row(0, "650", "0").Base}, {Code: "4", Base: row(0, "500", "0").Base}, {Code: "5", Base: row(0, "350", "0").Base}}}
	result := Compute([]Document{sale}, Options{})
	a := result.ControlStatement.A1
	if len(a) != 2 || a[0].ReverseChargeCode != "5" || a[1].ReverseChargeCode != "4" || a[0].Number != "A1" || a[1].Number != "A1" || s(a[0].Base, a[1].Base, result.Return[LinePlnRezPren]) != "1000.00 500.00 1500.00" || len(result.Recapitulative) > 0 {
		t.Fatal(result)
	}
}

func TestForeignSpecialServiceRetainsSupplierInA2AndUsesLines12And13(t *testing.T) {
	t.Parallel()
	if !SpecialServiceAllowed("DE", "3", "2026-11-18") || SpecialServiceAllowed("CZ", "", "2026-11-18") || SpecialServiceAllowed("DE", "0", "2026-11-18") {
		t.Fatal("special service eligibility")
	}
	d := Document{Kind: Received, Number: "A2", Date: "2026-11-18", PartyCountry: "DE", PartyVatNo: "DE123456788", SpecialService: true, ReverseCharge: true, Rows: []Row{row(21, "4000", "840"), row(12, "200", "24")}}
	result := Compute([]Document{d}, Options{})
	r := result.Return
	if s(r[LinePSl23Z], r[LinePSl5Z], r[LineDanPsl23Z], r[LineDanPsl5Z], r[LinePSl23E], r[LineOdZdp23], r[LineOdZdp5]) != "4000.00 200.00 840.00 24.00 0.00 840.00 24.00" || len(result.ControlStatement.A2) != 1 || result.ControlStatement.A2[0].Country != "DE" {
		t.Fatal(result)
	}
}

func TestRecapitulativeCountsDeclaredSuppliesAndRejectsGroupOverflow(t *testing.T) {
	t.Parallel()
	d := Document{Kind: Issued, Number: "Services", Date: "2026-11-18", PartyCountry: "DE", PartyVatNo: "DE123456788", ReverseCharge: true, ReverseChargeCode: "3", Rows: []Row{row(0, "4000", "0")}, SupplyCount: 5}
	correction := d
	correction.SupplyCount = 1
	correction.Rows = []Row{row(0, "-200", "0")}
	opts := EPOOptions{Form: FormRecapitulative, Taxpayer: testTaxpayer, Documents: []Document{d, correction}, Period: Period{Year: 2026, Month: 11}, FiledOn: "2026-12-20"}
	if xml := string(mustEPO(t, opts)); !strings.Contains(xml, `pln_pocet="6" pln_hodnota="3800"`) {
		t.Fatal(xml)
	}
	opts.Documents[0].SupplyCount = 999999
	if xml, err := EPO(opts); err == nil || err.Error() != "country: filing: The number of supplies exceeds the 6-digit limit." || xml != nil {
		t.Fatalf("%s %v", xml, err)
	}
}

func TestPurchaseControlStatementKeepsFullVATByCodeAndRateBeforeBusinessShare(t *testing.T) {
	t.Parallel()
	standard, reduced, other := row(21, "100", "21"), row(12, "500", "60"), row(21, "1000", "210")
	d := Document{Kind: Received, Number: "WORK", Date: "2026-11-18", PartyCountry: "CZ", PartyVatNo: "CZ25596641", ReverseCharge: true, DeductionPercent: new(50), Rows: []Row{standard, reduced, other}}
	for i, r := range d.Rows {
		code := "4"
		if i == 2 {
			code = "5"
		}
		d.CodeBases = append(d.CodeBases, country.VATCodeBase{Code: code, Rate: r.Rate, Base: r.Base, VAT: r.VAT})
	}
	f := Compute([]Document{d}, Options{})
	b := f.ControlStatement.B1
	if len(b) != 2 || b[0].ReverseChargeCode != "4" || b[1].ReverseChargeCode != "5" || b[0].Number != "WORK" || b[1].Number != "WORK" {
		t.Fatal(b)
	}
	if got := s(b[0].Bands.B1.Base, b[0].Bands.B1.VAT, b[0].Bands.B2.Base, b[0].Bands.B2.VAT, b[1].Bands.B1.Base, b[1].Bands.B1.VAT, f.Return[LineOdZdp23], f.Return[LineOdZdp5]); got != "100.00 21.00 500.00 60.00 1000.00 210.00 115.50 30.00" {
		t.Fatal(got)
	}
}

func TestNorthernIrishGoodsUseXIWhileServicesAndGBRemainOutsideEU(t *testing.T) {
	t.Parallel()
	goods := Document{Kind: Issued, Date: "2026-04-04", PartyCountry: "GB", PartyVatNo: "XI123456789", ZeroTreatment: country.VATIntraCommunity, Rows: []Row{row(0, "500", "0")}}
	service := goods
	service.ReverseCharge = true
	service.ReverseChargeCode = string(SupplyServices)
	service.ZeroTreatment = ""
	uk := goods
	uk.PartyVatNo = "GB123456789"
	uk.ZeroTreatment = country.VATExport
	purchase := goods
	purchase.Kind = Received
	purchase.ReverseCharge = true
	purchase.ZeroTreatment = ""
	purchase.ReverseChargeCode = string(SupplyGoods)
	purchase.Rows = []Row{row(21, "1000", "210")}
	f := Compute([]Document{goods, service, uk, purchase}, Options{})
	if f.Rounded.Lines[LineDodZb] != 500 || f.Rounded.Lines[LinePlnVyvoz] != 500 || f.Rounded.Lines[LinePlnOst] != 500 || f.Rounded.Lines[LinePZb23] != 1000 || len(f.Recapitulative) != 1 || f.Recapitulative[0].Country != "XI" || f.Recapitulative[0].Value != 500 {
		t.Fatal(f.Rounded.Lines, f.Recapitulative)
	}
}

func TestMixedZeroLinesReconcileBeforeSplittingExemptAndEUAmounts(t *testing.T) {
	t.Parallel()
	d := Document{Kind: Issued, Number: "Mixed", Date: "2026-03-15", PartyCountry: "DE", PartyVatNo: "DE123456788", MixedZeroTreatment: true, Rows: []Row{row(0, "0", "0")}}
	goods := ZeroLine{Treatment: country.VATIntraCommunity, Base: new(m("500.15"))}
	exempt := ZeroLine{Treatment: country.VATExemptWithoutDeduction, Base: new(m("-500.15"))}
	split := AllocateZeroLines(d, []ZeroLine{goods, exempt})
	f := Compute([]Document{split}, Options{})
	if split.MixedZeroTreatment || s(f.Return[LineDodZb], f.Return[LinePlnosvKf]) != "500.15 -500.15" || len(f.Recapitulative) != 1 || f.Recapitulative[0].Value != 501 {
		t.Fatalf("return %+v EU %+v", f.Return, f.Recapitulative)
	}
	for _, lines := range [][]ZeroLine{
		{goods, {}}, {goods, {Base: exempt.Base}}, {goods, {Treatment: country.VATExport, Base: exempt.Base}}, {goods}, {exempt}, {{Treatment: country.VATExport, Base: goods.Base}, exempt},
	} {
		if !AllocateZeroLines(d, lines).MixedZeroTreatment {
			t.Errorf("accepted unreconciled lines %+v", lines)
		}
	}
}
