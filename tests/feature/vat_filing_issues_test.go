package feature_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
)

func TestVatPeriodsFlagDocumentsTheFilingsDoNotModel(t *testing.T) {
	for _, tc := range []struct {
		name      string
		create    func(t *testing.T, client *laraveltest.Client) string
		issue     string
		kind      string
		omitted   bool
		returnXML []string
		absent    []string
	}{
		{
			name: "export of goods", issue: "zero_rated_supply_abroad", kind: "issued",
			create: func(t *testing.T, client *laraveltest.Client) string {
				buyer := addContact(t, client, map[string]any{"name": "US Buyer Inc.", "country": "US"})
				return *sell(t, client, buyer.ID, "2026-12-13", "50000", nil).Number
			},
			returnXML: []string{`pln_ost="50000"`},
		},
		{
			name: "exempt domestic supply", issue: "exempt_supply", kind: "issued",
			create: func(t *testing.T, client *laraveltest.Client) string {
				return *sell(t, client, asseco(t, client).ID, "2026-12-13", "12000", nil).Number
			},
			absent: []string{"obrat23=", "pln_ost=", "odp_tuz23_nar="},
		},
		{
			name: "customs import", issue: "foreign_purchase_without_vat", kind: "received",
			create: func(t *testing.T, client *laraveltest.Client) string {
				supplier := addContact(t, client, map[string]any{"name": "Shenzhen Parts Ltd.", "country": "CN"})
				record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-12-13", "original_number": "CN-IMPORT", "lines": []any{line("Parts", "1", "8000", "0")}}))
				return "CN-IMPORT"
			},
			absent: []string{"pln23=", "nar_zdp23=", "odp_sum_nar="},
		},
		{
			name: "EU sale without a supply code", issue: "eu_supply_code_missing", kind: "issued",
			create: func(t *testing.T, client *laraveltest.Client) string {
				buyer := addContact(t, client, map[string]any{"name": "D GmbH", "country": "DE", "vat_no": "DE123456788"})
				return *sell(t, client, buyer.ID, "2026-12-13", "4000", map[string]any{"transferred_tax_liability": true}).Number
			},
		},
		{
			name: "rate valid until 2023", issue: "rate_before_change", kind: "issued",
			create: func(t *testing.T, client *laraveltest.Client) string {
				return *sell(t, client, asseco(t, client).ID, "2026-12-13", "1000", map[string]any{"lines": []any{line("Correction", "1", "1000", "15")}}).Number
			},
			returnXML: []string{`obrat5="1000" dan5="150"`},
		},
		{
			name: "rate that is not Czech", issue: "unknown_rate", kind: "issued", omitted: true,
			create: func(t *testing.T, client *laraveltest.Client) string {
				return *sell(t, client, asseco(t, client).ID, "2026-12-13", "1000", map[string]any{"lines": []any{line("Typo", "1", "1000", "19")}}).Number
			},
			absent: []string{"obrat23=", "dan23=", "obrat5="},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := ownerClient(t)
			client.TravelTo(day(t, "2026-12-13"))
			becomeVatPayer(t, client)
			setFilingTaxOffice(t, client)
			number := tc.create(t, client)
			periods := vatPeriods(client, "2026")
			for _, code := range []string{"12m", "4q"} {
				p := periods[code]
				if len(p.Issues) != 1 {
					t.Fatalf("%s issues %+v", code, p.Issues)
				}
				got := p.Issues[0]
				if got.Code != tc.issue || got.Omitted != tc.omitted || got.Count != 1 || len(got.Documents) != 1 ||
					got.Documents[0].Kind != tc.kind || got.Documents[0].Number != number {
					t.Errorf("%s issue %+v", code, got)
				}
				if excluded := map[bool]int{true: 1}[tc.omitted]; p.ExcludedCount != excluded || p.Documents != 1-excluded {
					t.Errorf("%s summary %+v", code, p)
				}
			}
			if tc.issue == "eu_supply_code_missing" {
				for _, kind := range []string{"vat-return", "recapitulative-statement"} {
					assertErrorPage(client.Get("/vat-statements/2026/"+kind+"?period=12m"), http.StatusUnprocessableEntity)
				}
				return
			}
			ret := vatFile(t, client, "/vat-statements/2026/vat-return?period=12m", "DPH-2026-12.xml")
			assertContains(t, ret, tc.returnXML...)
			for _, attr := range tc.absent {
				if strings.Contains(ret, attr) {
					t.Errorf("unexpected %s in %s", attr, ret)
				}
			}
			if tc.omitted {
				control := vatFile(t, client, "/vat-statements/2026/control-statement?period=12m", "KH-2026-12.xml")
				if strings.Contains(control, fmt.Sprintf(`c_evid_dd="%s"`, number)) || strings.Contains(control, "<VetaA5") {
					t.Errorf("omitted document in %s", control)
				}
			}
		})
	}
}

func TestPurchasesWithForeignVatStayOutOfTheFilingsWithoutAnIssue(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	hotel := addContact(t, client, map[string]any{"name": "Hotel Berlin GmbH", "country": "DE", "vat_no": "DE123456788"})
	record(t, client, expenseForm(hotel.ID, map[string]any{"issued_on": "2026-12-13", "original_number": "HOTEL", "lines": []any{line("Room", "1", "100", "19")}}))
	p := vatPeriods(client, "2026")["12m"]
	if len(p.Issues) != 0 || p.ExcludedCount != 0 || p.Deduction != "0.00" {
		t.Fatalf("period %+v", p)
	}
	ret := vatFile(t, client, "/vat-statements/2026/vat-return?period=12m", "DPH-2026-12.xml")
	assertContains(t, ret, `trans="N"`)
}
