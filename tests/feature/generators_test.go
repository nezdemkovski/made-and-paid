package feature_test

import (
	"app/listeners"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"go.laravel.com/queuetest"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

type generatorView struct {
	ID               int64   `json:"id"`
	Name             string  `json:"name"`
	State            *string `json:"state"`
	Active           bool    `json:"active"`
	StartOn          *string `json:"start_on"`
	NextOccurrenceOn *string `json:"next_occurrence_on"`
}

type invoiceFigures struct {
	Subtotal      string           `json:"subtotal"`
	VatTotal      string           `json:"vat_total"`
	Total         string           `json:"total"`
	VatRows       []map[string]any `json:"vat_rows"`
	LineSummaries []map[string]any `json:"line_summaries"`
	Supplier      map[string]any   `json:"supplier"`
}

func generatorForm(contactID int64, overrides map[string]any) map[string]any {
	form := map[string]any{
		"name":       "Hosting",
		"contact_id": contactID,
		"lines":      []any{line("Hosting #m#/#y#", "1", "500", "0")},
	}
	for k, v := range overrides {
		form[k] = v
	}
	return form
}

func recurringForm(contactID int64, overrides map[string]any) map[string]any {
	form := generatorForm(contactID, map[string]any{"recurring": true})
	for k, v := range overrides {
		form[k] = v
	}
	return form
}

func saveGenerator(t *testing.T, client *laraveltest.Client, form map[string]any) generatorView {
	t.Helper()
	return savedGenerator(t, client, form).Prop[generatorView]("generator")
}

func savedGenerator(t *testing.T, client *laraveltest.Client, form map[string]any) *webtest.Response {
	t.Helper()
	return submit(t, client, http.MethodPost, "/generators", form).
		AssertRedirectContains("/generators/").AssertInertia("Generators/Show").AssertFlash("toast.code", "GENERATOR_CREATED")
}

func generatorPage(client *laraveltest.Client, id int64) *webtest.Response {
	return client.Get("/generators/" + itoa(id)).AssertOK().AssertInertia("Generators/Show")
}

func generatorList(client *laraveltest.Client, query string) *webtest.Response {
	return client.Get("/generators" + query).AssertOK().AssertInertia("Generators/Index")
}

func refusedGenerator(t *testing.T, client *laraveltest.Client, method, path string, form map[string]any) *webtest.Response {
	t.Helper()
	return submit(t, client.From("/generators/create"), method, path, form)
}

func onGenerator(t *testing.T, client *laraveltest.Client, method string, id int64, path, code string) *webtest.Response {
	t.Helper()
	return submit(t, client, method, "/generators/"+itoa(id)+path, nil).
		AssertRedirect("/generators/"+itoa(id)).AssertInertia("Generators/Show").AssertFlash("toast.code", code)
}

func issueFromGenerator(t *testing.T, client *laraveltest.Client, id int64) *webtest.Response {
	t.Helper()
	return submit(t, client, http.MethodPost, "/generators/"+itoa(id)+"/invoices", nil).
		AssertRedirectContains("/invoices/").AssertInertia("Invoices/Show").AssertFlash("toast.code", "INVOICE_ISSUED_FROM_TEMPLATE")
}

func TestATemplateIsCalculatedAndFilledIntoANewInvoice(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)

	g := savedGenerator(t, client, generatorForm(buyer.ID, map[string]any{
		"lines": []any{line("Služby #m#/#y#", "2", "450", "0"), line("Doména", "1", "99.90", "0")}, "due": 30, "note": "Za #m#/#y#",
	})).
		AssertProp("generator.recurring", false).AssertProp("generator.state", nil).AssertProp("generator.contact_name", "Asseco Central Europe, a.s.").
		AssertProp("generator.subtotal", "999.90").AssertProp("generator.total", "999.90").
		AssertProp("generator.line_amounts.0", "900.00").AssertProp("generator.line_amounts.1", "99.90").
		AssertProp("generator.currency", "CZK").AssertProp("generator.theme", "folio").AssertProp("generator.next_occurrence_on", nil).
		Prop[generatorView]("generator")

	client.Get("/invoices/create?generator_id="+itoa(g.ID)).AssertOK().
		AssertProp("values.generator_id", g.ID).AssertProp("values.contact_id", buyer.ID).AssertProp("values.due", 30).
		AssertProp("values.lines.0.name", "Služby 12/2026").AssertProp("values.lines.1.unit_price", "99.90").AssertProp("values.note", "Za #m#/#y#")

	issued(t, client, invoiceForm(buyer.ID, map[string]any{"generator_id": g.ID})).AssertProp("invoice.generator_id", g.ID)
	assertErrorPage(submit(t, client, http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"generator_id": g.ID + 1000})), http.StatusNotFound)
}

