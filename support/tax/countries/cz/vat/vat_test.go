package vat

import (
	"errors"
	"fmt"
	"regexp"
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

var testTaxpayer = Taxpayer{VatNo: "CZ87654321", Type: "P", Name: "Plátce DPH s.r.o.", Street: "Dlouhá 12/3",
	City: "Praha", Zip: "110 00", Email: "ucetni@example.cz", TaxOffice: "451", TaxOfficeBranch: "2001", ActivityCode: "620000"}

func s(ms ...decimal.Money) string {
	out := make([]string, len(ms))
	for i, x := range ms {
		out[i] = x.Rescale(2).String()
	}
	return strings.Join(out, " ")
}

func TestRateBandOnTheDocumentsDate(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		rate   num.Percentage
		date   string
		band   RateBand
		status RateStatus
	}{
		{pct(21), "2026-11-15", 1, RateValid}, {pct(12), "2026-11-15", 2, RateValid}, {pct(21), "2027-01-15", 1, RateValid},
		{pct(15), "2026-11-15", 2, RateBeforeChange}, {pct(10), "2026-11-15", 3, RateBeforeChange},
		{pct(15), "2024-01-01", 2, RateBeforeChange}, {pct(10), "2024-03-10", 3, RateBeforeChange}, {pct(15), "2025-06-01", 2, RateBeforeChange},
		{pct(15), "2023-12-31", 2, RateValid}, {pct(10), "2023-12-31", 3, RateValid},
		{pct(21), "2016-05-01", 1, RateValid}, {pct(15), "2016-05-01", 2, RateValid}, {pct(10), "2016-05-01", 3, RateValid},
		{pct(20), "2012-05-01", 1, RateValid}, {pct(14), "2012-05-01", 2, RateValid}, {pct(10), "2011-05-01", 2, RateValid},
		{pct(0), "2026-11-15", 0, RateValid},
		{num.MakePercentage(125, 3), "2026-11-15", 0, RateUnknown}, {num.MakePercentage(215, 3), "2026-11-15", 0, RateUnknown},
		{pct(19), "2026-11-15", 0, RateUnknown}, {pct(20), "2023-05-01", 0, RateUnknown}, {pct(25), "2026-11-15", 0, RateUnknown},
		{pct(12), "2023-12-31", 0, RateUnknown}, {pct(21), "2012-05-01", 0, RateUnknown}, {pct(14), "2026-11-15", 0, RateUnknown},
	} {
		t.Run(tc.rate.String()+"/"+tc.date, func(t *testing.T) {
			t.Parallel()
			if band, status := classifyRate(tc.rate, dateOf(Document{Date: tc.date})); band != tc.band || status != tc.status {
				t.Fatalf("band %d status %d, want %d %d", band, status, tc.band, tc.status)
			}
		})
	}
}

func TestPlaceOfThePartyOnTheDocumentsDate(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		country, date string
		want          Place
	}{
		{"CZ", "2026-11-15", Domestic}, {"", "2026-11-15", Domestic}, {"de", "2026-11-15", EU},
		{"GR", "2026-11-15", EU}, {"EL", "2026-11-15", EU}, {"GB", "2020-01-31", EU}, {"GB", "2020-02-01", Foreign},
		{"HR", "2012-12-31", Foreign}, {"US", "2026-11-15", Foreign},
	} {
		t.Run(tc.country+"/"+tc.date, func(t *testing.T) {
			t.Parallel()
			if got := placeOf(Document{PartyCountry: tc.country, Date: tc.date}); got != tc.want {
				t.Fatalf("place %s, want %s", got, tc.want)
			}
		})
	}
}

func TestSplitVatNo(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ vatNo, country, wantCountry, wantNumber string }{
		{"DE 123456789", "DE", "DE", "123456789"},
		{"GR123", "GR", "EL", "123"},
		{"EL123", "GR", "EL", "123"},
		{"123456", "AT", "AT", "123456"},
		{"123456", "", "CZ", "123456"},
	} {
		t.Run(tc.vatNo+"/"+tc.country, func(t *testing.T) {
			t.Parallel()
			country, number := splitVatNo(Document{PartyVatNo: tc.vatNo, PartyCountry: tc.country})
			if country != tc.wantCountry || number != tc.wantNumber {
				t.Fatalf("%s %s", country, number)
			}
		})
	}
}

