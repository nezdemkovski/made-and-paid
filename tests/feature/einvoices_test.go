package feature_test

import (
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/models"
)

func germanSeller(t *testing.T) (*laraveltest.Client, contact) {
	t.Helper()
	client, account := ownerClient(t)
	return client, germanCompany(t, client, account)
}

func germanCompany(t *testing.T, client *laraveltest.Client, account models.Account) contact {
	t.Helper()
	companyIn(t, client, account, "DE")
	if _, err := db.Table("companies").WhereEq("account_id", account.ID).Update(client.Context(), db.Values{
		"full_name": "Anna Muster", "phone": "+49 30 1234567", "email": "anna@muster.example",
		"street": "Torstraße 12", "city": "Berlin", "zip": "10119",
	}); err != nil {
		t.Fatal(err)
	}
	client.Post("/settings/user/confirm-password", url.Values{"password": {factoryPassword}}).AssertValid()
	client.Post("/settings/bank-accounts", url.Values{"name": {"Geschäftskonto"}, "currency": {"EUR"}, "iban": {"DE89370400440532013000"}, "is_default": {"1"}}).
		AssertRedirect("/settings/bank-accounts")
	buyer := addContact(t, client, map[string]any{
		"name": "Kunde AG", "country": "DE", "email": "buchhaltung@kunde.example",
		"street": "Leopoldstraße 50", "city": "München", "zip": "80802",
	})
	return buyer
}

func TestAGermanInvoiceExportsAsXRechnungAndZUGFeRD(t *testing.T) {
	client, buyer := germanSeller(t)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "991-12345-67", "lines": []any{line("Beratung", "10", "180", "0")}}))
	path := "/invoices/" + itoa(inv.ID) + "/exports/"

	xml := string(client.Get(path+"xrechnung").AssertOK().AssertHeader("Content-Disposition", `attachment; filename="2026-0001-xrechnung.xml"`).Body)
	for _, want := range []string{
		"urn:cen.eu:en16931:2017#compliant#urn:xeinkauf.de:kosit:xrechnung_3.0", "<cbc:BuyerReference>991-12345-67</cbc:BuyerReference>",
		`<cbc:PayableAmount currencyID="EUR">1800.00</cbc:PayableAmount>`, "§ 19 UStG", "21/815/08150", "DE89370400440532013000",
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("the XRechnung lacks %q", want)
		}
	}

	archive := zipped(t, downloaded(client, exported(t, client, map[string]any{"kind": "invoices", "format": "xrechnung.zip", "ids": []int64{inv.ID}})))
	if !strings.Contains(archive["2026-0001-xrechnung.xml"], "<cbc:BuyerReference>991-12345-67</cbc:BuyerReference>") {
		t.Errorf("the XRechnung archive holds %v", slices.Collect(maps.Keys(archive)))
	}

	pdfs := httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.NewSequence(
		httpclienttest.Text("%PDF-1.7 factur-x").WithHeader("Gotenberg-Remediation-Residual", "0"),
		httpclienttest.Text("%PDF").WithHeader("Gotenberg-Remediation-Residual", "1"),
		httpclienttest.Text("%PDF"),
	)).PreventStrayRequests()
	res := client.Get(path+"zugferd").AssertOK().AssertHeader("Content-Type", "application/pdf")
	if string(res.Body) != "%PDF-1.7 factur-x" {
		t.Fatalf("the PDF is %q", res.Body)
	}
	pdfs.AssertSent(func(req *httpclienttest.Request) bool {
		if !req.HasFile("files", "index.html") || !req.HasFile("files", "factur-x.xml") || !strings.Contains(fmt.Sprint(req.Data()["stages"]), `"profile":"Factur-X"`) {
			return false
		}
		return strings.Contains(string(req.Files[1].Contents), "<ram:ID>urn:cen.eu:en16931:2017</ram:ID>") && strings.Contains(string(req.Files[0].Contents), "Rechnung 2026-0001")
	})

	client.GetJSON(path+"zugferd").AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("code", "EINVOICE_NOT_CONFORMANT")
	client.GetJSON(path+"zugferd").AssertStatus(http.StatusBadGateway).AssertJSONPath("code", "PDF_UNAVAILABLE")
}

