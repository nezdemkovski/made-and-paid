package feature_test

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type filingPeriod struct {
	year, today, domestic, eu, vatReturn, quarter, euQuarter string
}

type filingContact struct {
	name, phone, email string
}

func TestMissingEUSupplyCodeStaysEmptyAndFailsTheFilingSchema(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	buyer := addContact(t, client, map[string]any{"name": "D GmbH", "country": "DE", "vat_no": "DE123456788"})
	sell(t, client, buyer.ID, "2026-12-13", "100.15", map[string]any{"transferred_tax_liability": true})
	sell(t, client, buyer.ID, "2026-12-13", "3303", map[string]any{"transferred_tax_liability": true, "reverse_charge_code": "3"})
	sh := vatFile(t, client, "/vat-statements/2026/recapitulative-statement?period=12m", "SH-2026-12.xml")
	assertContains(t, sh, `k_pln_eu="" pln_pocet="1" pln_hodnota="101"`, `k_pln_eu="3" pln_pocet="1" pln_hodnota="3303"`)
	if dir := os.Getenv("TEST_EPO_SCHEMA_DIR"); dir != "" {
		cmd := exec.Command("xmllint", "--nonet", "--noout", "--schema", filepath.Join(dir, "dphshv.xsd"), "-")
		cmd.Stdin = strings.NewReader(sh)
		if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "k_pln_eu") {
			t.Fatalf("expected a missing supply code error, got %v: %s", err, out)
		}
	}
}

func TestVatDownloadsAgainstFilingSchemas(t *testing.T) {
	if os.Getenv("TEST_EPO_SCHEMA_DIR") == "" {
		t.Skip("set TEST_EPO_SCHEMA_DIR to the directory containing the three EPO schemas")
	}

	for _, period := range []filingPeriod{
		{"2025", "2025-10-10", "09", "02", "3q", "3q", "1q"},
		{"2026", "2026-12-12", "11", "11", "11m", "4q", "4q"},
	} {
		for _, person := range []string{"natural_person", "legal_person"} {
			for _, contact := range []filingContact{
				{"no-contact", "", ""}, {"short", "123456789", ""}, {"formatted", "+420 123 456 789", ""},
				{"long", "+420 123 456 789 012", ""}, {"email", "", "qa@example.com"}, {"no-office", "", ""},
			} {
				t.Run(period.year+"/"+person+"/"+contact.name, func(t *testing.T) {
					checkVatDownloads(t, period, person, contact)
				})
			}
		}
	}
}

func checkFilingSchema(t *testing.T, schema, xml string) {
	t.Helper()
	dir := os.Getenv("TEST_EPO_SCHEMA_DIR")
	if dir == "" {
		return
	}
	cmd := exec.Command("xmllint", "--nonet", "--noout", "--schema", filepath.Join(dir, schema), "-")
	cmd.Stdin = strings.NewReader(xml)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("%s: %v\n%s", schema, err, out)
	}
}

func checkVatDownloads(t *testing.T, period filingPeriod, person string, contact filingContact) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, period.today))
	name := "Nová firma s.r.o."
	if person == "natural_person" {
		name = "Jana Testova"
	}
	saveCompany(t, client, map[string]any{
		"name": name, "full_name": "Jana Testova", "phone": contact.phone, "email": contact.email,
		"street": "Lípa 123", "city": "Praha", "zip": "110 00",
		"vat_mode": "vat_payer", "registration_no": "87654326", "vat_no": "CZ87654326",
	})
	if contact.name != "no-office" {
		submit(t, client.From("/settings/vat-filing-profile"), http.MethodPut, "/settings/vat-filing-profile", map[string]any{
			"taxpayer_type": person, "tax_office": "451", "tax_office_branch": "2001", "activity_code": "620100",
		}).AssertRedirect("/settings/vat-filing-profile").AssertValid()
	}
	check := func(kind, code, schema string, want ...string) {
		t.Helper()
		response := client.Get("/vat-statements/" + period.year + "/" + kind + "?period=" + code)
		if contact.name == "no-office" {
			assertErrorPage(response, http.StatusUnprocessableEntity)
			return
		}
		xml := response.AssertOK().AssertHeader("Content-Type", "application/xml; charset=utf-8").Body
		assertContains(t, xml, want...)
		checkFilingSchema(t, schema, xml)
	}
	party := asseco(t, client)
	german := addContact(t, client, map[string]any{"name": "D GmbH", "country": "DE", "vat_no": "DE123456788"})
	domestic := period.year + "-" + period.domestic + "-"
	sell(t, client, german.ID, period.year+"-"+period.eu+"-11", "1000.30", map[string]any{"transferred_tax_liability": true, "reverse_charge_code": "3", "lines": []any{line("Service", "1", "1000.30", "21")}})
	sell(t, client, party.ID, domestic+"10", "100", map[string]any{"lines": []any{line("Item", "1", "100", "21")}})
	check("vat-return", period.vatReturn, "dphdp3.xsd", `obrat23="100"`, `dan23="21"`, `dano_da="21"`)
	check("recapitulative-statement", strings.TrimPrefix(period.eu, "0")+"m", "dphshv.xsd", `pln_hodnota="1001"`)
	if contact.name == "no-office" {
		return
	}
	check("recapitulative-statement", period.euQuarter, "dphshv.xsd", `pln_hodnota="1001"`)
	controlStatementDocuments(t, client, party.ID, domestic+"02")
	for _, code := range []string{strings.TrimPrefix(period.domestic, "0") + "m", period.quarter} {
		check("control-statement", code, "dphkh1.xsd", `kod_pred_pl="4"`, `kod_pred_pl="12"`, `zakl_dane1="6000.00" dan1="1260.00" pomer="A"`)
	}
}
