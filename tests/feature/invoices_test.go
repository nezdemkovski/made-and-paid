package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
)

type invoiceView struct {
	ID               int64   `json:"id"`
	Number           *string `json:"number"`
	PaymentReference *string `json:"payment_reference"`
	Draft            bool    `json:"draft"`
	Status           string  `json:"status"`
	DisplayStatus    string  `json:"display_status"`
	Total            string  `json:"total"`
	Token            string  `json:"token"`
	Client           struct {
		Name string `json:"name"`
	} `json:"client"`
}

func line(name, quantity, price, vat string) map[string]any {
	return map[string]any{"name": name, "quantity": quantity, "unit_price": price, "vat_rate": vat, "unit_name": "ks"}
}

func invoiceForm(contactID int64, overrides map[string]any) map[string]any {
	form := map[string]any{
		"contact_id": contactID,
		"issued_on":  "2026-11-02",
		"lines":      []any{line("Vývoj", "2.5", "123.456", "21")},
	}
	for k, v := range overrides {
		form[k] = v
	}
	return form
}

func issue(t *testing.T, client *laraveltest.Client, form map[string]any) invoiceView {
	t.Helper()
	return issued(t, client, form).Prop[invoiceView]("invoice")
}

func issued(t *testing.T, client *laraveltest.Client, form map[string]any) *webtest.Response {
	t.Helper()
	return submit(t, client, http.MethodPost, "/invoices", form).
		AssertRedirectContains("/invoices/").AssertInertia("Invoices/Show").AssertFlash("toast.code", "INVOICE_CREATED")
}

func invoicePage(client *laraveltest.Client, id int64) *webtest.Response {
	return client.Get("/invoices/" + itoa(id)).AssertOK().AssertInertia("Invoices/Show")
}

func invoiceList(client *laraveltest.Client, query string) *webtest.Response {
	return client.Get("/invoices" + query).AssertOK().AssertInertia("Invoices/Index")
}

func onInvoice(t *testing.T, client *laraveltest.Client, method string, id int64, path string, body any) *webtest.Response {
	t.Helper()
	return submit(t, client, method, "/invoices/"+itoa(id)+path, body).AssertRedirect("/invoices/" + itoa(id)).AssertInertia("Invoices/Show")
}

func formQuery(form map[string]any) string {
	values := url.Values{}
	var add func(key string, v any)
	add = func(key string, v any) {
		switch v := v.(type) {
		case map[string]any:
			for k, sub := range v {
				add(key+"["+k+"]", sub)
			}
		case []any:
			for i, sub := range v {
				add(fmt.Sprintf("%s[%d]", key, i), sub)
			}
		case []int64:
			for i, sub := range v {
				add(fmt.Sprintf("%s[%d]", key, i), sub)
			}
		default:
			values.Set(key, fmt.Sprint(v))
		}
	}
	for k, v := range form {
		add(k, v)
	}
	return values.Encode()
}

func lookUpOnForm(client *laraveltest.Client, path, prop string, form map[string]any) *webtest.Response {
	if prop == "preview" || prop == "discount" {
		page := asInertia(client).Get(path).AssertOK().AssertPropMissing(prop).JSON[struct {
			Component string `json:"component"`
		}]()
		return asInertia(client).WithHeader("X-Inertia-Partial-Component", page.Component).WithHeader("X-Inertia-Partial-Data", prop).PostJSON(path, form).AssertOK()
	}
	return client.Get(path + "?" + formQuery(form)).AssertOK().AssertPropMissing(prop).ReloadOnly(prop)
}

func becomeVatPayer(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	saveCompany(t, client, map[string]any{"vat_mode": "vat_payer", "identities": ico("87654326"), "vat_no": "CZ87654326"})
}

func asseco(t *testing.T, client *laraveltest.Client) contact {
	page := client.Get("/contacts/create").AssertOK()
	types := page.Prop[map[string][]struct {
		Key string `json:"key"`
	}]("identityTypes")
	kinds, ok := types[page.Prop[string]("account.country")]
	if !ok {
		kinds = types["*"]
	}
	registration := models.Identities{{Type: kinds[0].Key, Code: "24680133"}}
	return addContact(t, client, map[string]any{"name": "Asseco Central Europe, a.s.", "identities": registration, "vat_no": "CZ24680133", "street": "Třebohostická 5", "city": "Praha", "zip": "100 00"})
}