func TestAnXRechnungNamesTheMissingBuyerReference(t *testing.T) {
	client, buyer := germanSeller(t)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Beratung", "1", "100", "0")}}))
	client.GetJSON("/invoices/"+itoa(inv.ID)+"/exports/xrechnung").AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("fault", "DOCUMENT_BUYER_REFERENCE_REQUIRED")
}

func TestOnlyGermanIssuersOfferTheGermanFormats(t *testing.T) {
	client, _ := ownerClient(t)
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	for _, format := range []string{"xrechnung", "zugferd"} {
		client.Get("/invoices/" + itoa(inv.ID) + "/exports/" + format).AssertNotFound()
		client.Get("/public/invoices/" + inv.Token + "/exports/" + format).AssertNotFound()
	}
}

func TestAGermanInboxPrefillsExpensesFromXRechnungAndZUGFeRD(t *testing.T) {
	client, account := inboxOwner(t)
	buyer := germanCompany(t, client, account)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "PO-7", "lines": []any{line("Beratung", "10", "180", "0")}}))
	xml := []byte(client.Get("/invoices/" + itoa(inv.ID) + "/exports/xrechnung").AssertOK().Body)
	pdf, err := os.ReadFile("../../support/tax/countries/de/xinvoice/testdata/zugferd.pdf")
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string][]byte{"rechnung.xml": xml, "rechnung.pdf": pdf} {
		file := uploaded(t, client, name, content)
		client.Get("/expenses/create?inbox_file_id="+itoa(file.ID)).AssertOK().
			AssertProp("values.isdoc.currency", "EUR").AssertProp("values.original_number", "2026-0001").
			AssertProp("values.lines.0.name", "Beratung").AssertProp("values.suggested_supplier.city", "Berlin")
	}

	companyIn(t, client, account, "CZ")
	file := uploaded(t, client, "faktura.pdf", pdf)
	client.Get("/expenses/create?inbox_file_id="+itoa(file.ID)).AssertOK().AssertProp("values.isdoc", nil)
}

func TestAnIssuedGermanInvoiceExportsWithTheContactsAddedLater(t *testing.T) {
	client, owner := ownerClient(t)
	buyer := germanCompany(t, client, owner)
	account := owner.ID
	if _, err := db.Table("companies").WhereEq("account_id", account).Update(client.Context(), db.Values{"phone": nil}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"email": nil, "street": nil, "city": nil, "zip": nil}); err != nil {
		t.Fatal(err)
	}
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "PO-1", "lines": []any{line("Beratung", "1", "100", "0")}}))
	path := "/invoices/" + itoa(inv.ID) + "/exports/xrechnung"
	client.GetJSON(path).AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("faults", []any{"CONTACT_ADDRESS_REQUIRED", "SUPPLIER_CONTACT_REQUIRED", "CONTACT_EMAIL_REQUIRED"})
	if _, err := db.Table("companies").WhereEq("account_id", account).Update(client.Context(), db.Values{"phone": "+49 30 1234567"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"email": "ap@kunde.example", "street": "Leopoldstraße 50", "city": "München", "zip": "80802"}); err != nil {
		t.Fatal(err)
	}
	xml := client.Get(path).AssertOK().AssertHeader("Content-Type", "application/xml; charset=utf-8").Body
	if !strings.Contains(xml, `<cbc:EndpointID schemeID="EM">ap@kunde.example</cbc:EndpointID>`) || !strings.Contains(xml, "<cbc:CityName>München</cbc:CityName>") {
		t.Error("the customer's later email or address is missing from the XRechnung")
	}
	unchanged, err := db.Table("invoices").WhereEq("id", inv.ID).WhereJSONDoesntContainKey("supplier->phone").Exists(client.Context())
	if err != nil || !unchanged {
		t.Errorf("the issued invoice took the later phone number: %v", err)
	}
	if strings.Contains(client.Get("/invoices/"+itoa(inv.ID)+"/html").AssertOK().Body, "+49 30 1234567") {
		t.Error("the later phone number changed the issued invoice")
	}
}

