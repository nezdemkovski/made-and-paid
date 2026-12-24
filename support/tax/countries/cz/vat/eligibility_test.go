package vat

import (
	"errors"
	"strings"
	"testing"

	"app/support/tax/country"
)

func TestQuarterlyRecapitulativeCannotIncludeIntraEUGoods(t *testing.T) {
	t.Parallel()
	docs := []Document{{Kind: Issued, Number: "G", Date: "2026-11-18", PartyCountry: "DE", PartyVatNo: "DE123456788", ReverseCharge: true, ReverseChargeCode: "0", Rows: []Row{row(0, "100.00", "0.00")}}}
	opts := EPOOptions{Form: FormRecapitulative, Documents: docs, Period: Period{Year: 2026, Month: 11}, Taxpayer: testTaxpayer, FiledOn: "2027-01-20"}
	if !strings.Contains(string(mustEPO(t, opts)), `k_pln_eu="0"`) {
		t.Fatal("missing monthly goods supply")
	}
	opts.Period = Period{Year: 2026, Quarter: 4}
	requireFilingRestriction(t, opts, MonthlyOnly)
}

func TestIdentifiedPersonCannotFileAControlStatementForEUAcquisitions(t *testing.T) {
	t.Parallel()
	opts := EPOOptions{Form: FormControlStatement, Documents: euAcquisitions(), Period: Period{Year: 2026, Month: 11}, Taxpayer: testTaxpayer, FiledOn: "2026-12-20"}
	if !strings.Contains(string(mustEPO(t, opts)), "<VetaA2") {
		t.Fatal("missing payer acquisition")
	}
	opts.Taxpayer.IdentifiedPerson = true
	requireFilingRestriction(t, opts, PayersOnly)
}

func TestNonCancelledRecapRowRequiresValueEvenWhenCreditOffsetsSupply(t *testing.T) {
	t.Parallel()
	d := Document{Kind: Issued, Number: "G", Date: "2026-11-18", PartyCountry: "DE", PartyVatNo: "DE123456788", ReverseCharge: true, ReverseChargeCode: "0", Rows: []Row{row(0, "100.00", "0.00")}}
	c := d
	c.Number = "C"
	c.Rows = []Row{row(0, "-100.00", "0.00")}
	if warnings := Issues(c); len(warnings) != 1 || warnings[0] != IssueEUCreditReview {
		t.Fatalf("Offsetting EU credit did not warn about count: %v", warnings)
	}
	x := string(mustEPO(t, EPOOptions{Form: FormRecapitulative, Documents: []Document{d, c}, Period: Period{Year: 2026, Month: 11}, Taxpayer: testTaxpayer, FiledOn: "2026-12-20"}))
	if !strings.Contains(x, "<VetaR ") || strings.Contains(x, "k_storno=") || !strings.Contains(x, `pln_hodnota="0"`) {
		t.Fatal(x)
	}
}

func TestControlTotalReconcilesMixedEUAcquisitionWithListedBases(t *testing.T) {
	t.Parallel()
	d := euAcquisitions()[0]
	d.Rows = append(d.Rows, row(0, "2000.00", "0.00"))
	f := Compute([]Document{d}, Options{})
	if len(f.ControlStatement.A2) != 1 {
		t.Fatalf("A.2 rows %+v", f.ControlStatement.A2)
	}
	b := f.ControlStatement.A2[0].Bands
	listed := b.B1.Base.Plus(b.B2.Base).Plus(b.B3.Base)
	if got := s(f.ControlStatement.C[LineCelkZdA2], listed, f.Return[LinePZb23].Plus(f.Return[LinePZb5])); got != "11000.00 11000.00 11000.00" {
		t.Errorf("section C, listed A.2 and return bases %s", got)
	}
}

func requireFilingRestriction(t *testing.T, opts EPOOptions, want country.VATRestriction) {
	t.Helper()
	x, err := EPO(opts)
	var input *country.InputError
	if len(x) != 0 || !errors.As(err, &input) || input.Location != "filing" || input.Value != want {
		t.Fatalf("expected %s and no XML, received %d bytes and %+v", want, len(x), input)
	}
}