func TestAForeignInvoiceRequiresAnEnteredOrFixedExchangeRate(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	form := invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Service", "1", "10", "0")}})
	submit(t, client.From("/invoices/create"), http.MethodPost, "/invoices", form).AssertRedirectBackWithErrors("exchange_rate")
	client.AssertDatabaseCount("invoices", 0)
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "EUR", "rate": "25"}).AssertRedirect("/settings/exchange-rates")
	issued(t, client, form).AssertProp("invoice.total_local", "250.00")
	form["exchange_rate"] = "1"
	issued(t, client, form).AssertProp("invoice.total_local", "10.00")
}

func TestAnInvoiceIsNumberedSnapshotsItsPartiesAndIsCalculated(t *testing.T) {
	client, account := ownerClient(t)
	buyer := asseco(t, client)

	inv := issued(t, client, invoiceForm(buyer.ID, nil)).
		AssertProp("invoice.number", "2026-0001").
		AssertProp("invoice.payment_reference", "20260001").
		AssertProp("invoice.status", "open").
		AssertProp("invoice.due_on", "2026-11-16").
		AssertProp("invoice.supplier.name", account.Name).
		AssertProp("invoice.client.name", "Asseco Central Europe, a.s.").
		AssertProp("invoice.client.identities.0.code", "24680133").
		AssertProp("invoice.lines.0.vat_rate", "0").
		AssertProp("invoice.subtotal", "308.64").
		AssertProp("invoice.total", "308.64").
		AssertProp("invoice.line_summaries.0.amount", "308.64").
		AssertProp("invoice.actions.pay", true).
		Prop[invoiceView]("invoice")

	submit(t, client, http.MethodPut, "/contacts/"+itoa(buyer.ID), map[string]any{"name": "Asseco přejmenovaná", "type": "customer"}).AssertRedirect("/contacts/" + itoa(buyer.ID))
	invoicePage(client, inv.ID).AssertProp("invoice.client.name", "Asseco Central Europe, a.s.")
	issue(t, client, invoiceForm(buyer.ID, nil))
	invoiceList(client, "?q=0002").AssertProp("invoices.total", 1).AssertProp("invoices.data.0.number", "2026-0002").AssertProp("filters.q", "0002").
		AssertProp("filters.filter", "all").AssertProp("filters.sort", "issued")
	invoiceList(client, "?filter=paid&sort=due").AssertProp("filters.filter", "paid").AssertProp("filters.sort", "due")
}

func TestAVatPayersInvoiceHasVatPerRate(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	buyer := asseco(t, client)

	issued(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{
		line("Služba A", "3", "1000", "21"), line("Služba B", "2", "250.555", "12"), line("Kniha", "1", "99.9", "0"), line("Sleva", "1", "-100", "21"),
	}})).
		AssertProp("invoice.subtotal", "3501.01").
		AssertProp("invoice.vat_total", "669.13").
		AssertProp("invoice.total", "4170.14").
		AssertProp("invoice.vat_rows.0.rate", "21").
		AssertProp("invoice.vat_rows.0.base", "2900.00").
		AssertProp("invoice.vat_rows.0.vat", "609.00").
		AssertProp("invoice.vat_rows.1.rate", "12").AssertProp("invoice.vat_rows.1.vat", "60.13")
}

func TestADraftNeedsNoClientAndIsNumberedWhenIssued(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)

	draft := issued(t, client, map[string]any{"draft": true, "issued_on": "2026-11-02", "lines": []any{}}).
		AssertProp("invoice.number", nil).AssertProp("invoice.display_status", "draft").Prop[invoiceView]("invoice")
	submit(t, client.From("/invoices/create"), http.MethodPost, "/invoices", map[string]any{"issued_on": "2026-11-02", "lines": []any{}}).
		AssertRedirectBackWithErrors("contact_id")
	client.AssertDatabaseCount("invoices", 1)

	submit(t, client, http.MethodPut, "/invoices/"+itoa(draft.ID), invoiceForm(buyer.ID, map[string]any{"draft": false})).
		AssertRedirect("/invoices/"+itoa(draft.ID)).AssertFlash("toast.code", "INVOICE_SAVED").
		AssertProp("invoice.number", "2026-0001").AssertProp("invoice.draft", false)
}