func TestCrownsRoundHalfAwayFromZero(t *testing.T) {
	t.Parallel()
	lines := RoundReturn(Return{LineDan23: m("1.5"), LineDan5: m("2.49"), LineOdZdp5: m("-1.5")}).Lines
	if got := fmt.Sprint(lines[LineDan23], lines[LineDan5], lines[LineOdZdp5]); got != "2 2 -2" {
		t.Fatalf("crowns %s", got)
	}
}

func TestSplitStreet(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ street, name, number, orientation string }{
		{"Dlouhá 12/3", "Dlouhá", "12", "3"},
		{"Náměstí", "Náměstí", "", ""},
	} {
		t.Run(tc.street, func(t *testing.T) {
			t.Parallel()
			if n, p, o := splitStreet(tc.street); n != tc.name || p != tc.number || o != tc.orientation {
				t.Fatalf("street %s %s %s", n, p, o)
			}
		})
	}
}

func TestReturn(t *testing.T) {
	t.Parallel()
	r := ComputeReturn(periodDocuments(), Options{})
	for keys, want := range map[string]string{
		"obrat23 dan23 obrat5 dan5":             "31000.00 6510.00 1000.40 120.05",
		"pln_rez_pren pln_sluzby pln_ost":       "50000.00 25410.50 3000.00",
		"rez_pren23 dan_rpren23":                "10000.00 2100.00",
		"p_sl23_e dan_psl23_e":                  "2441.00 512.61",
		"p_sl23_z dan_psl23_z":                  "1000.00 210.00",
		"nar_zdp23 od_zdp23":                    "13441.00 2822.61",
		"pln23 odp_tuz23_nar pln5 odp_tuz5_nar": "20000.00 4200.00 500.00 60.00",
	} {
		t.Run(keys, func(t *testing.T) {
			t.Parallel()
			var got []decimal.Money
			for _, k := range strings.Fields(keys) {
				got = append(got, r[Line(k)])
			}
			if s(got...) != want {
				t.Fatalf("%s, want %s", s(got...), want)
			}
		})
	}
}

func TestRoundReturn(t *testing.T) {
	t.Parallel()
	rr := RoundReturn(ComputeReturn(periodDocuments(), Options{}))
	if rr.Lines["dan_psl23_e"] != 513 || rr.DanZocelk != 9453 || rr.OdpZocelk != 7083 || rr.DanoDa != 2370 || rr.DanoNo != 0 {
		t.Fatalf("rounded %+v", rr)
	}
}

func TestRoundReturnWithAnExcessDeduction(t *testing.T) {
	t.Parallel()
	excess := RoundReturn(ComputeReturn([]Document{{Kind: Received, ID: 1, Number: "1", Date: "2026-11-15",
		PartyVatNo: "CZ12345678", PartyCountry: "CZ", Rows: []Row{row(21, "1000", "210")}}}, Options{}))
	if excess.DanoDa != 0 || excess.DanoNo != 210 {
		t.Fatalf("excess %+v", excess)
	}
}

func TestReturnXML(t *testing.T) {
	t.Parallel()
	x := string(mustEPO(t, EPOOptions{Form: FormReturn, Documents: periodDocuments(), Period: Period{Year: 2026, Month: 11},
		Taxpayer: testTaxpayer, FiledOn: "2026-12-20"}))
	for _, want := range []string{
		"<Pisemnost",
		`<VetaD dokument="DP3" k_uladis="DPH" dapdph_forma="B" typ_platce="P" trans="A" rok="2026" mesic="11" d_poddp="20.12.2026" c_okec="620000"/>`,
		`<VetaP c_ufo="451" c_pracufo="2001" dic="87654321" typ_ds="P" zkrobchjm="Plátce DPH s.r.o." ulice="Dlouhá" c_pop="12" c_orient="3" naz_obce="Praha" psc="11000"`,
		`<Veta1 obrat23="31000" dan23="6510" obrat5="1000" dan5="120"`,
		`<Veta2 pln_sluzby="25411" pln_rez_pren="50000" pln_ost="3000"/>`,
		`<Veta6 dan_zocelk="9453" odp_zocelk="7083" dano_da="2370"/>`,
	} {
		if !strings.Contains(x, want) {
			t.Errorf("missing %s", want)
		}
	}
	q := string(mustEPO(t, EPOOptions{Form: FormReturn, Documents: periodDocuments(), Period: Period{Year: 2026, Quarter: 4},
		Taxpayer: testTaxpayer, FiledOn: "2027-01-20"}))
	if !strings.Contains(q, `rok="2026" ctvrt="4"`) {
		t.Error("quarter")
	}
}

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