func TestQuarterlyServicesAfterAnEarlierGoodsSaleRequireMonthlyStatements(t *testing.T) {
	t.Parallel()
	docs := periodDocuments()
	opts := EPOOptions{Form: FormRecapitulative, Documents: docs, Period: Period{Year: 2026, Quarter: 4}, Taxpayer: testTaxpayer}
	previous := docs[4]
	previous.Date = "2026-07-14"
	opts.EarlierDocuments = []Document{previous}
	if x := string(mustEPO(t, opts)); !strings.Contains(x, `pln_pocet="2" pln_hodnota="25411"`) {
		t.Fatal(x)
	}
	opts.EarlierDocuments[0].ReverseChargeCode = "1"
	requireFilingRestriction(t, opts, MonthlyOnly)
	opts.Period = Period{Year: 2026, Month: 11}
	if x := string(mustEPO(t, opts)); strings.Contains(x, `k_pln_eu="1"`) {
		t.Fatal(x)
	}
}

func TestEUStatementRejectsMissingDetailsWithoutGuessingServices(t *testing.T) {
	t.Parallel()
	d := periodDocuments()[4]
	opts := EPOOptions{Form: FormRecapitulative, Documents: []Document{d}, Period: Period{Year: 2026, Month: 11}, Taxpayer: testTaxpayer}
	mustEPO(t, opts)
	opts.Documents[0].PartyVatNo = ""
	requireFilingRestriction(t, opts, MissingCustomerVAT)
	opts.Documents[0] = d
	opts.Documents[0].ReverseChargeCode = ""
	requireFilingRestriction(t, opts, MissingSupplyCode)
	opts.Form = FormReturn
	requireFilingRestriction(t, opts, MissingSupplyCode)
	if r := ComputeReturn(opts.Documents, Options{}); !r[LinePlnSluzby].IsZero() || !r[LineDodZb].IsZero() || !r[LineTriDozb].IsZero() {
		t.Fatalf("unclassified EU sale assigned a return line: %+v", r)
	}
}

func TestIdentifiedPersonCanReportMonthlyServicesAndTriangulationOnly(t *testing.T) {
	t.Parallel()
	opts := EPOOptions{Form: FormRecapitulative, Documents: []Document{periodDocuments()[4]}, Period: Period{Year: 2026, Month: 11}, Taxpayer: testTaxpayer}
	opts.Taxpayer.IdentifiedPerson = true
	for _, code := range []string{"3", "2"} {
		opts.Documents[0].ReverseChargeCode = code
		if x := string(mustEPO(t, opts)); !strings.Contains(x, `k_pln_eu="`+code+`"`) {
			t.Fatal(x)
		}
	}
	for _, code := range []string{"0", "1"} {
		opts.Documents[0].ReverseChargeCode = code
		requireFilingRestriction(t, opts, IdentifiedGoods)
	}
	opts.Documents[0].ReverseChargeCode = "3"
	opts.Period = Period{Year: 2026, Quarter: 4}
	requireFilingRestriction(t, opts, MonthlyOnly)
	opts.Form = FormReturn
	requireFilingRestriction(t, opts, MonthlyOnly)
}

func TestQuarterlyControlStatementRequiresANaturalPerson(t *testing.T) {
	t.Parallel()
	opts := EPOOptions{Form: FormControlStatement, Documents: euAcquisitions(), Period: Period{Year: 2026, Quarter: 4}, Taxpayer: testTaxpayer}
	requireFilingRestriction(t, opts, MonthlyOnly)
	opts.Taxpayer.Type = NaturalPerson
	opts.Taxpayer.FirstName, opts.Taxpayer.LastName = "Petr", "Novák"
	if x := string(mustEPO(t, opts)); !strings.Contains(x, `ctvrt="4"`) {
		t.Fatal(x)
	}
}

func TestMixedZeroTreatmentsBlockTheReturnAndEUStatementButNotTheControlStatement(t *testing.T) {
	t.Parallel()
	docs := []Document{{Kind: Issued, MixedZeroTreatment: true, PartyCountry: "DE", PartyVatNo: "DE123456788", Rows: []Row{row(0, "2000", "0")}}}
	if warnings := Issues(docs[0]); len(warnings) != 1 || warnings[0] != IssueMixedTreatments {
		t.Fatalf("Expected specific treatment warning: %v", warnings)
	}
	opts := EPOOptions{Taxpayer: testTaxpayer, Documents: docs, Period: Period{Year: 2026, Month: 12}, FiledOn: "2027-01-21"}
	for _, form := range []Form{FormReturn, FormRecapitulative} {
		opts.Form = form
		requireFilingRestriction(t, opts, MixedTreatments)
	}
	opts.Form = FormControlStatement
	mustEPO(t, opts)
	opts.Form = FormRecapitulative
	opts.EarlierDocuments = docs
	opts.Documents = nil
	opts.Period = Period{Year: 2026, Quarter: 4}
	requireFilingRestriction(t, opts, MonthlyOnly)
}