func TestAChosenNumberMustBeFree(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	issue(t, client, invoiceForm(buyer.ID, map[string]any{"number": "FA-7"}))

	submit(t, client.From("/invoices/create"), http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"number": "FA-7"})).
		AssertRedirectBackWithErrors("number")
	client.AssertDatabaseCount("invoices", 1)
	issued(t, client, invoiceForm(buyer.ID, nil)).AssertProp("invoice.number", "2026-0001")
}

func TestAContactsFixedPaymentReferenceIsUsed(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := addContact(t, client, map[string]any{"name": "Stálý odběratel", "payment_reference": "777"})

	issue(t, client, invoiceForm(buyer.ID, nil))
	invoiceList(client, "?filter=unpaid").AssertProp("invoices.data.0.number", "2026-0001")
	client.AssertDatabaseHas("invoices", db.Values{"number": "2026-0001", "payment_reference": "777"})
}

func TestAForeignCurrencyInvoiceKeepsItsRateAndLocalTotal(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)

	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "exchange_rate": "25.03", "lines": []any{line("Vývoj", "3", "33.333", "0")}}))
	invoicePage(client, inv.ID).AssertProp("invoice.total", "100.00").AssertProp("invoice.total_local", "2503.00").AssertProp("invoice.exchange_rate", "25.030000")
	czk := issue(t, client, invoiceForm(buyer.ID, map[string]any{"exchange_rate": "25.03"}))
	invoicePage(client, czk.ID).AssertProp("invoice.exchange_rate", "1.000000")
}

func TestThePreviewCalculatesWithoutStoringOrNumbering(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)

	lookUpOnForm(client, "/invoices/create", "preview", invoiceForm(buyer.ID, map[string]any{"round_total": true})).
		AssertProp("preview.subtotal", "308.64").AssertProp("preview.rounding", "0.36").AssertProp("preview.total", "309.00").
		AssertProp("preview.line_amounts.0", "308.64").AssertProp("preview.due_on", "2026-11-16").AssertPropMissing("values")

	client.AssertDatabaseCount("invoices", 0)
	issued(t, client, invoiceForm(buyer.ID, nil)).AssertProp("invoice.number", "2026-0001")
}

func TestThePreviewOfAnEditedInvoiceKeepsItsOwnFigures(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	edit := "/invoices/" + itoa(inv.ID) + "/edit"

	client.Get(edit).AssertOK().AssertInertia("Invoices/Edit").AssertProp("invoice.number", "2026-0001").AssertProp("currencies.0", "CZK")
	lookUpOnForm(client, edit, "preview", invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Víc", "2", "100", "0")}})).
		AssertProp("preview.total", "200.00").AssertProp("preview.due_on", "2026-11-16")
	alien := addContact(t, stranger(client), map[string]any{"name": "Cizí"})
	lookUpOnForm(client, edit, "preview", map[string]any{"issued_on": "2026-11-02", "contact_id": alien.ID, "lines": []any{}}).
		AssertProp("preview.error.code", "CLIENT_NOT_FOUND")
	invalid := lookUpOnForm(client, edit, "preview", map[string]any{"issued_on": "2. 11. 2026", "lines": []any{}}).AssertProp("preview.error.code", "DOCUMENT_INVALID")
	if messages := invalid.Prop[[]string]("preview.errors.issued_on"); len(messages) != 1 {
		t.Fatalf("issued_on errors: %v", messages)
	}
	client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "total": "308.64"})

	assertErrorPage(stranger(client).Get(edit), http.StatusNotFound)
}