func TestEveryMissingXRechnungFieldIsNamed(t *testing.T) {
	client, buyer := germanSeller(t)
	if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"email": nil}); err != nil {
		t.Fatal(err)
	}
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Beratung", "1", "100", "0")}}))
	client.GetJSON("/invoices/"+itoa(inv.ID)+"/exports/xrechnung").AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("faults", []any{"CONTACT_EMAIL_REQUIRED", "DOCUMENT_BUYER_REFERENCE_REQUIRED"})
}

func TestThePublicPageOffersOnlyTheFormatsTheInvoiceCanBecome(t *testing.T) {
	client, buyer := germanSeller(t)
	without := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Beratung", "1", "100", "0")}}))
	with := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "PO-2", "lines": []any{line("Beratung", "1", "100", "0")}}))
	visitor := client.NewBrowser()
	visitor.Get("/public/invoices/"+without.Token).AssertOK().AssertProp("exportFormats", []any{"zugferd", "peppol-ubl"})
	visitor.Get("/public/invoices/"+with.Token).AssertOK().AssertProp("exportFormats", []any{"xrechnung", "zugferd", "peppol-ubl"})
	czech, _ := ownerClient(t)
	cz := issue(t, czech, invoiceForm(asseco(t, czech).ID, nil))
	czech.NewBrowser().Get("/public/invoices/"+cz.Token).AssertOK().AssertProp("exportFormats", []any{"isdoc"})
}

func TestThePublicPageFailsWhenAFormatCannotBeChecked(t *testing.T) {
	client, buyer := germanSeller(t)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "PO-4", "lines": []any{line("Beratung", "1", "100", "0")}}))
	visitor := client.NewBrowser()
	visitor.Get("/public/invoices/"+inv.Token).AssertOK().AssertProp("exportFormats", []any{"xrechnung", "zugferd", "peppol-ubl"})
	other := stranger(client)
	foreign := issue(t, other, invoiceForm(asseco(t, other).ID, nil))
	if _, err := db.Table("invoices").WhereEq("id", inv.ID).Update(client.Context(), db.Values{"corrected_invoice_id": foreign.ID}); err != nil {
		t.Fatal(err)
	}
	visitor.Get("/public/invoices/" + inv.Token).AssertStatus(http.StatusInternalServerError)
}

func TestAnEInvoiceArchiveSkipsInvoicesItCannotConvert(t *testing.T) {
	foreignSeller := func(country, currency string) func(t *testing.T) (*laraveltest.Client, invoiceView, invoiceView) {
		return func(t *testing.T) (*laraveltest.Client, invoiceView, invoiceView) {
			client, account := ownerClient(t)
			companyIn(t, client, account, country)
			if _, err := db.Table("companies").WhereEq("account_id", account.ID).Update(client.Context(), db.Values{"street": "Main 1", "city": "Town", "zip": "12345"}); err != nil {
				t.Fatal(err)
			}
			form := func(buyer contact) map[string]any {
				return invoiceForm(buyer.ID, map[string]any{"currency": currency, "lines": []any{line("Consulting", "1", "100", "0")}})
			}
			skipped := issue(t, client, form(addContact(t, client, map[string]any{"name": "No Address", "country": country})))
			kept := issue(t, client, form(addContact(t, client, map[string]any{"name": "Buyer", "country": country, "street": "Side 2", "city": "Town", "zip": "12345"})))
			return client, skipped, kept
		}
	}
	for _, tc := range []struct {
		name, format string
		seller       func(t *testing.T) (*laraveltest.Client, invoiceView, invoiceView)
	}{
		{"DE", "xrechnung.zip", func(t *testing.T) (*laraveltest.Client, invoiceView, invoiceView) {
			client, buyer := germanSeller(t)
			skipped := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Beratung", "1", "100", "0")}}))
			kept := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "PO-3", "lines": []any{line("Beratung", "1", "100", "0")}}))
			return client, skipped, kept
		}},
		{"CZ", "ubl.zip", foreignSeller("CZ", "CZK")},
		{"US", "ubl.zip", foreignSeller("US", "USD")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, skipped, kept := tc.seller(t)
			e := exported(t, client, map[string]any{"kind": "invoices", "format": tc.format, "ids": []int64{skipped.ID, kept.ID}})
			archive := slices.Collect(maps.Keys(zipped(t, downloaded(client, e))))
			if len(archive) != 1 || !strings.Contains(archive[0], *kept.Number) {
				t.Errorf("the archive holds %v instead of %s", archive, *kept.Number)
			}
			client.AssertDatabaseHas("exports", db.Values{"id": e.ID, "count": 1, "omitted_count": 1})
			assertFlashedError(submit(t, client.From("/exports/create"), http.MethodPost, "/exports", map[string]any{"kind": "invoices", "format": tc.format, "ids": []int64{skipped.ID}}).
				AssertRedirectBackWithErrors("format"), "EINVOICE_NONE_CONVERTIBLE")
			client.AssertDatabaseCount("exports", 1)
		})
	}
}

