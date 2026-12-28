package feature_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

type vatPeriodIssue struct {
	Code      string `json:"code"`
	Omitted   bool   `json:"omitted"`
	Count     int    `json:"count"`
	Documents []struct {
		ID     int64  `json:"id"`
		Kind   string `json:"kind"`
		Number string `json:"number"`
	} `json:"documents"`
}

type vatPeriodView struct {
	GroupQuarter      int               `json:"group_quarter"`
	ReviewEmptyReturn bool              `json:"review_empty_return"`
	ReviewNegativeTie bool              `json:"review_negative_tie"`
	ExcludedCount     int               `json:"excluded_count"`
	Issues            []vatPeriodIssue  `json:"issues"`
	Code              string            `json:"code"`
	Documents         int               `json:"documents"`
	OutputVat         string            `json:"output_vat"`
	Deduction         string            `json:"deduction"`
	Result            string            `json:"result"`
	EuServices        string            `json:"eu_services"`
	OwnTax            string            `json:"own_tax"`
	ExcessDeduction   string            `json:"excess_deduction"`
	HasRecapitulative bool              `json:"has_recapitulative"`
	CanSupplement     bool              `json:"can_supplement"`
	Restrictions      map[string]string `json:"restrictions"`
}

func vatPeriods(client *laraveltest.Client, year string) map[string]vatPeriodView {
	out := map[string]vatPeriodView{}
	for _, p := range client.Get("/vat-statements?year=" + year).AssertOK().AssertInertia("VatStatements/Index").Prop[[]vatPeriodView]("vatYear.periods") {
		out[p.Code] = p
	}
	return out
}

func setFilingTaxOffice(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	submit(t, client.From("/settings/vat-filing-profile"), http.MethodPut, "/settings/vat-filing-profile", map[string]any{
		"tax_office": "451",
	}).AssertRedirect("/settings/vat-filing-profile")
}

func TestTheFinalInvoiceAndVatFilingsConvertOnlyTheOutstandingBaseAtTheSupplyRate(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "EUR", "rate": "24"}).AssertRedirect("/settings/exchange-rates")
	buyer := asseco(t, client)
	p := issue(t, client, invoiceForm(buyer.ID, map[string]any{
		"issued_on": "2026-12-13", "document_type": "proforma", "proforma_followup": "tax_document",
		"currency": "EUR", "exchange_rate": "23", "lines": []any{line("Service", "1", "400", "21")},
	}))
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{
		"paid_on": "2026-12-13", "amount": "484", "account_amount": "11616",
	})
	docs := related(t, client, p.ID, "tax_document")
	if len(docs) != 1 {
		t.Fatalf("expected one tax document, got %v", docs)
	}
	invoicePage(client, docs[0]).AssertProp("invoice.exchange_rate", "24.000000")
	final := issued(t, client, invoiceForm(buyer.ID, map[string]any{
		"issued_on": "2026-12-13", "currency": "EUR", "exchange_rate": "25",
		"tax_document_ids": docs, "lines": []any{line("Service", "1", "1000", "21")},
	})).AssertProp("invoice.vat_rows_after_advances.0.base", "600.00").
		AssertProp("invoice.vat_rows_after_advances.0.vat", "126.00").
		AssertProp("invoice.vat_rows_after_advances.0.base_local", "15000.00").
		AssertProp("invoice.vat_rows_after_advances.0.vat_local", "3150.00").Prop[invoiceView]("invoice")
	isdoc := client.Get("/invoices/" + itoa(final.ID) + "/exports/isdoc").AssertOK()
	assertContains(t, string(isdoc.Body), "<AlreadyClaimedTaxAmount>2016.00</AlreadyClaimedTaxAmount>",
		"<DifferenceTaxableAmount>15000.00</DifferenceTaxableAmount>", "<DifferenceTaxAmount>3150.00</DifferenceTaxAmount>",
		"<PayableAmount>18150.00</PayableAmount>", "<PayableAmountCurr>726.00</PayableAmountCurr>")
	assertContains(t, htmlOf(client, final.ID), "15 000,00 Kč", "3 150,00 Kč")
	control := vatFile(t, client, "/vat-statements/2026/control-statement?period=12m", "KH-2026-12.xml")
	assertContains(t, control, `zakl_dane1="9600.00" dan1="2016.00"`, `zakl_dane1="15000.00" dan1="3150.00"`)
	ret := vatFile(t, client, "/vat-statements/2026/vat-return?period=12m", "DPH-2026-12.xml")
	assertContains(t, ret, `obrat23="24600" dan23="5166"`)
	reportPage(client, "?year=2026&basis=taxable&vat=vat_only").AssertProp("report.rows.11.income", "5166.00")
	checkFilingSchema(t, "dphkh1.xsd", control)
	checkFilingSchema(t, "dphdp3.xsd", ret)
}