func TestATemplateTakesTheAccountsInvoiceDefaultsButNotItsNotes(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	submit(t, client, http.MethodPut, "/settings/documents", documentsForm(map[string]any{"invoice_note": "Výchozí poznámka"})).AssertValid()

	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "EUR", "rate": "25"}).AssertRedirect("/settings/exchange-rates")

	savedGenerator(t, client, generatorForm(buyer.ID, nil)).
		AssertProp("generator.due", 30).AssertProp("generator.language", "en").AssertProp("generator.currency", "EUR").
		AssertProp("generator.round_total", true).AssertProp("generator.vat_price_mode", "from_total_with_vat").
		AssertProp("generator.payment_method", "bank").AssertProp("generator.note", nil).AssertProp("generator.footer_note", nil)
}

func TestTheTemplateFormStartsFromAnInvoice(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	src := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "exchange_rate": "25"}))

	client.Get("/generators/create").AssertOK().AssertInertia("Generators/Create").
		AssertProp("values.currency", "CZK").AssertProp("periodUnits", []string{"day", "month"}).AssertProp("documentTypes", []string{"invoice", "proforma"}).
		AssertProp("contacts.0.name", "Asseco Central Europe, a.s.")
	client.Get("/generators/create?from="+itoa(src.ID)).AssertProp("values.currency", "EUR").AssertProp("values.lines.0.name", "Vývoj")
	assertErrorPage(stranger(client).Get("/generators/create?from="+itoa(src.ID)), http.StatusNotFound)

	g := saveGenerator(t, client, generatorForm(buyer.ID, nil))
	client.Get("/generators/"+itoa(g.ID)+"/edit").AssertOK().AssertInertia("Generators/Edit").
		AssertProp("generator.name", "Hosting").AssertProp("currencies.0", "CZK")
	assertErrorPage(stranger(client).Get("/generators/"+itoa(g.ID)+"/edit"), http.StatusNotFound)
}