func TestAGermanCompanyIsToldItNeedsATaxNumber(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "DE")
	client.Get("/invoices/create").AssertOK().AssertProp("account.tax_number_due", false)
	if _, err := db.Table("companies").WhereEq("account_id", account.ID).Update(client.Context(), db.Values{"identities": db.NewJSON(models.Identities{{Type: "registration", Code: "HRB 1234"}})}); err != nil {
		t.Fatal(err)
	}
	client.Get("/invoices/create").AssertOK().AssertProp("account.tax_number_due", true)
	if _, err := db.Table("companies").WhereEq("account_id", account.ID).Update(client.Context(), db.Values{"vat_no": "DE111111125"}); err != nil {
		t.Fatal(err)
	}
	client.Get("/invoices/create").AssertOK().AssertProp("account.tax_number_due", false)
	for _, country := range []string{"CZ", "US"} {
		other, account := ownerClient(t)
		companyIn(t, other, account, country)
		other.Get("/invoices/create").AssertOK().AssertProp("account.tax_number_due", false)
	}
}

func TestAGermanInvoiceWithoutATaxNumberIsIssuedButNotExportedAsAnEInvoice(t *testing.T) {
	client, account := ownerClient(t)
	buyer := germanCompany(t, client, account)
	if _, err := db.Table("companies").WhereEq("account_id", account.ID).Update(client.Context(), db.Values{"identities": db.NewJSON(models.Identities{})}); err != nil {
		t.Fatal(err)
	}
	form := invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "PO-5", "lines": []any{line("Beratung", "1", "100", "0")}})
	client.Get("/invoices/create").AssertOK().AssertProp("account.tax_number_due", true).AssertPropMissing("account.tax_number_due_context")
	inv := issue(t, client, form)
	client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "draft": false, "total": "100"})
	for _, format := range []string{"xrechnung", "zugferd", "peppol-ubl"} {
		client.GetJSON("/invoices/"+itoa(inv.ID)+"/exports/"+format).AssertStatus(http.StatusUnprocessableEntity).
			AssertJSONPath("fault", "SUPPLIER_TAX_NUMBER_REQUIRED").AssertJSONMissingPath("context")
	}
	client.NewBrowser().Get("/public/invoices/"+inv.Token).AssertOK().AssertProp("exportFormats", []any{})
	assertFlashedError(submit(t, client.From("/exports/create"), http.MethodPost, "/exports", map[string]any{"kind": "invoices", "format": "xrechnung.zip", "ids": []int64{inv.ID}}).
		AssertRedirectBackWithErrors("format"), "EINVOICE_NONE_CONVERTIBLE")
	if _, err := db.Table("companies").WhereEq("account_id", account.ID).Update(client.Context(), db.Values{"vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	client.Get("/invoices/create").AssertOK().AssertProp("account.tax_number_due", true).AssertProp("account.tax_number_due_context", "vat_id")
	form["lines"] = []any{line("Beratung", "1", "100", "19")}
	vat := issue(t, client, form)
	client.GetJSON("/invoices/"+itoa(vat.ID)+"/exports/xrechnung").AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("fault", "SUPPLIER_TAX_NUMBER_REQUIRED").AssertJSONPath("context", "vat_id")
	invoicePage(client, vat.ID).AssertProp("eInvoiceBlocked", map[string]any{"context": "vat_id"})
	invoicePage(client, inv.ID).AssertProp("eInvoiceBlocked", map[string]any{})
	client.AssertDatabaseCount("invoices", 2)
}

func TestAnInvoiceIssuedWithoutATaxNumberStaysBlockedFromEInvoices(t *testing.T) {
	client, account := ownerClient(t)
	buyer := germanCompany(t, client, account)
	form := invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "PO-6", "lines": []any{line("Beratung", "1", "100", "0")}})
	with := issue(t, client, form)
	if _, err := db.Table("companies").WhereEq("account_id", account.ID).Update(client.Context(), db.Values{"identities": db.NewJSON(models.Identities{})}); err != nil {
		t.Fatal(err)
	}
	without := issue(t, client, form)
	invoicePage(client, without.ID).AssertProp("eInvoiceBlocked", map[string]any{})
	paid := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "PO-7", "document_type": "proforma", "proforma_followup": "final_invoice_paid", "lines": []any{line("Anzahlung", "1", "100", "0")}}))
	onInvoice(t, client, http.MethodPost, paid.ID, "/payments", map[string]any{"paid_on": "2026-11-03", "amount": "100"}).AssertProp("invoice.status", "paid")
	finals := related(t, client, paid.ID, "invoice")
	if len(finals) != 1 {
		t.Fatalf("final invoices: %v", finals)
	}
	client.AssertDatabaseHas("invoices", db.Values{"id": finals[0], "draft": false, "proforma_id": paid.ID, "status": "paid"})
	invoicePage(client, finals[0]).AssertProp("eInvoiceBlocked", map[string]any{})
	invoicePage(client, with.ID).AssertProp("eInvoiceBlocked", nil)
	if _, err := db.Table("companies").WhereEq("account_id", account.ID).Update(client.Context(), db.Values{"identities": db.NewJSON(models.Identities{{Type: "de-tax-number", Code: "21/815/08150"}})}); err != nil {
		t.Fatal(err)
	}
	invoicePage(client, without.ID).AssertProp("account.tax_number_due", false).AssertProp("eInvoiceBlocked", map[string]any{})
	invoicePage(client, with.ID).AssertProp("eInvoiceBlocked", nil)
	client.GetJSON("/invoices/"+itoa(without.ID)+"/exports/xrechnung").AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("fault", "SUPPLIER_TAX_NUMBER_REQUIRED")
	czech, _ := ownerClient(t)
	cz := issue(t, czech, invoiceForm(asseco(t, czech).ID, nil))
	invoicePage(czech, cz.ID).AssertProp("eInvoiceBlocked", nil)
}

