package feature_test

import (
	"fmt"
	"net/http"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type formContact struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type formAccount struct {
	ID int64 `json:"id"`
}

func TestDocumentFormsKnowTheAccountsVatStatusRatesAndLineDefaults(t *testing.T) {
	client, account := ownerClient(t)

	for _, path := range []string{"/invoices/create", "/estimates/create", "/expenses/create"} {
		client.Get(path).AssertOK().
			AssertProp("documentDefaults.vat_payer", false).AssertProp("documentDefaults.vat_mode", "non_vat_payer").
			AssertProp("documentDefaults.can_reverse_charge", false).
			AssertProp("vatRates", []int{21, 12, 0})
	}
	client.Get("/invoices/create").AssertProp("documentDefaults.charges_vat", false).AssertProp("documentDefaults.vat_rate", 0).
		AssertProp("values.lines.0.vat_rate", "0")
	client.Get("/estimates/create").AssertProp("documentDefaults.charges_vat", true).AssertProp("documentDefaults.vat_rate", 0).
		AssertProp("values.lines.0.vat_rate", "0")
	client.Get("/expenses/create").AssertProp("documentDefaults.charges_vat", true).AssertProp("documentDefaults.vat_rate", 21).
		AssertProp("values.lines.0.vat_rate", "21")

	becomeVatPayer(t, client)
	if _, err := db.Table("document_settings").WhereEq("account_id", account.ID).Update(client.Context(), db.Values{"unit_name": "hod"}); err != nil {
		t.Fatal(err)
	}
	client.Get("/invoices/create").AssertProp("documentDefaults.vat_payer", true).AssertProp("documentDefaults.vat_mode", "vat_payer").
		AssertProp("documentDefaults.can_reverse_charge", true).AssertProp("documentDefaults.vat_rate", 21).
		AssertProp("documentDefaults.unit_name", "hod").AssertProp("values.lines.0.unit_name", "hod").AssertProp("values.lines.0.vat_rate", "21")
	client.Get("/estimates/create").AssertProp("documentDefaults.unit_name", "hod").AssertProp("documentDefaults.vat_rate", 21)
	client.Get("/expenses/create").AssertProp("documentDefaults.unit_name", "").AssertProp("documentDefaults.vat_rate", 21)

	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	client.Get("/invoices/"+itoa(inv.ID)+"/edit").AssertOK().AssertInertia("Invoices/Edit").
		AssertProp("documentDefaults.vat_payer", true).AssertProp("vatRates", []int{21, 12, 0})
}

func TestDocumentFormsListTheAccountsContactsWithWhatAPickFills(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	addContact(t, client, map[string]any{"name": "Beta", "due": 30, "currency": "EUR", "language": "en"})
	foreign := stranger(client)
	addContact(t, foreign, map[string]any{"name": "Alfa cizí"})

	client.Get("/invoices/create").AssertOK().
		AssertProp("contacts.0.id", buyer.ID).AssertProp("contacts.0.identities.0.code", "24680133").AssertProp("contacts.0.vat_no", "CZ24680133").
		AssertProp("contacts.0.street", "Třebohostická 5").AssertProp("contacts.0.city", "Praha").AssertProp("contacts.0.zip", "100 00").
		AssertProp("contacts.0.country", "CZ").AssertProp("contacts.0.due", nil).
		AssertProp("contacts.1.name", "Beta").AssertProp("contacts.1.due", 30).AssertProp("contacts.1.currency", "EUR").AssertProp("contacts.1.language", "en").
		AssertProp("contacts.1.vat_no", nil)
	for _, path := range []string{"/invoices/create", "/estimates/create"} {
		if got := client.Get(path).Prop[[]formContact]("contacts"); len(got) != 2 || got[0].Name != "Asseco Central Europe, a.s." {
			t.Fatalf("%s lists %+v", path, got)
		}
	}
	if got := foreign.Get("/invoices/create").Prop[[]formContact]("contacts"); len(got) != 1 || got[0].Name != "Alfa cizí" {
		t.Fatalf("the other account sees %+v", got)
	}
}

func TestTheContactPickerSearchesTheFirstTwentyCustomersOrSuppliers(t *testing.T) {
	client, _ := ownerClient(t)
	for i := range 21 {
		addContact(t, client, map[string]any{"name": fmt.Sprintf("Zákazník %02d", i), "email": fmt.Sprintf("z%02d@example.com", i)})
	}
	supplier := addContact(t, client, map[string]any{"name": "Dodavatel s.r.o.", "type": "supplier", "identities": ico("12345679")})
	both := addContact(t, client, map[string]any{"name": "Obojí a.s.", "type": "both"})
	addContact(t, stranger(client), map[string]any{"name": "Zákazník cizí", "type": "both"})

	all := client.Get("/invoices/create").AssertOK().AssertProp("contactsLimited", true).Prop[[]formContact]("contacts")
	if len(all) != 20 || all[0].Name != "Obojí a.s." {
		t.Fatalf("the invoice form lists %d contacts starting with %+v", len(all), all[0])
	}
	found := client.Get("/invoices/create?contact_query=z07@").AssertOK().AssertProp("contactsLimited", false).Prop[[]formContact]("contacts")
	if len(found) != 1 || found[0].Name != "Zákazník 07" {
		t.Fatalf("searching by email found %+v", found)
	}
	kept := client.Get("/invoices/create?contact_query=07&contact_selected=" + itoa(both.ID)).AssertOK().Prop[[]formContact]("contacts")
	if len(kept) != 2 || kept[0].ID != both.ID {
		t.Fatalf("the picked contact is not kept: %+v", kept)
	}

	suppliers := client.Get("/expenses/create").AssertOK().AssertProp("contactsLimited", false).Prop[[]formContact]("contacts")
	if len(suppliers) != 2 || suppliers[0].ID != supplier.ID || suppliers[1].ID != both.ID {
		t.Fatalf("the expense form lists %+v", suppliers)
	}
	byRegNo := client.Get("/expense-generators/create?contact_query=12345679").AssertOK().Prop[[]formContact]("contacts")
	if len(byRegNo) != 1 || byRegNo[0].ID != supplier.ID {
		t.Fatalf("the recurring expense form finds %+v", byRegNo)
	}
	if none := client.Get("/expenses/create?contact_query=Zákazník").AssertOK().Prop[[]formContact]("contacts"); len(none) != 0 {
		t.Fatalf("the expense form offers customers: %+v", none)
	}
	client.Get("/contacts/create?type=supplier").AssertOK().AssertProp("type", "supplier")
	client.Get("/contacts/create").AssertOK().AssertProp("type", "customer")
}

func TestDocumentFormsLabelNumberSeriesAndBankAccounts(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	issue(t, client, invoiceForm(buyer.ID, nil))
	addBankAccount(t, client, map[string]any{"name": "Fio", "currency": "CZK", "number": "2400123456/2010", "iban": "CZ6508000000192000145399"})
	foreign := stranger(client)
	addBankAccount(t, foreign, map[string]any{"name": "Cizí banka", "currency": "CZK"})

	client.Get("/invoices/create").AssertOK().
		AssertProp("numberSeries.0.type", "invoice").AssertProp("numberSeries.0.format", "#yyyy#-#dddd#").
		AssertProp("numberSeries.0.first", "2026-0001").AssertProp("numberSeries.0.next", "2026-0002").
		AssertProp("numberSeries.1.type", "proforma").AssertProp("numberSeries.1.next", "1-2026-0001").
		AssertProp("bankAccounts.0.name", "Fio").AssertProp("bankAccounts.0.number", "2400123456/2010").
		AssertProp("bankAccounts.0.iban", "CZ6508000000192000145399")
	if got := client.Get("/invoices/create").Prop[[]formAccount]("bankAccounts"); len(got) != 1 {
		t.Fatalf("bank accounts %+v", got)
	}
	client.Get("/estimates/create").AssertProp("numberSeries.0.type", "estimate").AssertProp("numberSeries.0.next", "NB2026-0001")
	client.Get("/expenses/create").AssertProp("numberSeries.0.type", "expense").AssertProp("numberSeries.0.next", "N20261201")

	e := record(t, client, expenseForm(buyer.ID, nil))
	expensePage(client, e.ID).AssertProp("expense.payment_accounts.0.number", "2400123456/2010").
		AssertProp("expense.payment_accounts.0.iban", "CZ6508000000192000145399").AssertProp("expense.payment_accounts.0.kind", "bank")
}

func TestDocumentFormsLookUpTheAccountsFixedExchangeRate(t *testing.T) {
	client, _ := ownerClient(t)
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "EUR", "rate": "24.355"}).AssertRedirect("/settings/exchange-rates")
	foreign := stranger(client)
	submit(t, foreign, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "USD", "rate": "22"}).AssertRedirect("/settings/exchange-rates")

	for _, path := range []string{"/invoices/create", "/estimates/create", "/expenses/create"} {
		lookUpOnForm(client, path, "exchangeRate", map[string]any{"rate_currency": "eur", "issued_on": "2026-12-03"}).
			AssertProp("exchangeRate.currency", "EUR").AssertProp("exchangeRate.rate", "24.355000").AssertProp("exchangeRate.fixed", true)
	}
	lookUpOnForm(client, "/invoices/create", "exchangeRate", map[string]any{"rate_currency": "USD"}).
		AssertProp("exchangeRate.rate", nil).AssertProp("exchangeRate.fixed", false)
	lookUpOnForm(client, "/invoices/create", "exchangeRate", map[string]any{"rate_currency": "CZK"}).
		AssertProp("exchangeRate.rate", "1").AssertProp("exchangeRate.fixed", false)
	lookUpOnForm(client, "/invoices/create", "exchangeRate", map[string]any{"rate_currency": "XYZ"}).
		AssertProp("exchangeRate.error.code", "CURRENCY_INVALID")
	lookUpOnForm(foreign, "/invoices/create", "exchangeRate", map[string]any{"rate_currency": "EUR"}).
		AssertProp("exchangeRate.rate", nil)
}