func TestADrinksAdvanceTaxedIn2026KeepsItsRateInTheJanuary2027Filings(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-14"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	buyer := asseco(t, client)
	p := issue(t, client, invoiceForm(buyer.ID, map[string]any{
		"issued_on": "2026-12-14", "document_type": "proforma", "proforma_followup": "tax_document",
		"lines": []any{line("Drinks for the banquet", "1", "50000", "21")},
	}))
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2026-12-15", "amount": "60500"})
	docs := related(t, client, p.ID, "tax_document")
	if len(docs) != 1 {
		t.Fatalf("expected one tax document, got %v", docs)
	}
	client.TravelTo(day(t, "2027-01-20"))
	final := issued(t, client, invoiceForm(buyer.ID, map[string]any{
		"issued_on": "2027-01-20", "tax_document_ids": docs, "lines": []any{line("Banquet drinks", "1", "100000", "12")},
	})).AssertProp("invoice.vat_total", "16500.00").AssertProp("invoice.payable", "56000.00").Prop[invoiceView]("invoice")
	isdoc := string(client.Get("/invoices/" + itoa(final.ID) + "/exports/isdoc").AssertOK().Body)
	assertContains(t, isdoc, "<AlreadyClaimedTaxAmount>10500.00</AlreadyClaimedTaxAmount>",
		"<DifferenceTaxableAmount>50000.00</DifferenceTaxableAmount>", "<DifferenceTaxAmount>6000.00</DifferenceTaxAmount>",
		"<PayableAmount>56000.00</PayableAmount>")
	assertContains(t, htmlOf(client, final.ID), "50\u00a0000,00\u00a0Kč", "6\u00a0000,00\u00a0Kč", "56\u00a0000,00\u00a0Kč")
	december := vatFile(t, client, "/vat-statements/2026/vat-return?period=12m", "DPH-2026-12.xml")
	assertContains(t, december, `obrat23="50000" dan23="10500"`)
	control := vatFile(t, client, "/vat-statements/2027/control-statement?period=1m", "KH-2027-01.xml")
	assertContains(t, control, `dppd="20.01.2027" zakl_dane2="50000.00" dan2="6000.00"`)
	january := vatFile(t, client, "/vat-statements/2027/vat-return?period=1m", "DPH-2027-01.xml")
	assertContains(t, january, `<Veta1 obrat5="50000" dan5="6000"/>`)
	checkFilingSchema(t, "dphdp3.xsd", december)
	checkFilingSchema(t, "dphkh1.xsd", control)
	checkFilingSchema(t, "dphdp3.xsd", january)
}

func TestTheJanuaryControlStatementListsACorrectionAtTheOriginalReducedRate(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2024-02-13"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	buyer := asseco(t, client)
	original := issue(t, client, invoiceForm(buyer.ID, map[string]any{
		"issued_on": "2023-12-15", "lines": []any{line("Service", "1", "20000", "15")},
	}))
	issue(t, client, invoiceForm(buyer.ID, map[string]any{
		"issued_on": "2024-01-05", "document_type": "correction", "corrected_invoice_id": original.ID,
		"note": "Cancelled service", "lines": []any{line("Service", "1", "-20000", "15")},
	}))
	control := vatFile(t, client, "/vat-statements/2024/control-statement?period=1m", "KH-2024-01.xml")
	assertContains(t, control, "<VetaA4 ", `dppd="05.01.2024" zakl_dane2="-20000.00" dan2="-3000.00"`, `obrat5="-20000.00"`)
	ret := vatFile(t, client, "/vat-statements/2024/vat-return?period=1m", "DPH-2024-01.xml")
	assertContains(t, ret, `obrat5="-20000" dan5="-3000"`)
	checkFilingSchema(t, "dphkh1.xsd", control)
	checkFilingSchema(t, "dphdp3.xsd", ret)
}