func TestARecurringGermanInvoiceIsCheckedAsIssuedWhenSavedActiveOrResumed(t *testing.T) {
	client, account := ownerClient(t)
	buyer := germanCompany(t, client, account)
	if _, err := db.Table("companies").WhereEq("account_id", account.ID).Update(client.Context(), db.Values{"identities": db.NewJSON(models.Identities{})}); err != nil {
		t.Fatal(err)
	}
	invalidVatID := func(vatNo any) {
		t.Helper()
		if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"vat_no": vatNo}); err != nil {
			t.Fatal(err)
		}
	}
	form := recurringForm(buyer.ID, map[string]any{"currency": "EUR"})
	invalidVatID("DE123")
	assertFlashedError(submit(t, client.From("/generators/create"), http.MethodPost, "/generators", form).AssertRedirect("/generators/create"), "CONTACT_VAT_ID_INVALID")
	client.AssertDatabaseCount("generators", 0)
	saveGenerator(t, client, generatorForm(buyer.ID, map[string]any{"currency": "EUR"}))
	client.AssertDatabaseCount("generators", 1)
	invalidVatID(nil)
	template := saveGenerator(t, client, form)
	path := "/generators/" + itoa(template.ID)
	client.AssertDatabaseHas("generators", db.Values{"id": template.ID, "recurring": true, "active": true})
	onGenerator(t, client, http.MethodPost, template.ID, "/pause", "GENERATOR_PAUSED")
	invalidVatID("DE123")
	form["name"] = "Pausiert"
	submit(t, client.From(path+"/edit"), http.MethodPut, path, form).AssertRedirect(path)
	client.AssertDatabaseHas("generators", db.Values{"id": template.ID, "name": "Pausiert", "active": false})
	assertFlashedError(submit(t, client.From(path), http.MethodDelete, path+"/pause", nil).AssertRedirect(path), "CONTACT_VAT_ID_INVALID")
	client.AssertDatabaseHas("generators", db.Values{"id": template.ID, "active": false})
	invalidVatID(nil)
	onGenerator(t, client, http.MethodDelete, template.ID, "/pause", "GENERATOR_RESUMED")
	client.AssertDatabaseHas("generators", db.Values{"id": template.ID, "active": true})
}