func TestTheFormsPreviewIgnoresTheDraftFlagItCarries(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)

	for _, draft := range []bool{true, false} {
		lookUpOnForm(client, "/invoices/create", "preview", invoiceForm(buyer.ID, map[string]any{"draft": draft})).AssertProp("preview.total", "308.64")
		lookUpOnForm(client, "/estimates/create", "preview", estimateForm(buyer.ID, map[string]any{"draft": draft})).AssertProp("preview.total", "8000.00")
		lookUpOnForm(client, "/expenses/create", "preview", expenseForm(buyer.ID, map[string]any{"draft": draft})).AssertProp("preview.total", "1000.00")
	}
	client.AssertDatabaseCount("invoices", 0)
	client.AssertDatabaseCount("estimates", 0)
	client.AssertDatabaseCount("expenses", 0)
}

func TestClearingTheContactInADraftInvoicePreviewSkipsTheStoredContact(t *testing.T) {
	var queries tests.QueryCounter
	client := tests.New(t, &queries)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	client = client.ActingAs(&user)
	buyer := asseco(t, client)
	invoice := issue(t, client, invoiceForm(buyer.ID, map[string]any{"draft": true}))
	path := "/invoices/" + itoa(invoice.ID) + "/edit"
	form := map[string]any{"issued_on": "2026-11-02", "lines": []any{line("Work", "1", "100", "0")}}
	preview := func() int {
		page := asInertia(client).WithHeader("X-Inertia-Partial-Component", "Invoices/Edit").WithHeader("X-Inertia-Partial-Data", "preview")
		before := queries.CountFrom("contacts")
		page.PostJSON(path, form).AssertProp("preview.total", "100.00")
		return queries.CountFrom("contacts") - before
	}
	if preview() == 0 {
		t.Error("omitting the contact lost the stored customer")
	}
	form["contact_id"] = nil
	if preview() != 0 {
		t.Error("the preview reloaded the customer after clearing it")
	}
	client.Get(path).AssertProp("values.contact_id", buyer.ID)
}