func TestEUInvoicesSeparateSupplyCodesForTheSameBuyer(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	buyer := addContact(t, client, map[string]any{"name": "D GmbH", "country": "DE", "vat_no": "DE123456788"})
	for _, sale := range []struct{ code, amount string }{{"0", "1101"}, {"3", "3303"}, {"1", "2102"}, {"2", "2202"}} {
		sell(t, client, buyer.ID, "2026-12-13", sale.amount, map[string]any{
			"transferred_tax_liability": true, "reverse_charge_code": sale.code,
		})
	}
	assertErrorPage(client.Get("/vat-statements/2026/recapitulative-statement?period=4q&quarterly_confirmed=true"), http.StatusUnprocessableEntity)
	if q := vatPeriods(client, "2026")["4q"]; q.Restrictions["recapitulative-statement"] != "monthlyOnly" {
		t.Fatal(q)
	}
	sh := vatFile(t, client, "/vat-statements/2026/recapitulative-statement?period=12m", "SH-2026-12.xml")
	for code, amount := range []string{"1101", "2102", "2202", "3303"} {
		assertContains(t, sh, fmt.Sprintf(`c_vat="123456788" k_pln_eu="%d" pln_pocet="1" pln_hodnota="%s"`, code, amount))
	}
	ret := vatFile(t, client, "/vat-statements/2026/vat-return?period=12m", "DPH-2026-12.xml")
	checkFilingSchema(t, "dphshv.xsd", sh)
	checkFilingSchema(t, "dphdp3.xsd", ret)
	assertContains(t, ret, `<Veta2 dod_zb="3203" pln_sluzby="3303"/>`, `<Veta3 tri_dozb="2202"/>`)
	overview := zipped(t, client.Get("/vat-statements/2026/overview?period=12m").AssertOK().Body)
	assertContains(t, overview["xl/worksheets/sheet2.xml"], "Dodání zboží do jiného členského státu", "<v>3203</v>", "<v>3303</v>",
		"Třístranný obchod – prostřední osoba, dodání zboží", "<v>2202</v>")
	if got := vatPeriods(client, "2026")["12m"].EuServices; got != "8708.00" {
		t.Errorf("EU invoicing = %s", got)
	}
}

func TestControlStatementUsesDocumentSupplyCodesAndProportionalDeductions(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	party := asseco(t, client)
	controlStatementDocuments(t, client, party.ID, "2026-11-02")
	overview := zipped(t, client.Get("/vat-statements/2026/overview?period=11m").AssertOK().Body)
	assertContains(t, overview["xl/worksheets/sheet1.xml"], "Kód plnění", "Poměrný odpočet DPH", ">4</t>", ">12</t>", "<v>50</v>", "<v>60</v>")
	control := vatFile(t, client, "/vat-statements/2026/control-statement?period=11m", "KH-2026-11.xml")
	assertContains(t, control, `kod_pred_pl="4"`, `kod_pred_pl="12"`,
		`c_evid_dd="PARTIAL" dppd="02.11.2026" zakl_dane1="6000.00" dan1="1260.00" pomer="A"`)
	ret := vatFile(t, client, "/vat-statements/2026/vat-return?period=11m", "DPH-2026-11.xml")
	assertContains(t, ret, `dan_rpren23="210"`, `odp_tuz23_nar="1260"`, `od_zdp23="105"`)
}

func controlStatementDocuments(t *testing.T, client *laraveltest.Client, partyID int64, issuedOn string) {
	t.Helper()
	sell(t, client, partyID, issuedOn, "1000", map[string]any{"transferred_tax_liability": true, "reverse_charge_code": "4"})
	record(t, client, expenseForm(partyID, map[string]any{
		"issued_on": issuedOn, "original_number": "RC", "transferred_tax_liability": true, "reverse_charge_code": "12",
		"vat_deduction_percent": 50, "lines": []any{line("Reverse charge", "1", "1000", "21")},
	}))
	recorded(t, client, expenseForm(partyID, map[string]any{
		"issued_on": issuedOn, "original_number": "PARTIAL", "vat_deduction_percent": 60,
		"lines": []any{line("Expense", "1", "10000", "21")},
	})).AssertProp("expense.total", "12100.00")
}

func vatFile(t *testing.T, client *laraveltest.Client, path, name string) string {
	t.Helper()
	return string(client.Get(path).AssertOK().AssertHeader("Content-Type", "application/xml; charset=utf-8").
		AssertHeader("Content-Disposition", `attachment; filename="`+name+`"`).Body)
}

func assertContains(t *testing.T, doc string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(doc, want) {
			t.Errorf("missing %s in %s", want, doc)
		}
	}
}