func TestAnInvoiceIssuedFromATemplateIsTheInvoiceIssuedByHand(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	g := saveGenerator(t, client, generatorForm(buyer.ID, map[string]any{"lines": mixedRateLines(), "note": "Služby za #m#/#y#", "tax_date_at_end_of_last_month": true}))

	fromTemplate := issueFromGenerator(t, client, g.ID).
		AssertProp("invoice.number", "2026-0001").AssertProp("invoice.draft", false).AssertProp("invoice.generator_id", g.ID).
		AssertProp("invoice.issued_on", "2026-12-03").AssertProp("invoice.taxable_fulfillment_due", "2026-11-30").AssertProp("invoice.due_on", "2026-12-17").
		AssertProp("invoice.note", "Služby za 12/2026").AssertProp("invoice.client.name", "Asseco Central Europe, a.s.").
		Prop[invoiceFigures]("invoice")
	byHand := issued(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-03", "lines": mixedRateLines()})).Prop[invoiceFigures]("invoice")

	if !reflect.DeepEqual(fromTemplate, byHand) || fromTemplate.Total == "" {
		t.Errorf("from the template %+v, by hand %+v", fromTemplate, byHand)
	}
	generatorPage(client, g.ID).AssertProp("generator.lines.0.name", "Služba A")
}

func TestARecurringInvoiceIsScheduledFromItsStart(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)

	g := savedGenerator(t, client, recurringForm(buyer.ID, nil)).
		AssertProp("generator.state", "active").AssertProp("generator.start_on", "2026-12-03").AssertProp("generator.next_occurrence_on", "2026-12-03").
		AssertProp("generator.period_unit", "month").AssertProp("generator.period_count", 1).Prop[generatorView]("generator")
	savedGenerator(t, client, recurringForm(buyer.ID, map[string]any{"last_day_in_month": true, "start_on": "2027-02-10"})).
		AssertProp("generator.next_occurrence_on", "2027-02-28")
	refusedGenerator(t, client, http.MethodPost, "/generators", recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-02"})).AssertRedirectBackWithErrors("start_on")
	refusedGenerator(t, client, http.MethodPost, "/generators", recurringForm(buyer.ID, map[string]any{"start_on": "2027-01-10", "end_on": "2027-01-09"})).AssertRedirectBackWithErrors("end_on")
	refusedGenerator(t, client, http.MethodPost, "/generators", recurringForm(buyer.ID, map[string]any{"period_unit": "week", "period_count": 0, "name": ""})).
		AssertRedirectBackWithErrors("period_unit", "period_count", "name")
	refusedGenerator(t, client, http.MethodPost, "/generators", recurringForm(addContact(t, stranger(client), map[string]any{"name": "Cizí"}).ID, nil)).AssertRedirectBackWithErrors("contact_id")

	client.TravelTo(day(t, "2026-12-20"))
	path := "/generators/" + itoa(g.ID)
	update := func(form map[string]any) *webtest.Response {
		return submit(t, client, http.MethodPut, path, form).AssertRedirect(path).AssertFlash("toast.code", "GENERATOR_SAVED")
	}
	update(recurringForm(buyer.ID, map[string]any{"name": "Hosting a doména", "period_count": 3})).
		AssertProp("generator.name", "Hosting a doména").AssertProp("generator.start_on", "2026-12-03").AssertProp("generator.next_occurrence_on", "2026-12-03")
	update(recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-03"}))
	refusedGenerator(t, client, http.MethodPut, path, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-19"})).AssertRedirectBackWithErrors("start_on")
	update(recurringForm(buyer.ID, map[string]any{"start_on": "2027-01-15"})).AssertProp("generator.next_occurrence_on", "2027-01-15")
	update(recurringForm(buyer.ID, map[string]any{"start_on": "2027-01-15", "last_day_in_month": true})).AssertProp("generator.next_occurrence_on", "2027-01-31")
	update(generatorForm(buyer.ID, nil)).AssertProp("generator.state", nil).AssertProp("generator.next_occurrence_on", nil)
}

func TestARecurringInvoiceFromThe31stComesBackToItAfterAShortMonth(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2027-01-20"))
	buyer := asseco(t, client)
	g := saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2027-01-31"}))

	for _, on := range []string{"2027-01-31", "2027-02-28", "2027-03-31", "2027-04-30"} {
		client.TravelTo(day(t, on))
		client.Command("invoices:issue-recurring").AssertSuccessful()
	}

	if got := issuedDays(issuedFrom(t, client, g.ID)); strings.Join(got, " ") != "2027-01-31 2027-02-28 2027-03-31 2027-04-30" {
		t.Fatalf("issued on %v", got)
	}
}

func TestARecurringInvoiceIsPausedAndResumedFromItsNextOccurrence(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	g := saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-04"}))

	onGenerator(t, client, http.MethodPost, g.ID, "/pause", "GENERATOR_PAUSED").AssertProp("generator.state", "paused").AssertProp("generator.active", false)
	client.TravelTo(day(t, "2027-02-10"))
	onGenerator(t, client, http.MethodDelete, g.ID, "/pause", "GENERATOR_RESUMED").
		AssertProp("generator.state", "active").AssertProp("generator.next_occurrence_on", "2027-03-04")
	client.AssertDatabaseCount("invoices", 0)

	template := saveGenerator(t, client, generatorForm(buyer.ID, nil))
	path := "/generators/" + itoa(template.ID)
	assertFlashedError(submit(t, client.From(path), http.MethodPost, path+"/pause", nil), "NOT_RECURRING")
}

func TestARecurringInvoiceIsCopiedToStartTodayAtTheEarliest(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	g := saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-05", "end_on": "2027-06-30"}))
	onGenerator(t, client, http.MethodPost, g.ID, "/pause", "GENERATOR_PAUSED")

	client.TravelTo(day(t, "2027-01-10"))
	duplicate := func(id int64) *webtest.Response {
		return submit(t, client, http.MethodPost, "/generators/"+itoa(id)+"/duplicates", nil).
			AssertRedirectContains("/generators/").AssertInertia("Generators/Show").AssertFlash("toast.code", "GENERATOR_DUPLICATED")
	}
	copied := duplicate(g.ID).
		AssertProp("generator.name", "Hosting").AssertProp("generator.state", "active").AssertProp("generator.start_on", "2027-01-10").
		AssertProp("generator.next_occurrence_on", "2027-01-10").AssertProp("generator.end_on", "2027-06-30").AssertProp("generator.lines.0.name", "Hosting #m#/#y#").
		Prop[generatorView]("generator")
	if copied.ID == g.ID {
		t.Error("the copy is the original")
	}
	template := saveGenerator(t, client, generatorForm(buyer.ID, nil))
	duplicate(template.ID).AssertProp("generator.state", nil).AssertProp("generator.start_on", nil)
}

func TestTemplatesAndRecurringInvoicesAreListedSearchedAndDeleted(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	other := addContact(t, client, map[string]any{"name": "Doménový zákazník"})
	template := saveGenerator(t, client, generatorForm(buyer.ID, map[string]any{"name": "Šablona webu", "lines": []any{line("Správa webu", "1", "800", "0")}}))
	hosting := saveGenerator(t, client, recurringForm(buyer.ID, nil))
	domain := saveGenerator(t, client, recurringForm(other.ID, map[string]any{"name": "Doména"}))

	generatorList(client, "").AssertProp("generators.0.id", domain.ID).AssertProp("generators.2.id", template.ID).AssertPropCount("generators", 3)
	generatorList(client, "?recurring=false").AssertProp("generators.0.id", template.ID).AssertPropCount("generators", 1)
	generatorList(client, "?recurring=1").AssertProp("generators.1.id", hosting.ID).AssertPropCount("generators", 2)
	generatorList(client, "?q=doménový").AssertProp("generators.0.id", domain.ID).AssertPropCount("generators", 1)
	generatorList(client, "?q=spr%C3%A1va+webu").AssertProp("generators.0.id", template.ID).AssertPropCount("generators", 1)
	generatorList(client, "?recurring=true&q=hosting").AssertPropCount("generators", 2).AssertProp("generators.1.id", hosting.ID)

	issuedInvoice := issueFromGenerator(t, client, hosting.ID).Prop[invoiceView]("invoice")
	submit(t, client, http.MethodDelete, "/generators/"+itoa(template.ID), nil).AssertRedirect("/generators").AssertFlash("toast.code", "GENERATOR_DELETED")
	submit(t, client, http.MethodDelete, "/recurring-invoices", nil).AssertRedirect("/generators").AssertInertia("Generators/Index").
		AssertFlash("toast.code", "RECURRING_INVOICES_DELETED").AssertProp("generators", []any{})
	invoicePage(client, issuedInvoice.ID).AssertProp("invoice.generator_id", nil)
}

func TestTheRecurringInvoiceStatsSumWhatActiveOnesWillIssue(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"lines": []any{line("Hosting", "1", "500", "0")}}))
	saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{
		"start_on": "2026-12-20", "period_count": 3, "currency": "EUR", "exchange_rate": "25.03", "lines": []any{line("Licence", "1", "33.33", "0")},
	}))
	paused := saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"lines": []any{line("Pozastavený", "1", "1000", "0")}}))
	onGenerator(t, client, http.MethodPost, paused.ID, "/pause", "GENERATOR_PAUSED")
	saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"end_on": "2027-01-31", "lines": []any{line("Končí", "1", "100", "0")}}))

	generatorList(client, "").
		AssertProp("stats.active", 3).
		AssertProp("stats.next_30_days.count", 3).AssertProp("stats.next_30_days.net", "1434.25").AssertProp("stats.next_30_days.gross", "1434.25").
		AssertProp("stats.rest_of_year.count", 3).AssertProp("stats.rest_of_year.net", "1434.25").
		AssertProp("stats.year.count", 18).AssertProp("stats.year.net", "9537.00").
		AssertProp("stats.months.0.month", "2026-12").AssertProp("stats.months.0.net", "1434.25").
		AssertProp("stats.months.1.month", "2027-01").AssertProp("stats.months.1.net", "600.00").
		AssertProp("stats.months.11.month", "2027-11").AssertPropCount("stats.months", 12)
}