func TestDocumentFormsWorkOutADiscountPerVatRateOfTheirLines(t *testing.T) {
	client, _ := ownerClient(t)
	lines := []any{line("A", "2", "500", "21"), line("B", "1", "300", "12")}
	form := map[string]any{"discount_percent": "10", "lines": lines}

	lookUpOnForm(client, "/invoices/create", "discount", form).
		AssertProp("discount", []any{map[string]any{"name": "Sleva 10 %", "quantity": "1", "unit_name": "", "unit_price": "-130.00", "vat_rate": "0"}})

	becomeVatPayer(t, client)
	for _, path := range []string{"/invoices/create", "/estimates/create", "/generators/create"} {
		lookUpOnForm(client, path, "discount", form).
			AssertProp("discount.0.name", "Sleva 10 % (DPH 21 %)").AssertProp("discount.0.unit_price", "-100.00").AssertProp("discount.0.vat_rate", "21").
			AssertProp("discount.1.name", "Sleva 10 % (DPH 12 %)").AssertProp("discount.1.unit_price", "-30.00").AssertProp("discount.1.vat_rate", "12").
			AssertPropCount("discount", 2)
	}
	lookUpOnForm(client, "/invoices/create", "discount", map[string]any{"discount_percent": "15", "language": "en", "lines": []any{line("A", "1", "1000", "21")}}).
		AssertProp("discount.0.name", "Discount 15 %").AssertProp("discount.0.unit_price", "-150.00")
	lookUpOnForm(client, "/invoices/create", "discount", map[string]any{"discount_percent": "0", "lines": lines}).
		AssertProp("discount.error.code", "DISCOUNT_PERCENT_INVALID")
}