func TestVatPeriodsIncludeBothBoundaryDaysAndRoundEachQuarterIndependently(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-31"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	for _, on := range []string{"2026-01-01", "2026-03-31", "2026-04-01", "2026-12-31"} {
		issue(t, client, invoiceForm(buyer.ID, map[string]any{
			"issued_on": on, "lines": []any{line("Service", "1", "2", "21")},
		}))
	}
	periods := vatPeriods(client, "2026")
	for code, want := range map[string]int{"3m": 1, "1q": 1, "4m": 2, "2q": 2, "12m": 4, "4q": 4} {
		if got := periods[code].GroupQuarter; got != want {
			t.Errorf("%s grouped under Q%d, want Q%d", code, got, want)
		}
	}
	for _, code := range []string{"1m", "3m", "4m", "12m", "2q", "4q"} {
		if p := periods[code]; p.Documents != 1 || p.OutputVat != "0.00" {
			t.Errorf("%s: %+v", code, p)
		}
	}
	if p := periods["1q"]; p.Documents != 2 || p.OutputVat != "1.00" {
		t.Errorf("first quarter: %+v", p)
	}
	if p := periods["3q"]; p.Documents != 0 || p.OutputVat != "0.00" {
		t.Errorf("third quarter: %+v", p)
	}
}

func TestTheVatFilingsOfAVatPayersOctober(t *testing.T) {
	f := loadDocumentCases(t)
	client := vatPayerBooks2024(t, f)
	setFilingTaxOffice(t, client)
	s := f.VatPayer.VatStatement
	r := s.VatReturn

	periods := vatPeriods(client, "2024")
	if len(periods) != 16 {
		t.Fatalf("periods %d", len(periods))
	}
	for _, code := range []string{"10m", "4q"} {
		p := periods[code]
		got := fmt.Sprintln(p.OutputVat, p.Deduction, p.OwnTax, p.ExcessDeduction, p.EuServices, p.HasRecapitulative)
		want := fmt.Sprintln(money(r.OutputVat), money(r.Deduction), money(r.OwnTax), money(r.ExcessDeduction), money(r.EuSupplies), true)
		if got != want {
			t.Errorf("%s: %s, want %s", code, got, want)
		}
	}
	if p := periods["9m"]; p.Documents != 0 || p.OutputVat != "0.00" || p.HasRecapitulative {
		t.Errorf("September %+v", p)
	}

	for _, code := range []string{"10m", "4q"} {
		suffix := map[string]string{"10m": "2024-10", "4q": "2024-Q4"}[code]
		assertContains(t, vatFile(t, client, "/vat-statements/2024/vat-return?period="+code+"&quarterly_confirmed=true", "DPH-"+suffix+".xml"),
			fmt.Sprintf(`dan_zocelk="%s" odp_zocelk="%s" dano_no="%s"`, r.OutputVat, r.Deduction, r.ExcessDeduction))
	}

	k := s.ControlStatement
	kh := vatFile(t, client, "/vat-statements/2024/control-statement?period=10m", "KH-2024-10.xml")
	assertContains(t, kh, fmt.Sprintf(`zakl_dane1="%s"`, money(k.A1[0].Base)),
		fmt.Sprintf(`<VetaB3 zakl_dane1="%s" dan1="%s" zakl_dane2="%s" dan2="%s"/>`, money(k.B3.Base21), money(k.B3.Vat21), money(k.B3.Base12), money(k.B3.Vat12)))
	for veta, row := range map[string]vatBand{"VetaA2": k.A2[0], "VetaB1": k.B1[0], "VetaB2": k.B2[0]} {
		start := strings.Index(kh, "<"+veta+" ")
		if start < 0 {
			t.Errorf("no %s in %s", veta, kh)
			continue
		}
		element := kh[start : start+strings.Index(kh[start:], "/>")]
		assertContains(t, element, fmt.Sprintf(`zakl_dane1="%s" dan1="%s"`, money(row.Base), money(row.Vat)))
	}

	sh := vatFile(t, client, "/vat-statements/2024/recapitulative-statement?period="+s.Period, "SH-2024-10.xml")
	ourVatNo := strings.TrimPrefix(f.VatPayer.Parties["deCustomer"].OurVatNo, "DE")
	for i, row := range s.Recapitulative {
		assertContains(t, sh, fmt.Sprintf(`<VetaR c_rad="%d" k_stat="%s" c_vat="%s" k_pln_eu="%s" pln_pocet="%d" pln_hodnota="%s"/>`,
			i+1, row.Country, ourVatNo, row.Code, row.Count, row.Amount))
	}
}