func TestAnotherAccountsGeneratorsAreHidden(t *testing.T) {
	client, account := ownerClient(t)
	buyer := asseco(t, client)
	foreign := stranger(client)
	alienBuyer := addContact(t, foreign, map[string]any{"name": "Cizí odběratel"})
	mine := client.Create(factories.Generator.For(&account))
	alien := saveGenerator(t, foreign, recurringForm(alienBuyer.ID, nil))
	path := "/generators/" + itoa(alien.ID)

	generatorList(client, "").AssertProp("generators.0.id", mine.ID).AssertPropCount("generators", 1).AssertProp("stats.active", 0)
	assertErrorPage(client.Get(path), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPut, path, recurringForm(buyer.ID, nil)), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodDelete, path, nil), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPost, path+"/duplicates", nil), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPost, path+"/pause", nil), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodDelete, path+"/pause", nil), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPost, path+"/invoices", nil), http.StatusNotFound)
	assertErrorPage(client.Get("/invoices/create?generator_id="+itoa(alien.ID)), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"generator_id": alien.ID})), http.StatusNotFound)
	refusedGenerator(t, client, http.MethodPost, "/generators", recurringForm(alienBuyer.ID, nil)).AssertRedirectBackWithErrors("contact_id")
	submit(t, client, http.MethodDelete, "/recurring-invoices", nil).AssertRedirect("/generators")

	generatorPage(foreign, alien.ID).AssertProp("generator.state", "active")
	client.AssertDatabaseHas("generators", db.Values{"id": alien.ID})
}