func TestOnlyGermanCompaniesStoreASteuernummer(t *testing.T) {
	client, account := ownerClient(t)
	steuernummer := []any{map[string]any{"type": "de-tax-number", "code": "21/815/08150"}}
	confirmPassword(t, client)
	submit(t, client, http.MethodPut, "/settings/company", companyForm(map[string]any{"identities": steuernummer})).AssertInvalid("identities.0.type")
	client.AssertDatabaseMissing("companies", db.Values{"account_id": account.ID, "identities": db.NewJSON(models.Identities{{Type: "de-tax-number", Code: "21/815/08150"}})})
	companyIn(t, client, account, "DE")
	saveCompany(t, client, map[string]any{"country": "DE", "vat_mode": "non_vat_payer", "vat_no": nil, "identities": steuernummer})
	client.AssertDatabaseHas("companies", db.Values{"account_id": account.ID, "identities": db.NewJSON(models.Identities{{Type: "de-tax-number", Code: "21/815/08150"}})})
}

func TestAGermanSmallBusinessInvoiceRecordsItsExemptionWhenIssued(t *testing.T) {
	client, buyer := germanSeller(t)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Beratung", "1", "100", "0")}}))
	if html := client.Get("/invoices/" + itoa(inv.ID) + "/html").AssertOK().Body; !strings.Contains(html, "Steuerfrei als Kleinunternehmer gemäß § 19 UStG.") {
		t.Error("the invoice lacks the § 19 statement")
	}
	exempt, err := db.Table("invoices").WhereEq("id", inv.ID).WhereJSONContains("supplier", map[string]any{"small_business": true}).Exists(client.Context())
	if err != nil || !exempt {
		t.Errorf("the supplier snapshot lacks the exemption: %v", err)
	}
}

func TestGermanSmallBusinessKeepsItsVatIDWithoutChargingVAT(t *testing.T) {
	client, _ := ownerClient(t)
	form := map[string]any{"name": "Firma DE", "country": "DE", "vat_mode": "non_vat_payer", "vat_no": "DE111111125"}
	submit(t, client, http.MethodPost, "/settings/accounts", form).AssertRedirect("/dashboard").AssertProp("account.tax_number_due", false)
	client.Get("/settings/company").AssertOK().AssertProp("company.vat_no", "DE111111125")
	form["vat_no"] = "DE123"
	confirmPassword(t, client)
	submit(t, client, http.MethodPut, "/settings/company", companyForm(form)).AssertInvalid("vat_no")
	client.Get("/settings/company").AssertOK().AssertProp("company.vat_no", "DE111111125")
	form["vat_no"] = "DE111111125"
	saveCompany(t, client, form)
	client.Get("/settings/company").AssertOK().AssertProp("company.vat_no", "DE111111125").AssertProp("company.vat_payer", false)
	buyer := addContact(t, client, map[string]any{"name": "Kunde AG", "country": "DE"})
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Beratung", "1", "1800", "0")}}))
	html := client.Get("/invoices/" + itoa(inv.ID) + "/html").AssertOK().Body
	if !strings.Contains(html, "DE111111125") || !strings.Contains(html, "§ 19 UStG") {
		t.Error("invoice must include both the seller VAT ID and the small-business exemption")
	}
}