func TestTheVatFilingsOfAMonthWithEveryKindOfDocument(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-20"))
	becomeVatPayer(t, client)
	assertErrorPage(client.Get("/vat-statements/2026/control-statement?period=11m"), http.StatusUnprocessableEntity)
	setFilingTaxOffice(t, client)
	domestic := addContact(t, client, map[string]any{"name": "A s.r.o.", "identities": ico("24680133"), "vat_no": "CZ24680133"})
	supplier := addContact(t, client, map[string]any{"name": "B s.r.o.", "identities": ico("25596641"), "vat_no": "CZ25596641"})
	german := addContact(t, client, map[string]any{"name": "D GmbH", "country": "DE", "vat_no": "DE123456788"})
	irish := addContact(t, client, map[string]any{"name": "E Ltd", "country": "IE", "vat_no": "IE6388047V"})

	sell(t, client, domestic.ID, "2026-11-01", "1000.50", map[string]any{"lines": []any{line("Práce", "1", "1000.50", "21"), line("Kniha", "1", "7", "0")}})
	record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-11-02", "original_number": "FV", "lines": []any{line("Server", "1", "20000", "21")}}))
	sell(t, client, german.ID, "2026-11-03", "500.5", map[string]any{"transferred_tax_liability": true, "reverse_charge_code": "3", "lines": []any{line("Consulting", "1", "500.5", "21")}})
	record(t, client, expenseForm(irish.ID, map[string]any{"issued_on": "2026-11-03", "transferred_tax_liability": true, "lines": []any{line("Cloud", "1", "100", "21")}}))

	p := vatPeriods(client, "2026")["11m"]
	if got := fmt.Sprintln(p.Documents, p.OutputVat, p.Deduction, p.Result, p.EuServices, p.HasRecapitulative); got != "4 231.00 4221.00 -3990.00 501.00 true\n" {
		t.Errorf("summary %s", got)
	}
	if q := vatPeriods(client, "2026")["4q"]; q.Result != "-3990.00" {
		t.Errorf("quarter %+v", q)
	}

	assertContains(t, vatFile(t, client, "/vat-statements/2026/vat-return?period=11m", "DPH-2026-11.xml"), "<DPHDP3>",
		`<VetaD dokument="DP3" k_uladis="DPH" dapdph_forma="B" typ_platce="P" trans="A" rok="2026" mesic="11" d_poddp="20.12.2026"/>`)
	assertContains(t, vatFile(t, client, "/vat-statements/2026/control-statement?period=11m", "KH-2026-11.xml"), "<DPHKH1>",
		`<VetaB2 c_radku="1" dic_dod="25596641" c_evid_dd="FV" dppd="02.11.2026" zakl_dane1="20000.00" dan1="4200.00" pomer="N" zdph_44="N"/>`)
	assertContains(t, vatFile(t, client, "/vat-statements/2026/recapitulative-statement?period=4q&quarterly_confirmed=true", "SH-2026-Q4.xml"), "<DPHSHV>",
		`<VetaR c_rad="1" k_stat="DE" c_vat="123456788" k_pln_eu="3" pln_pocet="1" pln_hodnota="501"/>`)

	assertErrorPage(client.Get("/vat-statements/2026/vat-return?period=13m"), http.StatusBadRequest)
	assertErrorPage(client.Get("/vat-statements/2026/vat-return"), http.StatusBadRequest)
	overview := zipped(t, client.Get("/vat-statements/2026/overview?period=11m").AssertOK().
		AssertHeader("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet").
		AssertHeader("Content-Disposition", `attachment; filename="DPH-prehled-2026-11.xlsx"`).Body)
	assertContains(t, overview["xl/workbook.xml"], `<sheet name="Doklady"`, `<sheet name="Přiznání k DPH"`)
	assertContains(t, overview["xl/worksheets/sheet1.xml"], "A s.r.o.", "DE (EU)", "Vydaný", "Přijatý", "<v>1000.50</v>", "<v>210.11</v>", "<v>7.00</v>")
	assertContains(t, overview["xl/worksheets/sheet2.xml"], "Vlastní daňová povinnost", "Nadměrný odpočet", "<v>3990</v>")

	foreign := stranger(client)
	if p := vatPeriods(foreign, "2026")["11m"]; p.Documents != 0 {
		t.Errorf("another account's documents %+v", p)
	}
}