func TestGeneratorsNeedTheInvoicesSection(t *testing.T) {
	client, account := ownerClient(t)
	buyer := asseco(t, client)
	g := saveGenerator(t, client, recurringForm(buyer.ID, nil))

	reader := joined(client, account, models.RoleRead)
	generatorPage(reader, g.ID)
	generatorList(reader, "").AssertProp("stats.active", 1)
	assertErrorPage(submit(t, reader, http.MethodPost, "/generators/"+itoa(g.ID)+"/pause", nil), http.StatusForbidden)
	assertErrorPage(submit(t, reader, http.MethodDelete, "/recurring-invoices", nil), http.StatusForbidden)

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionExpenses)))
	writer := client.ActingAs(&user)
	assertErrorPage(writer.Get("/generators"), http.StatusForbidden)
	assertErrorPage(submit(t, writer, http.MethodPost, "/generators", recurringForm(buyer.ID, nil)), http.StatusForbidden)
	client.AssertDatabaseCount("generators", 1)
	generatorPage(client, g.ID).AssertProp("generator.state", "active")
}

func TestAResumedRecurringInvoiceContinuesFromTheConfirmedFutureDate(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	g := saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-04"}))
	path := "/generators/" + itoa(g.ID)
	client.Get(path).AssertOK().AssertProp("resumeOn", nil)
	onGenerator(t, client, http.MethodPost, g.ID, "/pause", "GENERATOR_PAUSED")

	client.TravelTo(day(t, "2027-02-10"))
	client.Get(path).AssertOK().AssertProp("resumeOn", "2027-03-04")
	submit(t, client.From(path), http.MethodDelete, path+"/pause", map[string]any{"next_occurrence_on": "2027-02-09"}).
		AssertRedirectBackWithErrors("next_occurrence_on")
	submit(t, client, http.MethodDelete, path+"/pause", map[string]any{"next_occurrence_on": "2027-02-20"}).AssertRedirect(path).
		AssertFlash("toast.code", "GENERATOR_RESUMED").AssertProp("generator.state", "active").AssertProp("generator.next_occurrence_on", "2027-02-20")
	client.AssertDatabaseCount("invoices", 0)

	client.TravelTo(day(t, "2027-02-20"))
	client.Command("invoices:issue-recurring").AssertSuccessful()
	client.Get(path).AssertOK().AssertProp("generator.next_occurrence_on", "2027-03-20")
	client.AssertDatabaseCount("invoices", 1)
}

func TestRecurringDocumentsUseTheOccurrenceRateInsteadOfTheEstimate(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	contact := asseco(t, client)
	fields := map[string]any{"start_on": "2026-12-04", "currency": "EUR", "exchange_rate": "24", "lines": []any{line("Licence", "1", "100", "0")}}
	invoice := saveGenerator(t, client, recurringForm(contact.ID, fields))
	expense := saveExpenseGenerator(t, client, expenseGeneratorForm(contact.ID, fields))
	client.TravelTo(day(t, "2026-12-07"))
	httpclienttest.New(client).Respond("https://www.cnb.cz/*?date=04.01.2027", httpclienttest.Text("")).Respond("https://www.cnb.cz/*?date=04.12.2026", httpclienttest.Text("04 Dec 2026 #240\nCountry|Currency|Amount|Code|Rate\nEMU|euro|1|EUR|24.51\n")).PreventStrayRequests()
	client.Command("invoices:issue-recurring").AssertSuccessful()
	client.Command("expenses:create-recurring").AssertSuccessful()
	client.AssertDatabaseHas("invoices", db.Values{"generator_id": invoice.ID, "exchange_rate": "24.51", "total_local": "2451.00"})
	client.AssertDatabaseHas("expenses", db.Values{"generator_id": expense.ID, "exchange_rate": "24.51", "total_local": "2451.00"})

	client.TravelTo(day(t, "2027-01-04"))
	client.Command("invoices:issue-recurring").AssertFailed()
	client.Command("expenses:create-recurring").AssertFailed()
	client.AssertDatabaseCount("invoices", 1)
	client.AssertDatabaseCount("expenses", 1)
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "EUR", "rate": "25"}).AssertRedirect("/settings/exchange-rates")
	client.Command("invoices:issue-recurring").AssertSuccessful()
	client.Command("expenses:create-recurring").AssertSuccessful()
	client.AssertDatabaseHas("invoices", db.Values{"generator_id": invoice.ID, "issued_on": "2027-01-04", "total_local": "2500.00"})
	client.AssertDatabaseHas("expenses", db.Values{"generator_id": expense.ID, "issued_on": "2027-01-04", "total_local": "2500.00"})
}