func TestFederalRecipientRequiresRoutingAndResetsConsentForANewAddress(t *testing.T) {
	s := newInvoicesAPI(t)
	for _, field := range []string{"pdf_consent", "federal_recipient", "federal_references_required"} {
		assertAPIError(s.api.PatchJSON(s.path("/contacts/"+itoa(s.buyer.ID)), map[string]any{field: true}), http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED")
		s.web.AssertDatabaseHas("contacts", db.Values{"id": s.buyer.ID, field: false})
	}
	buyer := germanCompany(t, s.web, s.account)
	path := s.path("/contacts/" + itoa(buyer.ID))
	patch := func(fields map[string]any) {
		t.Helper()
		s.api.PatchJSON(path, fields).AssertOK()
	}
	patch(map[string]any{"federal_recipient": true, "pdf_consent": true})
	s.web.AssertDatabaseHas("contacts", db.Values{"id": buyer.ID, "pdf_consent": true, "federal_recipient": true})
	patch(map[string]any{"email": "new@example.org"})
	s.web.AssertDatabaseHas("contacts", db.Values{"id": buyer.ID, "pdf_consent": false, "federal_recipient": true})
	export := func(reference, method string) string {
		inv := issue(t, s.web, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "payment_method": method, "order_number": reference, "lines": []any{line("Design", "1", "180", "0")}}))
		return "/invoices/" + itoa(inv.ID) + "/exports/"
	}
	valid := export("991-12345-73", "bank")
	reject := func(url, fault string) {
		t.Helper()
		s.web.GetJSON(url).AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("fault", fault)
	}
	reject(valid+"peppol-ubl", "DE_FEDERAL_FORMAT")
	patch(map[string]any{"federal_references_required": true})
	reject(valid+"xrechnung", "DE_FEDERAL_REFERENCES")
	patch(map[string]any{"federal_references_required": false})
	reject(export("991-12345-73", "cash")+"xrechnung", "DE_FEDERAL_PAYMENT")
	for _, ref := range []string{"PO-77", "991-12345-74", "04011000-1234512345-06", "9911-2345-73", "991123-70", "9911234-97", "9911234567-16", "99112345678-30"} {
		reject(export(ref, "bank")+"xrechnung", "DE_FEDERAL_LEITWEG_ID")
	}
	validRoutes := map[string]string{}
	for _, ref := range []string{"991-35", "99112-67", "99112345-73", "991123456-24", "991123456789-70"} {
		validRoutes[ref] = export(ref, "bank") + "xrechnung"
	}
	if _, err := db.Table("companies").WhereEq("account_id", s.account.ID).Update(s.web.Context(), db.Values{"email": nil}); err != nil {
		t.Fatal(err)
	}
	reject(export("992-AZ-85", "bank")+"xrechnung", "DE_FEDERAL_EMAIL")
	s.web.AssertDatabaseMissing("document_archive", db.Values{"kind": "rendered"})
	for ref, url := range validRoutes {
		if !strings.Contains(s.web.Get(url).AssertOK().Body, "<cbc:BuyerReference>"+ref+"</cbc:BuyerReference>") {
			t.Errorf("missing federal route %s", ref)
		}
	}
	xml := s.web.Get(valid + "xrechnung").AssertOK().Body
	for _, want := range []string{"<cbc:BuyerReference>991-12345-73</cbc:BuyerReference>", "DE89370400440532013000", "<cbc:DueDate>", "anna@muster.example"} {
		if !strings.Contains(xml, want) {
			t.Errorf("federal invoice lacks %s", want)
		}
	}
}