func TestTheFormLooksUpTheNextNumberTaxDocumentsAndStock(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	issue(t, client, invoiceForm(buyer.ID, nil))

	lookUpOnForm(client, "/invoices/create", "nextNumber", map[string]any{"issued_on": "2026-12-03"}).
		AssertProp("nextNumber.number", "2026-0002").AssertProp("nextNumber.payment_reference", "20260002")
	lookUpOnForm(client, "/invoices/create", "nextNumber", map[string]any{"document_type": "proforma", "issued_on": "2027-01-05"}).
		AssertProp("nextNumber.number", "1-2027-0001")
	alienSeries := seriesOf(stranger(client), "invoice")[0]
	lookUpOnForm(client, "/invoices/create", "nextNumber", map[string]any{"number_series_id": alienSeries.ID}).
		AssertProp("nextNumber.error.code", "NUMBER_SERIES_NOT_FOUND")
	lookUpOnForm(client, "/invoices/create", "unsettledTaxDocuments", map[string]any{}).AssertProp("unsettledTaxDocuments", []any{})
	lookUpOnForm(client, "/invoices/create", "inventorySuggestions", map[string]any{"line_search": "nic"}).AssertProp("inventorySuggestions", []any{})
	item := addStock(t, client, "SR-1", map[string]any{"quantity": "4"})
	addStock(t, stranger(client), "SR-2", nil)
	lookUpOnForm(client, "/invoices/create", "inventorySuggestions", map[string]any{"line_search": "SR"}).
		AssertProp("inventorySuggestions.0.id", item.ID).AssertProp("inventorySuggestions.0.track_quantity", true).AssertPropCount("inventorySuggestions", 1)
}

func TestInvoicesAreFilteredAndOtherAccountsAreHidden(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	client.TravelTo(day(t, "2026-12-03"))
	issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-11-02"}))
	issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-01"}))
	issue(t, client, map[string]any{"draft": true, "issued_on": "2026-12-01", "lines": []any{}})
	foreign := stranger(client)
	other := addContact(t, foreign, map[string]any{"name": "Cizí odběratel"})
	alien := issue(t, foreign, invoiceForm(other.ID, nil))

	invoiceList(client, "").AssertProp("invoices.total", 2).AssertProp("invoices.data.0.issued_on", "2026-12-01")
	invoiceList(client, "?filter=overdue").AssertProp("invoices.total", 1).AssertProp("invoices.data.0.overdue_days", 17)
	invoiceList(client, "?filter=drafts").AssertProp("invoices.total", 1)
	invoiceList(client, "?sort=issued&order=asc").AssertProp("invoices.data.0.issued_on", "2026-11-02")
	assertErrorPage(client.Get("/invoices/"+itoa(alien.ID)), http.StatusNotFound)
	assertErrorPage(client.Get("/invoices/"+itoa(alien.ID)+"/edit"), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPut, "/invoices/"+itoa(alien.ID), invoiceForm(buyer.ID, nil)), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodDelete, "/invoices/"+itoa(alien.ID), nil), http.StatusNotFound)
	invoicePage(foreign, alien.ID).AssertProp("invoice.deleted_at", nil)
	invoiceList(client, "?filter=nonsense").AssertProp("invoices.total", 2)
}

func TestADeletedInvoiceGoesToTheTrashAndALockedOneCannotChange(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	gone := issue(t, client, invoiceForm(buyer.ID, nil))
	locked := issue(t, client, invoiceForm(buyer.ID, nil))
	db.Table("invoices").WhereEq("id", locked.ID).Update(client.Context(), db.Values{"locked_at": db.Raw("now()")})

	submit(t, client, http.MethodDelete, "/invoices/"+itoa(gone.ID), nil).AssertRedirect("/invoices").AssertFlash("toast.code", "INVOICE_TRASHED")
	invoiceList(client, "").AssertProp("invoices.total", 1)
	client.Get("/invoices/"+itoa(gone.ID)+"/edit").AssertRedirect("/invoices/"+itoa(gone.ID)).AssertInertia("Invoices/Show").AssertFlash("error.code", "INVOICE_DELETED")
	client.Get("/invoices/"+itoa(locked.ID)+"/edit").AssertRedirect("/invoices/"+itoa(locked.ID)).AssertInertia("Invoices/Show").AssertFlash("error.code", "INVOICE_LOCKED")
	from := client.From("/invoices/" + itoa(gone.ID))
	assertFlashedError(submit(t, from, http.MethodPut, "/invoices/"+itoa(gone.ID), invoiceForm(buyer.ID, nil)), "INVOICE_DELETED")
	from = client.From("/invoices/" + itoa(locked.ID))
	assertFlashedError(submit(t, from, http.MethodPut, "/invoices/"+itoa(locked.ID), invoiceForm(buyer.ID, nil)), "INVOICE_LOCKED")
	assertFlashedError(submit(t, from, http.MethodDelete, "/invoices/"+itoa(locked.ID), nil), "INVOICE_LOCKED").AssertInertia("Invoices/Show")
	invoicePage(client, locked.ID).AssertProp("invoice.actions.edit", false).AssertProp("invoice.actions.delete", false)
}

