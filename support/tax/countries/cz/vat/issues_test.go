package vat

import (
	"fmt"
	"strings"
	"testing"
)

func TestFilingIssuesOfEachDocument(t *testing.T) {
	t.Parallel()
	doc := func(kind Kind, country, vatNo string, reverse bool, code string, rows ...Row) Document {
		return Document{Kind: kind, Number: "D", Date: "2026-11-15", PartyCountry: country, PartyVatNo: vatNo,
			ReverseCharge: reverse, ReverseChargeCode: code, Rows: rows}
	}
	for name, tc := range map[string]struct {
		doc  Document
		want []Issue
	}{
		"domestic sale at 21 %":                     {doc(Issued, "CZ", "CZ12345678", false, "", row(21, "1000", "210")), nil},
		"domestic sale at 19 %":                     {doc(Issued, "CZ", "CZ12345678", false, "", row(19, "1000", "190")), []Issue{IssueUnknownRate}},
		"domestic sale at 25 %":                     {doc(Issued, "CZ", "", false, "", row(25, "1000", "250")), []Issue{IssueUnknownRate}},
		"sale to a German consumer at 19 %":         {doc(Issued, "DE", "", false, "", row(19, "100", "19")), []Issue{IssueUnknownRate}},
		"correction at 10 %":                        {doc(Issued, "CZ", "CZ12345678", false, "", row(10, "-1000", "-100")), []Issue{IssueRateBeforeChange}},
		"domestic purchase at 15 %":                 {doc(Received, "CZ", "CZ12345678", false, "", row(15, "1000", "150")), []Issue{IssueRateBeforeChange}},
		"domestic purchase at 20 %":                 {doc(Received, "CZ", "CZ12345678", false, "", row(20, "1000", "200")), []Issue{IssueUnknownRate}},
		"EU acquisition at 19 %":                    {doc(Received, "DE", "DE123456788", true, "0", row(19, "1000", "190")), []Issue{IssueUnknownRate}},
		"purchase with German VAT":                  {doc(Received, "DE", "DE123456788", false, "", row(19, "100", "19")), nil},
		"domestic purchase without the VAT ID":      {doc(Received, "CZ", "", false, "", row(19, "100", "19")), []Issue{IssueMissingSupplierVATID}},
		"exempt domestic sale":                      {doc(Issued, "CZ", "CZ12345678", false, "", row(0, "12000", "0")), []Issue{IssueExemptSupply}},
		"export":                                    {doc(Issued, "US", "", false, "", row(0, "50000", "0")), []Issue{IssueZeroRatedSupplyAbroad}},
		"customs import":                            {doc(Received, "CN", "", false, "", row(0, "8000", "0")), []Issue{IssueForeignPurchaseWithoutVAT}},
		"EU purchase without VAT or reverse charge": {doc(Received, "AT", "ATU12345678", false, "", row(0, "800", "0")), []Issue{IssueForeignPurchaseWithoutVAT}},
		"EU sale without a supply code":             {doc(Issued, "DE", "DE123456788", true, "", row(0, "1000", "0")), []Issue{IssueEUSupplyCodeMissing}},
		"EU sale of services":                       {doc(Issued, "DE", "DE123456788", true, "3", row(0, "1000", "0")), nil},
		"EU sale of goods at the German rate":       {doc(Issued, "DE", "DE123456788", true, "0", row(19, "1000", "0")), nil},
		"domestic reverse charge":                   {doc(Issued, "CZ", "CZ12345678", true, "", row(21, "1000", "0")), nil},
		"zero-rated row next to a taxed one":        {doc(Issued, "CZ", "CZ12345678", false, "", row(21, "1000", "210"), row(0, "50", "0")), []Issue{IssueExemptSupply}},
		"unknown rate hides the other issues":       {doc(Issued, "CZ", "CZ12345678", false, "", row(19, "1000", "190"), row(0, "50", "0")), []Issue{IssueUnknownRate}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			omitted := false
			for _, issue := range tc.want {
				omitted = omitted || issue.Omits()
			}
			if Omitted(tc.doc) != omitted {
				t.Fatalf("filing exclusion disagrees with reported issues %v", tc.want)
			}
			if got := Issues(tc.doc); fmt.Sprint(got) != fmt.Sprint(tc.want) {
				t.Fatalf("issues %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDocumentsAtAnUnknownRateAreLeftOutOfTheFilings(t *testing.T) {
	t.Parallel()
	docs := []Document{
		{Kind: Issued, ID: 1, Number: "OK", Date: "2026-11-15", PartyCountry: "CZ", PartyVatNo: "CZ12345678", Rows: []Row{row(21, "10000", "2100")}},
		{Kind: Issued, ID: 2, Number: "TYPO", Date: "2026-11-15", PartyCountry: "CZ", PartyVatNo: "CZ12345678", Rows: []Row{row(21, "5000", "1050"), row(25, "20000", "5000")}},
		{Kind: Received, ID: 3, Number: "FOREIGN", Date: "2026-11-15", PartyCountry: "CZ", PartyVatNo: "CZ87654321", Rows: []Row{row(19, "20000", "3800")}},
	}
	f := Compute(docs, Options{})
	if got := fmt.Sprint(f.Rounded.Lines[LineObrat23], f.Rounded.Lines[LineDan23], f.Rounded.Lines[LinePln23], f.Rounded.DanoDa); got != "10000 2100 0 2100" {
		t.Fatalf("return %s", got)
	}
	if len(f.ControlStatement.A4) != 1 || f.ControlStatement.A4[0].Number != "OK" || len(f.ControlStatement.B2) != 0 || f.ControlStatement.B3.Any() {
		t.Fatalf("control statement %+v", f.ControlStatement)
	}
	x := string(mustEPO(t, EPOOptions{Form: FormControlStatement, Documents: docs, Period: Period{Year: 2026, Month: 11}, Taxpayer: testTaxpayer, FiledOn: "2026-12-20"}))
	if strings.Contains(x, "TYPO") || strings.Contains(x, "FOREIGN") {
		t.Fatalf("omitted documents in %s", x)
	}
}

func TestACorrectionAtTheSecondReducedRateKeepsItsBand(t *testing.T) {
	t.Parallel()
	correction := []Document{{Kind: Issued, ID: 1, Number: "OPR-1", Date: "2024-02-05", PartyCountry: "CZ", PartyVatNo: "CZ12345678",
		Rows: []Row{row(10, "-1000.00", "-100.00")}}}
	ks := ComputeControlStatement(correction)
	r := RoundReturn(ComputeReturn(correction, Options{}))
	if got := s(ks.A5.B3.Base, ks.A5.B3.VAT); got != "-1000.00 -100.00" || r.Lines[LineObrat5] != -1000 || r.Lines[LineDan5] != -100 {
		t.Fatalf("KH %s, return %+v", got, r.Lines)
	}
}