func TestControlStatementXML(t *testing.T) {
	t.Parallel()
	taxpayer := testTaxpayer
	taxpayer.Phone = "+420 777 123 456"
	x := string(mustEPO(t, EPOOptions{Form: FormControlStatement, Documents: periodDocuments(), Period: Period{Year: 2026, Month: 11},
		Taxpayer: taxpayer, FiledOn: "2026-12-20", RcCode: "4"}))
	for _, want := range []string{
		`c_telef="+420777123456"`,
		`<VetaD dokument="KH1" k_uladis="DPH" khdph_forma="B" rok="2026" mesic="11"`,
		`<VetaA1 c_radku="1" dic_odb="12345678"`,
		`zakl_dane1="50000.00" kod_pred_pl="4"/>`,
		`<VetaA5 zakl_dane1="21000.00" dan1="4410.00"/>`,
		`<VetaB2 c_radku="1" dic_dod="87654321" c_evid_dd="FV-1"`,
		`<VetaB3 zakl_dane2="500.00" dan2="60.00"/>`,
		`<VetaC obrat23="31000.00" obrat5="1000.40" pln23="20000.00"`,
	} {
		if !strings.Contains(x, want) {
			t.Errorf("missing %s", want)
		}
	}
	a4 := regexp.MustCompile(`<VetaA4 c_radku="1" dic_odb="12345678" c_evid_dd="\d+" dppd="15.11.2026" zakl_dane1="10000.00" dan1="2100.00" zakl_dane2="1000.40" dan2="120.05" kod_rezim_pl="0" zdph_44="N"/>`)
	if !a4.MatchString(x) {
		t.Errorf("A.4 line in %s", x)
	}
}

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
		{Kind: Issued, Date: "2025-02-18", ReverseCharge: true, PartyCountry: "DE", PartyVatNo: "DE123456789", Rows: []Row{row(0, "600.15", "0")}},
		{Kind: Issued, Date: "2025-02-18", ReverseCharge: true, PartyCountry: "DE", PartyVatNo: "DE123456789", Rows: []Row{row(0, "400.15", "0")}},
	}
	x := string(mustEPO(t, EPOOptions{Form: FormRecapitulative, Documents: docs, Period: Period{Year: 2025, Month: 2},
		Taxpayer: testTaxpayer, FiledOn: "2026-12-04"}))
	if !strings.Contains(x, `pln_pocet="2" pln_hodnota="1001"`) {
		t.Fatal(x)
	}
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

func TestEPORefusesAnUnknownForm(t *testing.T) {
	t.Parallel()
	if _, err := EPO(EPOOptions{Form: "DPHXX"}); !errors.Is(err, ErrUnknownForm) {
		t.Fatalf("err %v", err)
	}
}

func mustEPO(t *testing.T, opts EPOOptions) []byte {
	t.Helper()
	x, err := EPO(opts)
	if err != nil {
		t.Fatal(err)
	}
	return x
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

func TestFilingContactFieldsFollowTheForm(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		form             Form
		phone, wantPhone string
		wantEmail        bool
	}{
		{FormReturn, "+420 777 123 456", "+420777123456", true},
		{FormReturn, "+420 123 456 789 012", "", true},
		{FormReturn, "123456789", "123456789", true},
		{FormControlStatement, "+420 777 123 456", "+420777123456", true},
		{FormRecapitulative, "123456789", "", false},
	} {
		t.Run(string(tc.form)+"/"+tc.phone, func(t *testing.T) {
			t.Parallel()
			taxpayer := testTaxpayer
			taxpayer.Phone = tc.phone
			x := string(mustEPO(t, EPOOptions{Form: tc.form, Taxpayer: taxpayer, Documents: periodDocuments(), Period: Period{Year: 2026, Month: 11}, FiledOn: "2026-12-12"}))
			if strings.Contains(x, " c_telef=") != (tc.wantPhone != "") || tc.wantPhone != "" && !strings.Contains(x, `c_telef="`+tc.wantPhone+`"`) || strings.Contains(x, " email=") != tc.wantEmail {
				t.Errorf("unexpected contact fields in %s", x)
			}
		})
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