func TestAnIdentifiedPersonFilesOnlyWhatItSelfAssesses(t *testing.T) {
	for _, tc := range []struct{ country, vat string }{{"DE", "DE136695976"}, {"IE", "IE6388047V"}} {
		t.Run(tc.country, func(t *testing.T) {
			client, _ := ownerClient(t)
			client.TravelTo(day(t, "2026-12-20"))
			client.PasswordConfirmed()
			submit(t, client, http.MethodPut, "/settings/company", companyForm(map[string]any{"vat_mode": "identified_person"})).AssertRedirect("/settings/company")
			supplier := asseco(t, client)
			foreign := addContact(t, client, map[string]any{"name": "E Ltd", "country": tc.country, "vat_no": tc.vat})
			record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-11-02", "lines": []any{line("Server", "1", "20000", "21")}}))
			record(t, client, expenseForm(foreign.ID, map[string]any{"issued_on": "2026-11-03", "transferred_tax_liability": true, "lines": []any{line("Cloud", "1", "100", "21")}}))
			sell(t, client, supplier.ID, "2026-11-04", "5000", nil)
			sell(t, client, addContact(t, client, map[string]any{"name": "US Buyer Inc.", "country": "US"}).ID, "2026-11-05", "7000", nil)

			client.Get("/vat-statements?year=2026").AssertOK().AssertProp("vatYear.vat_mode", "identified_person")
			if p := vatPeriods(client, "2026")["11m"]; fmt.Sprintln(p.Documents, p.OutputVat, p.Deduction, p.Result, p.OwnTax, len(p.Issues)) != "3 21.00 0.00 21.00 21.00 0\n" {
				t.Errorf("identified person %+v", p)
			}
			setFilingTaxOffice(t, client)
			assertErrorPage(client.Get("/vat-statements/2026/control-statement?period=11m"), http.StatusUnprocessableEntity)
			if m := vatPeriods(client, "2026")["11m"]; m.Restrictions["control-statement"] != "payersOnly" {
				t.Fatal(m)
			}
			ret := vatFile(t, client, "/vat-statements/2026/vat-return?period=11m", "DPH-2026-11.xml")
			assertContains(t, ret, `typ_platce="I"`, `p_sl23_e="100"`, `dan_psl23_e="21"`, `dano_da="21"`)
			if strings.Contains(ret, "odp_tuz23_nar=") || strings.Contains(ret, "od_zdp23=") || strings.Contains(ret, "pln_ost=") {
				t.Errorf("unexpected deduction in %s", ret)
			}
			checkFilingSchema(t, "dphdp3.xsd", ret)
		})
	}
}

func TestVatStatementsNeedACountryWithVatFilings(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "DE")
	assertErrorPage(client.Get("/vat-statements"), http.StatusUnprocessableEntity)
	assertErrorPage(client.Get("/settings/vat-filing-profile"), http.StatusUnprocessableEntity)

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionInvoices)))
	client.ActingAs(&user).Get("/vat-statements").AssertForbidden()
	client.ActingAs(&user).Get("/vat-statements/2026/vat-return?period=1m").AssertForbidden()
}

func profilePage(client *laraveltest.Client) *webtest.Response {
	return client.Get("/settings/vat-filing-profile").AssertOK().AssertInertia("VatStatements/Profile")
}

func TestTheVatFilingProfileGuessesTheTaxpayerFromTheCompanyName(t *testing.T) {
	client, account := ownerClient(t)
	profilePage(client).AssertProp("profile", map[string]any{
		"taxpayer_type": nil, "tax_office": nil, "tax_office_branch": nil, "activity_code": nil,
		"reverse_charge_code": "4", "effective_taxpayer_type": "natural_person",
	}).AssertProp("taxpayerTypes", []any{"natural_person", "legal_person"})
	becomeVatPayer(t, client)
	profilePage(client).AssertProp("profile.effective_taxpayer_type", "legal_person")

	submit(t, client.From("/settings/vat-filing-profile"), http.MethodPut, "/settings/vat-filing-profile", map[string]any{
		"taxpayer_type": "natural_person", "tax_office": "451", "tax_office_branch": "2001", "activity_code": "620100", "reverse_charge_code": " ",
	}).AssertRedirect("/settings/vat-filing-profile").AssertFlash("toast.code", "VAT_FILING_PROFILE_SAVED").
		AssertProp("profile.effective_taxpayer_type", "natural_person").AssertProp("profile.tax_office", "451").
		AssertProp("profile.reverse_charge_code", "4")
	submit(t, client.From("/settings/vat-filing-profile"), http.MethodPut, "/settings/vat-filing-profile", map[string]any{
		"taxpayer_type": "robot", "tax_office": "4511", "tax_office_branch": "x", "activity_code": "1234567", "reverse_charge_code": "1234",
	}).AssertRedirectBackWithErrors("taxpayer_type", "tax_office", "tax_office_branch", "activity_code", "reverse_charge_code")

	foreign := stranger(client)
	submit(t, foreign.From("/settings/vat-filing-profile"), http.MethodPut, "/settings/vat-filing-profile", map[string]any{"tax_office": "1"}).AssertRedirect("/settings/vat-filing-profile")
	profilePage(client).AssertProp("profile.tax_office", "451").AssertProp("profile.taxpayer_type", "natural_person")
	submit(t, client.From("/vat-statements?year=2026"), http.MethodPut, "/settings/vat-filing-profile", map[string]any{
		"taxpayer_type": "natural_person", "tax_office": "451", "tax_office_branch": "2001", "activity_code": "620100",
	}).AssertRedirect("/vat-statements?year=2026").AssertFlash("toast.code", "VAT_FILING_PROFILE_SAVED")
	client.Get("/vat-statements").AssertOK().AssertInertia("VatStatements/Index").
		AssertProp("taxpayerTypes", []any{"natural_person", "legal_person"}).
		AssertProp("profile.tax_office", "451").AssertProp("profile.activity_code", "620100").AssertProp("profile.effective_taxpayer_type", "natural_person")
	foreign.Get("/vat-statements").AssertOK().AssertProp("profile.tax_office", "1").AssertProp("profile.reverse_charge_code", "4")

	reader := joined(client, account, models.RoleRead)
	profilePage(reader).AssertProp("profile.tax_office", "451")
	submit(t, reader, http.MethodPut, "/settings/vat-filing-profile", map[string]any{"tax_office": "1"}).AssertForbidden()
	profilePage(client).AssertProp("profile.tax_office", "451")
}