func TestRecurringDocumentsKeepTheEnteredRateForTheCreationDayOnly(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(moment(t, "2026-12-14T23:30:00Z"))
	contact := asseco(t, client)
	fields := map[string]any{"start_on": "2026-12-15", "currency": "EUR", "exchange_rate": "24", "lines": []any{line("Licence", "1", "100", "0")}}
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "EUR", "rate": "24.51"}).AssertRedirect("/settings/exchange-rates")
	invoice := saveGenerator(t, client, recurringForm(contact.ID, fields))
	expense := saveExpenseGenerator(t, client, expenseGeneratorForm(contact.ID, fields))
	client.Command("invoices:issue-recurring").AssertSuccessful()
	for table, id := range map[string]int64{"invoices": invoice.ID, "expenses": expense.ID} {
		client.AssertDatabaseHas(table, db.Values{"generator_id": id, "issued_on": "2026-12-15", "exchange_rate": "24", "total_local": "2400.00"})
	}
	client.TravelTo(day(t, "2027-01-15"))
	client.Command("invoices:issue-recurring").AssertSuccessful()
	client.Command("expenses:create-recurring").AssertSuccessful()
	for table, id := range map[string]int64{"invoices": invoice.ID, "expenses": expense.ID} {
		client.AssertDatabaseCount(table, 2)
		client.AssertDatabaseHas(table, db.Values{"generator_id": id, "issued_on": "2027-01-15", "exchange_rate": "24.51", "total_local": "2451.00"})
	}
}

func TestRecurringInvoiceTemplateRoundTrip(t *testing.T) {
	s := newInvAPISession(t)
	list := s.base + "/generators"
	queued := queuetest.New(s.guest)
	item := addStock(t, s.web, "Recurring", nil)
	sale := line("Product", "1", "500", "0")
	sale["inventory_item_id"] = item.ID
	buyer := emailedCustomer(t, s.web)
	id := invCreatedID(s.api.PostJSON(list, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-03", "send_email": true, "lines": []any{sale}})).AssertCreated())
	path := list + "/" + itoa(id)
	s.guest.TravelTo(day(t, "2027-02-04"))
	s.api = s.guest.WithToken(accessToken(t, s.guest, issueCredential(t, s.web, "Recurring invoices")))
	s.guest.Command("invoices:issue-recurring").AssertSuccessful()
	s.guest.AssertDatabaseCount("invoices", 3)
	s.api.Get(path).AssertOK().AssertJSONPath("next_occurrence_on", "2027-03-03")
	s.api.PatchJSON(path, map[string]any{"recurring": false}).AssertOK().AssertJSONPath("recurring", false).AssertJSONPath("next_occurrence_on", nil)
	s.api.PatchJSON(path, map[string]any{"recurring": true}).AssertOK().AssertJSONPath("recurring", true).AssertJSONPath("next_occurrence_on", "2027-03-03")
	s.guest.Command("invoices:issue-recurring").AssertSuccessful()
	s.guest.AssertDatabaseCount("invoices", 3)

	s.api.PatchJSON(path, map[string]any{"recurring": false}).AssertOK()
	s.guest.TravelTo(day(t, "2027-04-04"))
	s.api = s.guest.WithToken(accessToken(t, s.guest, issueCredential(t, s.web, "Resumed invoices")))
	s.api.PatchJSON(path, map[string]any{"recurring": true}).AssertOK().AssertJSONPath("next_occurrence_on", "2027-05-03")
	s.guest.Command("invoices:issue-recurring").AssertSuccessful()
	s.guest.AssertDatabaseCount("invoices", 3)
	queued.AssertPushedTimes[listeners.EmailRecurringInvoice](3)
	s.guest.AssertDatabaseCount("inventory_moves", 4)
}