func TestDocumentFormsEditStartsFromTheStoredValues(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{
		"order_number": "OBJ-7", "due_on": "2026-12-24", "tags": []string{"web"}, "payment_reference": "777",
	}))
	client.Get("/invoices/"+itoa(inv.ID)+"/edit").AssertOK().
		AssertProp("values.contact_id", buyer.ID).AssertProp("values.number", "2026-0001").AssertProp("values.issued_on", "2026-11-02").
		AssertProp("values.order_number", "OBJ-7").AssertProp("values.payment_reference", "777").AssertProp("values.due_on", "2026-12-24").
		AssertProp("values.lines.0.name", "Vývoj").AssertProp("values.tags", []string{"web"}).AssertProp("values.attachments", []any{}).
		AssertProp("values.settlement", false).AssertProp("values.tax_document_ids", []any{}).
		AssertProp("values.proforma_followup", "final_invoice_paid")
	client.Get("/invoices/create").AssertOK().
		AssertProp("values.number", nil).AssertProp("values.due_on", nil).AssertProp("values.attachments", []any{}).
		AssertProp("values.tax_document_ids", []any{}).AssertProp("values.corrected_number", nil)

	est := offer(t, client, estimateForm(buyer.ID, map[string]any{"order_number": "OBJ-8", "tags": []string{"web"}}))
	client.Get("/estimates/"+itoa(est.ID)+"/edit").AssertOK().
		AssertProp("values.contact_id", buyer.ID).AssertProp("values.number", *est.Number).AssertProp("values.order_number", "OBJ-8").
		AssertProp("values.expires_on", "2026-12-02").AssertProp("values.lines.0.name", "Návrh loga").
		AssertProp("values.tags", []string{"web"}).AssertProp("values.attachments", []any{})
	client.Get("/estimates/create").AssertOK().
		AssertProp("values.number", nil).AssertPropMissing("values.expires_on").AssertProp("values.tags", []any{})

	exp := record(t, client, expenseForm(buyer.ID, map[string]any{"original_number": "FA-9", "private_note": "Interní", "tags": []string{"nájem"}}))
	client.Get("/expenses/"+itoa(exp.ID)+"/edit").AssertOK().
		AssertProp("values.contact_id", buyer.ID).AssertProp("values.number", *exp.Number).AssertProp("values.original_number", "FA-9").
		AssertProp("values.private_note", "Interní").AssertProp("values.lines.0.name", "Nájem").
		AssertProp("values.tags", []string{"nájem"}).AssertProp("values.attachments", []any{}).AssertProp("values.inbox_file_id", nil)
	client.Get("/expenses/create?duplicate_of="+itoa(exp.ID)).AssertOK().
		AssertProp("values.number", nil).AssertProp("values.private_note", nil).AssertProp("values.original_number", "FA-9").
		AssertProp("values.duplicate_number", *exp.Number).AssertProp("values.tags", []string{"nájem"})
}