func TestAllVatXmlDownloadsRequireAFilingProfile(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	for _, report := range []string{"control-statement", "vat-return", "recapitulative-statement"} {
		assertErrorPage(client.Get("/vat-statements/2026/"+report+"?period=11m"), http.StatusUnprocessableEntity)
	}
	client.Get("/vat-statements/2026/overview?period=11m").AssertOK()
}

func TestVatExportsExcludeDomesticExpensesWithoutSupplierVatNumber(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	supplier := addContact(t, client, map[string]any{"name": "Supplier", "country": "CZ", "vat_no": nil, "identities": []any{}})
	for _, item := range []struct {
		number, base string
		reverse      bool
	}{
		{"MISSING-LARGE", "10000", false},
		{"MISSING-SMALL", "1000", false},
		{"MISSING-RC", "1000", true},
	} {
		record(t, client, expenseForm(supplier.ID, map[string]any{
			"issued_on": "2026-12-13", "original_number": item.number,
			"vat_deduction_percent": 60, "transferred_tax_liability": item.reverse,
			"lines": []any{line("Goods", "1", item.base, "21")},
		}))
	}
	valid := asseco(t, client)
	record(t, client, expenseForm(valid.ID, map[string]any{
		"issued_on": "2026-12-13", "original_number": "VALID", "vat_deduction_percent": 60,
		"lines": []any{line("Goods", "1", "10000", "21")},
	}))
	periods := vatPeriods(client, "2026")
	for _, code := range []string{"12m", "4q"} {
		p := periods[code]
		if p.ExcludedCount != 3 || len(p.Issues) != 1 || p.Issues[0].Code != "missing_supplier_vat_id" || !p.Issues[0].Omitted ||
			p.Issues[0].Count != 3 || len(p.Issues[0].Documents) != 3 || p.Issues[0].Documents[0].Number != "MISSING-LARGE" {
			t.Errorf("missing exclusions %+v", p)
		}
		if p.Documents != 1 || p.OutputVat != "0.00" || p.Deduction != "1260.00" {
			t.Errorf("unexpected summary %+v", p)
		}
	}
	control := vatFile(t, client, "/vat-statements/2026/control-statement?period=12m", "KH-2026-12.xml")
	ret := vatFile(t, client, "/vat-statements/2026/vat-return?period=12m", "DPH-2026-12.xml")
	overview := zipped(t, client.Get("/vat-statements/2026/overview?period=12m").AssertOK().Body)
	assertContains(t, control, `c_evid_dd="VALID"`, `zakl_dane1="6000.00" dan1="1260.00" pomer="A"`)
	assertContains(t, ret, `pln23="6000" odp_tuz23_nar="1260" odp_sum_nar="1260"`)
	assertContains(t, overview["xl/worksheets/sheet1.xml"], "VALID")
	if strings.Contains(control, "MISSING-") || strings.Contains(control, "<VetaB3") || strings.Contains(ret, "dan_rpren23=") || strings.Contains(overview["xl/worksheets/sheet1.xml"], "MISSING-") {
		t.Error("excluded expenses leaked into VAT exports")
	}
	reader := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(reader, models.RoleRead)).State(onlySections(models.SectionReports)))
	if p := vatPeriods(client.ActingAs(&reader), "2026")["12m"]; p.ExcludedCount != 3 || len(p.Issues) != 1 || p.Issues[0].Count != 3 || len(p.Issues[0].Documents) != 0 {
		t.Errorf("reports-only view %+v", p)
	}
}