func TestANewInvoiceStartsFromTheSettingsOrACopy(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)

	client.Get("/invoices/create").AssertOK().AssertInertia("Invoices/Create").
		AssertProp("values.issued_on", "2026-12-03").AssertProp("values.due", 14).AssertProp("values.currency", "CZK").
		AssertProp("values.document_type", "invoice").AssertProp("values.lines.0.quantity", "1").AssertProp("values.lines.0.vat_rate", "0").
		AssertProp("contacts.0.name", "Asseco Central Europe, a.s.").AssertProp("documentTypes.1", "proforma").AssertPropMissing("preview")
	client.Get("/invoices/create?proforma=true&contact_id="+itoa(buyer.ID)).AssertProp("values.document_type", "proforma").AssertProp("values.contact_id", buyer.ID)

	src := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "exchange_rate": "25"}))
	client.Get("/invoices/create?from="+itoa(src.ID)).AssertProp("values.currency", "EUR").AssertProp("values.lines.0.name", "Vývoj").
		AssertProp("values.contact_id", buyer.ID).AssertProp("values.issued_on", "2026-12-03")
	assertErrorPage(stranger(client).Get("/invoices/create?from="+itoa(src.ID)), http.StatusNotFound)
}

func TestAVatPayersDocumentGOBLRefusesIsInvalid(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	bad := addContact(t, client, map[string]any{"name": "Špatné DIČ"})
	if _, err := db.Table("contacts").WhereEq("id", bad.ID).Update(client.Context(), db.Values{"vat_no": "CZ123"}); err != nil {
		t.Fatal(err)
	}

	assertFlashedError(submit(t, client.From("/invoices/create"), http.MethodPost, "/invoices", invoiceForm(bad.ID, nil)).
		AssertRedirect("/invoices/create"), "CONTACT_VAT_ID_INVALID").AssertFlashMissing("error.context")
	client.PostJSON("/invoices", invoiceForm(bad.ID, nil)).AssertUnprocessable().AssertJSONPath("code", "DOCUMENT_INVALID").
		AssertJSONPath("fault", "CONTACT_VAT_ID_INVALID").AssertJSONPath("errors.client_vat_no.0", "tax identity code for CZ must be 8, 9 or 10 digits").
		AssertJSONMissingPath("context")
	client.AssertDatabaseCount("invoices", 0)
	issue(t, client, invoiceForm(bad.ID, map[string]any{"draft": true}))
}

func TestInvoicesNeedTheInvoicesSection(t *testing.T) {
	client, account := ownerClient(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))

	reader := joined(client, account, models.RoleRead)
	invoicePage(reader, inv.ID)
	assertErrorPage(submit(t, reader, http.MethodPost, "/invoices", invoiceForm(buyer.ID, nil)), http.StatusForbidden)
	assertErrorPage(submit(t, reader, http.MethodPost, "/invoices/"+itoa(inv.ID)+"/paid", nil), http.StatusForbidden)
	client.AssertDatabaseCount("invoices", 1)
	invoicePage(client, inv.ID).AssertProp("invoice.status", "open")
	accountant := joined(client, account, models.RoleAccountant)
	invoiceList(accountant, "")
}

func TestLongInvoicePreviewsMatchTheIssuedDocument(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	for _, size := range []int{1, 100, 500} {
		lines := make([]any, size)
		for i := range lines {
			lines[i] = line("Service", "1", "1.25", "0")
		}
		form := invoiceForm(buyer.ID, map[string]any{"lines": lines})
		preview := func() string {
			return lookUpOnForm(client, "/invoices/create", "preview", form).Prop[string]("preview.total")
		}
		before := preview()
		lines[size-1] = line("Updated service", "1", "22.90", "0")
		after := preview()
		if before == after || after != issue(t, client, form).Total {
			t.Errorf("%d lines: preview %s then %s did not track the saved amount", size, before, after)
		}
	}
	client.AssertDatabaseCount("invoices", 3)
}