func TestDocumentFormsShareSettingsAcrossRequestedProps(t *testing.T) {
	var queries tests.QueryCounter
	client := tests.New(t, &queries)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	client = client.ActingAs(&user)
	client.Get("/invoices/create").AssertOK()
	for _, path := range []string{"/invoices/create", "/estimates/create", "/expenses/create"} {
		settings, eet := queries.CountFrom("document_settings"), queries.CountFrom("eet_settings")
		client.Get(path).AssertOK().AssertProp("values.currency", "CZK")
		if got := queries.CountFrom("document_settings") - settings; got != 1 {
			t.Errorf("%s read document settings %d times, want one", path, got)
		}
		if got := queries.CountFrom("eet_settings") - eet; got > 1 || (path == "/expenses/create" && got > 0) {
			t.Errorf("%s made %d redundant EET reads", path, got)
		}
	}
}

func TestDocumentPagesOnlyLoadAttachmentsWithTheDocumentOrFormValues(t *testing.T) {
	var queries tests.QueryCounter
	client := tests.New(t, &queries)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	client = client.ActingAs(&user)
	buyer := asseco(t, client)
	invoice := issue(t, client, invoiceForm(buyer.ID, nil))
	estimate := offer(t, client, estimateForm(buyer.ID, nil))
	expense := record(t, client, expenseForm(buyer.ID, nil))
	for _, doc := range []struct {
		name string
		id   int64
	}{
		{"invoice", invoice.ID},
		{"estimate", estimate.ID},
		{"expense", expense.ID},
	} {
		path := "/" + doc.name + "s/" + itoa(doc.id)
		page := client.Get(path+"/edit").AssertOK().AssertProp(doc.name+".id", doc.id).AssertProp("values.contact_id", buyer.ID)
		before := queries.CountFrom("files")
		page.ReloadOnly(doc.name, "values").AssertOK().AssertProp(doc.name+".id", doc.id).AssertProp("values.contact_id", buyer.ID)
		if got := queries.CountFrom("files") - before; got != 1 {
			t.Errorf("%s edit reload loaded attachments %d times", path, got)
		}
		before = queries.CountFrom("files")
		page.ReloadOnly("contacts", "contactsLimited").AssertOK().AssertProp("contactsLimited", false).AssertPropMissing(doc.name).AssertPropMissing("values")
		if queries.CountFrom("files") != before {
			t.Errorf("%s contact lookup loaded attachments", path)
		}
		page.ReloadOnly("values").AssertOK().AssertPropMissing(doc.name).AssertProp("values.contact_id", buyer.ID)

		show := client.Get(path).AssertOK().AssertProp(doc.name+".id", doc.id)
		before = queries.CountFrom("files")
		show.ReloadOnly("events").AssertOK().AssertPropMissing(doc.name)
		if queries.CountFrom("files") != before {
			t.Errorf("%s events loaded attachments", path)
		}
	}
}

func TestTemplateFormsStartFromTheAccountsDateAndTheSourceInvoice(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"payment_reference": "777", "tags": []string{"web"}}))

	client.Get("/generators/create?recurring=1&from="+itoa(inv.ID)).AssertOK().
		AssertProp("values.name", buyer.Name).AssertProp("values.recurring", true).AssertProp("values.start_on", "2026-12-03").
		AssertProp("values.period_unit", "month").AssertProp("values.period_count", 1).AssertProp("values.end_on", nil).
		AssertProp("values.contact_id", buyer.ID).AssertProp("values.payment_reference", nil).AssertProp("values.tags", []any{}).
		AssertProp("values.lines.0.name", "Vývoj")
	client.Get("/generators/create").AssertOK().
		AssertProp("values.name", "").AssertProp("values.recurring", false).AssertProp("values.start_on", "2026-12-03")

	template := saveGenerator(t, client, generatorForm(buyer.ID, nil))
	client.Get("/generators/"+itoa(template.ID)+"/edit").AssertOK().
		AssertProp("values.name", "Hosting").AssertProp("values.recurring", false).AssertProp("values.start_on", "2026-12-03").
		AssertProp("values.lines.0.name", "Hosting #m#/#y#")
}