func TestRecurringGoodsKeepSupplyCodeZeroInTheEUStatement(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	buyer := addContact(t, client, map[string]any{"name": "D GmbH", "country": "DE", "vat_no": "DE123456788"})
	g := saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"transferred_tax_liability": true, "reverse_charge_code": "0"}))
	client.Command("invoices:issue-recurring").AssertSuccessful()
	sh := vatFile(t, client, "/vat-statements/2026/recapitulative-statement?period=12m", "SH-2026-12.xml")
	assertContains(t, sh, `c_vat="123456788" k_pln_eu="0" pln_pocet="1" pln_hodnota="500"`)
	checkFilingSchema(t, "dphshv.xsd", sh)
	client.Get("/generators/"+itoa(g.ID)+"/edit").AssertOK().AssertProp("values.reverse_charge_code", "0")
}

func TestQuarterlyServicesAfterAnEarlierGoodsSaleRequireMonthlyDownloads(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-20"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	buyer := addContact(t, client, map[string]any{"name": "Kunde GmbH", "country": "DE", "vat_no": "DE123456788"})
	sale := func(date, code, amount string) {
		t.Helper()
		sell(t, client, buyer.ID, date, amount, map[string]any{"transferred_tax_liability": true, "reverse_charge_code": code})
	}
	sale("2026-02-14", "3", "100")
	sale("2026-06-14", "0", "300")
	sale("2026-10-14", "3", "500")
	periods := vatPeriods(client, "2026")
	if periods["1q"].Restrictions["recapitulative-statement"] != "" || periods["4q"].Restrictions["recapitulative-statement"] != "monthlyOnly" || periods["4q"].Documents != 1 || periods["10m"].Restrictions["recapitulative-statement"] != "" {
		t.Fatal(periods["1q"], periods["4q"], periods["10m"])
	}
	const path = "/vat-statements/2026/recapitulative-statement?period="
	assertErrorPage(client.Get(path+"1q"), http.StatusUnprocessableEntity)
	assertContains(t, vatFile(t, client, path+"1q&quarterly_confirmed=true", "SH-2026-Q1.xml"), `pln_hodnota="100"`)
	assertErrorPage(client.Get(path+"4q&quarterly_confirmed=true"), http.StatusUnprocessableEntity)
	assertContains(t, vatFile(t, client, path+"10m", "SH-2026-10.xml"), `pln_hodnota="500"`)
}

func TestVATReviewFlagsFollowRoundedLinesAndKeepTheXMLConsistent(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-31"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	buyer := asseco(t, client)
	for _, sale := range []struct{ on, base string }{{"2026-01-02", "0.40"}, {"2026-02-02", "-20.50"}, {"2026-03-02", "20.50"}, {"2026-04-02", "23"}, {"2026-04-03", "-23"}} {
		sell(t, client, buyer.ID, sale.on, sale.base, map[string]any{"lines": []any{line("Parts", "1", sale.base, "21")}})
	}
	periods := vatPeriods(client, "2026")
	for _, code := range []string{"1m", "4m", "1q", "2q"} {
		if !periods[code].ReviewEmptyReturn {
			t.Errorf("%s missing empty return review: %+v", code, periods[code])
		}
	}
	if !periods["2m"].ReviewNegativeTie || periods["3m"].ReviewNegativeTie || periods["2m"].ReviewEmptyReturn || periods["5m"].ReviewEmptyReturn {
		t.Fatalf("review flags: February %+v March %+v May %+v", periods["2m"], periods["3m"], periods["5m"])
	}
	assertContains(t, vatFile(t, client, "/vat-statements/2026/vat-return?period=2m", "DPH-2026-02.xml"), `trans="A"`, `obrat23="-21"`)
	assertContains(t, vatFile(t, client, "/vat-statements/2026/vat-return?period=1m", "DPH-2026-01.xml"), `trans="N"`, `<Veta1/>`)
	assertContains(t, vatFile(t, client, "/vat-statements/2026/vat-return?period=4m", "DPH-2026-04.xml"), `trans="N"`, `<Veta1/>`)
	assertContains(t, vatFile(t, client, "/vat-statements/2026/vat-return?period=5m", "DPH-2026-05.xml"), `trans="N"`)
}
