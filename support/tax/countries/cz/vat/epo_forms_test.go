package vat

import (
	"regexp"
	"strings"
	"testing"

	"app/support/tax/country"
)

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

func TestEmptyRoundedSectionsUseTheEPOEmptyFlagEvenAfterActivity(t *testing.T) {
	t.Parallel()
	sale := func(base, tax string) Document {
		return Document{Kind: Issued, Date: "2026-11-07", PartyCountry: "CZ", Rows: []Row{row(21, base, tax)}}
	}
	exempt := func(base string) Document {
		return Document{Kind: Issued, Date: "2026-11-07", PartyCountry: "CZ", ZeroTreatment: country.VATExemptWithoutDeduction, Rows: []Row{row(0, base, "0")}}
	}
	purchase := sale("0.40", "0.08")
	purchase.Kind, purchase.PartyVatNo = Received, "CZ12345678"
	for name, docs := range map[string][]Document{
		"exempt supply and credit": {exempt("23"), exempt("-23")},
		"sub-crown deduction":      {purchase},
		"sub-crown supply":         {sale("0.40", "0.08")},
		"sale and credit":          {sale("23", "4.83"), sale("-23", "-4.83")},
	} {
		opts := EPOOptions{Form: FormReturn, Taxpayer: testTaxpayer, Period: Period{Year: 2026, Month: 11}, FiledOn: "2026-12-12", Documents: docs}
		x := string(mustEPO(t, opts))
		if !strings.Contains(x, `trans="N"`) || !strings.Contains(x, `<Veta1/>`) || !strings.Contains(x, `<Veta4/>`) || strings.Contains(x, `<Veta5`) || !strings.Contains(x, `<Veta6/>`) {
			t.Errorf("%s: %s", name, x)
		}
	}
}

func TestMandatoryDomesticReverseChargeBaseRetainsZero(t *testing.T) {
	t.Parallel()
	d := periodDocuments()[3]
	d.Rows = []Row{row(21, "1000.00", "0.00"), row(21, "-1000.00", "0.00")}
	x := string(mustEPO(t, EPOOptions{Form: FormControlStatement, Taxpayer: testTaxpayer, Documents: []Document{d}, RcCode: "4", Period: Period{Year: 2026, Month: 11}}))
	if !strings.Contains(x, `zakl_dane1="0.00" kod_pred_pl="4"`) {
		t.Fatal(x)
	}
}

func TestReturnAndRecapRejectAmountsThatRoundBeyondFourteenDigits(t *testing.T) {
	t.Parallel()
	for _, form := range []Form{FormReturn, FormRecapitulative} {
		sale := periodDocuments()[0]
		if form == FormRecapitulative {
			sale = periodDocuments()[4]
		}
		sale.Rows = []Row{row(21, "99999999999999.00", "0.00")}
		opts := EPOOptions{Form: form, Taxpayer: testTaxpayer, Documents: []Document{sale}, Period: Period{Year: 2026, Month: 11}}
		if x := string(mustEPO(t, opts)); !strings.Contains(x, `="99999999999999"`) {
			t.Fatal(x)
		}
		sale.Rows[0] = row(21, "99999999999999.50", "0.00")
		x, err := EPO(opts)
		if len(x) != 0 || err == nil || err.Error() != "country: filing.amount: The VAT amount exceeds the 14-digit limit." {
			t.Errorf("%s returned %d bytes and %v", form, len(x), err)
		}
	}
}

func TestReturnRejectsOversizedTotalEvenIfIndividualBandsFit(t *testing.T) {
	t.Parallel()
	docs := []Document{
		{Kind: Issued},
		{Kind: Received, PartyCountry: "DE", ReverseCharge: true, ReverseChargeCode: "0"},
		{Kind: Received, PartyCountry: "DE", ReverseCharge: true, ReverseChargeCode: "3"},
		{Kind: Received, PartyCountry: "CZ", PartyVatNo: "CZ12345678", ReverseCharge: true},
		{Kind: Received, PartyCountry: "US", ReverseCharge: true},
	}
	for i := range docs {
		docs[i].Date = "2026-11-18"
		docs[i].DeductionPercent = new(0)
		docs[i].Rows = []Row{row(21, "96000000000000.00", "20160000000000.00")}
	}
	x, err := EPO(EPOOptions{Form: FormReturn, Taxpayer: testTaxpayer, Documents: docs, Period: Period{Year: 2026, Month: 11}})
	if len(x) != 0 || err == nil || err.Error() != "country: filing.amount: The VAT amount exceeds the 14-digit limit." {
		t.Fatalf("returned %d bytes and %v", len(x), err)
	}
}

func TestEmptyReturnPreservesAnExplicitZeroSettlementWithoutSignallingAmounts(t *testing.T) {
	t.Parallel()
	opts := EPOOptions{Form: FormReturn, Taxpayer: testTaxpayer, Period: Period{Year: 2026, Month: 12}, FiledOn: "2027-01-21", Settlement: &country.VATSettlement{}}
	x := string(mustEPO(t, opts))
	if !strings.Contains(x, `trans="N"`) || !strings.Contains(x, `<Veta5 koef_p20_vypor="0"/>`) {
		t.Fatal(x)
	}
}