func TestRecurringExpenseFormsStartFromTheStoredValues(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)
	g := saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, map[string]any{"tags": []string{"nájem"}, "iban": "CZ6508000000192000145399"}))

	client.Get("/expense-generators/"+itoa(g.ID)+"/edit").AssertOK().
		AssertProp("values.name", "Pronájem kanceláře").AssertProp("values.contact_id", supplier.ID).
		AssertProp("values.start_on", "2026-12-03").AssertProp("values.iban", "CZ6508000000192000145399").
		AssertProp("values.tags", []string{"nájem"}).AssertProp("values.active", true).
		AssertProp("values.lines.0.name", "Nájem #m#/#y#")
	client.Get("/expense-generators/create?duplicate_of="+itoa(g.ID)).AssertOK().
		AssertProp("values.name", "Pronájem kanceláře").AssertProp("values.tags", []string{"nájem"}).AssertProp("values.active", true)
	client.Get("/expense-generators/create").AssertOK().
		AssertProp("values.start_on", "2026-12-03").AssertProp("values.tags", []any{}).AssertProp("values.period_count", 1)
}

func TestMixedRateDiscountsKeepTheirVatBreakdownWhenSavedAndIssued(t *testing.T) {
	lines := []any{line("Service", "3", "1000", "21"), line("Goods", "2", "250.555", "12"), line("Book", "1", "99.90", "0")}
	for _, tc := range []struct {
		name, percent, single string
		lines                 []any
		round                 bool
		vat21, vat12, total   string
	}{
		{name: "distributed across three rates", percent: "15", lines: lines, vat21: "535.50", vat12: "51.11", total: "3647.46"},
		{name: "one explicit discount at the standard rate", single: "-540.15", lines: lines, vat21: "516.57", vat12: "60.13", total: "3637.56"},
		{name: "rounded after distributing over two rates", percent: "10", lines: lines[:2:2], round: true, vat21: "567.00", vat12: "54.12", total: "3772.00"},
		{name: "rounded with one explicit discount", single: "-350.11", lines: lines[:2:2], round: true, vat21: "556.48", vat12: "60.13", total: "3768.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := ownerClient(t)
			becomeVatPayer(t, client)
			buyer := asseco(t, client)
			form := func(path string) map[string]any {
				discount := []any{line("Discount", "1", tc.single, "21")}
				if tc.percent != "" {
					discount = lookUpOnForm(client, path, "discount", map[string]any{"discount_percent": tc.percent, "lines": tc.lines}).Prop[[]any]("discount")
				}
				return map[string]any{"lines": append(tc.lines, discount...), "round_total": tc.round}
			}
			issued(t, client, invoiceForm(buyer.ID, form("/invoices/create"))).
				AssertProp("invoice.vat_rows.0.vat", tc.vat21).AssertProp("invoice.vat_rows.1.vat", tc.vat12).AssertProp("invoice.total", tc.total)
			offered(t, client, estimateForm(buyer.ID, form("/estimates/create"))).
				AssertProp("estimate.vat_rows.0.vat", tc.vat21).AssertProp("estimate.vat_rows.1.vat", tc.vat12).AssertProp("estimate.total", tc.total)
			id := savedGenerator(t, client, generatorForm(buyer.ID, form("/generators/create"))).
				AssertProp("generator.total", tc.total).Prop[int64]("generator.id")
			issueFromGenerator(t, client, id).AssertProp("invoice.vat_rows.0.vat", tc.vat21).AssertProp("invoice.vat_rows.1.vat", tc.vat12).AssertProp("invoice.total", tc.total)
		})
	}
}
