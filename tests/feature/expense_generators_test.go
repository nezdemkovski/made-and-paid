package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

type expenseGeneratorView struct {
	ID               int64   `json:"id"`
	Occurrences      int     `json:"occurrences"`
	NextOccurrenceOn *string `json:"next_occurrence_on"`
	Active           bool    `json:"active"`
}

func expenseGeneratorForm(contactID int64, overrides map[string]any) map[string]any {
	form := map[string]any{
		"name":       "Pronájem kanceláře",
		"contact_id": contactID,
		"start_on":   "2026-12-03",
		"lines":      []any{line("Nájem #m#/#y#", "1", "15000", "0")},
	}
	for k, v := range overrides {
		form[k] = v
	}
	return form
}

func saveExpenseGenerator(t *testing.T, client *laraveltest.Client, form map[string]any) expenseGeneratorView {
	t.Helper()
	return savedExpenseGenerator(t, client, form).Prop[expenseGeneratorView]("generator")
}

func savedExpenseGenerator(t *testing.T, client *laraveltest.Client, form map[string]any) *webtest.Response {
	t.Helper()
	return submit(t, client, http.MethodPost, "/expense-generators", form).
		AssertRedirectContains("/expense-generators/").AssertInertia("ExpenseGenerators/Show").AssertFlash("toast.code", "EXPENSE_GENERATOR_CREATED")
}

func expenseGeneratorPage(client *laraveltest.Client, id int64) *webtest.Response {
	return client.Get("/expense-generators/" + itoa(id)).AssertOK().AssertInertia("ExpenseGenerators/Show")
}

func expenseGeneratorList(client *laraveltest.Client) *webtest.Response {
	return client.Get("/expense-generators").AssertOK().AssertInertia("ExpenseGenerators/Index")
}

func refusedExpenseGenerator(t *testing.T, client *laraveltest.Client, method, path string, form map[string]any) *webtest.Response {
	t.Helper()
	return submit(t, client.From("/expense-generators/create"), method, path, form)
}

func createdFrom(t *testing.T, client *laraveltest.Client, generatorID int64) []models.Expense {
	t.Helper()
	list, err := model.Query[models.Expense]().WhereEq("generator_id", generatorID).OrderBy("issued_on").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func TestARecurringExpenseStartingTodayCreatesItsFirstExpenseAtOnce(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)

	g := savedExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, map[string]any{
		"draft": false, "original_number": "NAJ-#m#-#y#", "description": "Nájem za #m#/#y#", "due": 10,
	})).
		AssertProp("generator.occurrences", 1).AssertProp("generator.next_occurrence_on", "2027-01-03").AssertProp("generator.active", true).
		AssertProp("generator.contact_name", "Asseco Central Europe, a.s.").AssertProp("generator.total", "15000.00").
		AssertProp("generator.vat_rows.0.base_local", "15000.00").AssertProp("generator.line_summaries.0.amount", "15000.00").
		Prop[expenseGeneratorView]("generator")

	created := createdFrom(t, client, g.ID)
	if len(created) != 1 {
		t.Fatalf("created %d expenses, want 1", len(created))
	}
	e := created[0]
	if e.AccountID != account.ID || e.Draft || e.Number == nil || *e.Number != "N20261201" || e.Lines.V[0].Name != "Nájem 12/2026" ||
		*e.OriginalNumber != "NAJ-12-2026" || *e.Description != "Nájem za 12/2026" || e.DueOn.String() != "2026-12-13" ||
		e.ReceivedOn.String() != "2026-12-03" || e.Supplier.V.Name != "Asseco Central Europe, a.s." {
		t.Errorf("created %+v", e)
	}
	expensePage(client, e.ID).AssertProp("expense.generator_id", g.ID).AssertProp("expense.total", "15000.00")
}

func TestRecurringExpensesCarryTheSupplyCodeAndDeductionIntoVatFilings(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	supplier := asseco(t, client)
	for _, test := range []struct {
		number, field, price string
		value                any
	}{
		{"RC", "reverse_charge_code", "1000", "4"},
		{"PARTIAL", "vat_deduction_percent", "10000", 60},
	} {
		g := saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, map[string]any{
			"original_number": test.number, "draft": false, "transferred_tax_liability": test.number == "RC",
			test.field: test.value, "lines": []any{line("Service", "1", test.price, "21")},
		}))
		expenses := createdFrom(t, client, g.ID)
		if len(expenses) != 1 {
			t.Fatalf("created %d expenses", len(expenses))
		}
		client.Get("/expense-generators/"+itoa(g.ID)+"/edit").AssertProp("values."+test.field, test.value)
		client.Get("/expense-generators/create?duplicate_of="+itoa(g.ID)).AssertProp("values."+test.field, test.value)
		client.Get("/expense-generators/create?from_expense="+itoa(expenses[0].ID)).AssertProp("values."+test.field, test.value)
	}
	control := vatFile(t, client, "/vat-statements/2026/control-statement?period=12m", "KH-2026-12.xml")
	assertContains(t, control, `kod_pred_pl="4"`, `c_evid_dd="PARTIAL" dppd="03.12.2026" zakl_dane1="6000.00" dan1="1260.00" pomer="A"`)
	ret := vatFile(t, client, "/vat-statements/2026/vat-return?period=12m", "DPH-2026-12.xml")
	assertContains(t, ret, `dan_rpren23="210"`, `odp_tuz23_nar="1260"`, `od_zdp23="210"`)
	checkFilingSchema(t, "dphkh1.xsd", control)
	checkFilingSchema(t, "dphdp3.xsd", ret)
}

func TestARecurringExpenseWaitsForAFutureStartAndRefusesThePast(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)

	savedExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2099-01-31", "last_day_in_month": true})).
		AssertProp("generator.occurrences", 0).AssertProp("generator.next_occurrence_on", "2099-01-31").AssertProp("generator.draft", true).
		AssertProp("generator.period_count", 1).AssertProp("generator.period_unit", "month").AssertProp("generator.due", 14)
	refusedExpenseGenerator(t, client, http.MethodPost, "/expense-generators", expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2026-12-02"})).
		AssertRedirectBackWithErrors("start_on")
	refusedExpenseGenerator(t, client, http.MethodPost, "/expense-generators", expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2027-01-10", "end_on": "2027-01-09"})).
		AssertRedirectBackWithErrors("end_on")
	alien := addContact(t, stranger(client), map[string]any{"name": "Cizí"})
	refusedExpenseGenerator(t, client, http.MethodPost, "/expense-generators", expenseGeneratorForm(alien.ID, nil)).AssertRedirectBackWithErrors("contact_id")
	refusedExpenseGenerator(t, client, http.MethodPost, "/expense-generators", map[string]any{"name": " ", "period_count": 0, "period_unit": "year"}).
		AssertRedirectBackWithErrors("name", "contact_id", "start_on", "period_count", "period_unit")
	client.AssertDatabaseCount("expenses", 0)
	client.AssertDatabaseCount("expense_generators", 1)
}

func TestARecurringExpenseIsPausedRescheduledAndNeverCatchesUpWhenResumed(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)
	g := saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2026-12-10"}))
	path := "/expense-generators/" + itoa(g.ID)

	update := func(form map[string]any) *webtest.Response {
		return submit(t, client, http.MethodPut, path, form).AssertRedirect(path).AssertFlash("toast.code", "EXPENSE_GENERATOR_SAVED")
	}
	update(expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2026-12-10", "active": false})).
		AssertProp("generator.active", false).AssertProp("generator.next_occurrence_on", "2026-12-10")
	expenseGeneratorList(client).AssertProp("generators.0.active", false)

	client.TravelTo(day(t, "2027-02-15"))
	refusedExpenseGenerator(t, client, http.MethodPut, path, expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2026-12-10", "name": "Nájem"})).
		AssertRedirectBackWithErrors("start_on")
	expenseGeneratorPage(client, g.ID).AssertProp("generator.name", "Pronájem kanceláře")
	update(expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2027-02-20", "name": "Nájem"})).
		AssertProp("generator.name", "Nájem").AssertProp("generator.occurrences", 0).AssertProp("generator.next_occurrence_on", "2027-02-20")
	if got := len(createdFrom(t, client, g.ID)); got != 0 {
		t.Errorf("created %d expenses, want none", got)
	}

	refusedExpenseGenerator(t, client, http.MethodPut, path, expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2026-12-10", "period_count": 2})).
		AssertRedirectBackWithErrors("start_on")
	expenseGeneratorPage(client, g.ID).AssertProp("generator.period_count", 1)
	update(expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2027-03-01", "period_count": 2})).
		AssertProp("generator.occurrences", 0).AssertProp("generator.next_occurrence_on", "2027-03-01")
	update(expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2027-03-01", "period_count": 2, "end_on": "2027-03-01"})).
		AssertProp("generator.next_occurrence_on", "2027-03-01").AssertProp("generator.active", true)
}

func TestAResumedRecurringExpenseContinuesFromTheConfirmedFutureDate(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)
	g := saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2026-12-10"}))
	path := "/expense-generators/" + itoa(g.ID)
	client.Get(path).AssertOK().AssertProp("resumeOn", nil)
	submit(t, client, http.MethodPost, path+"/pause", nil).AssertRedirect(path).AssertFlash("toast.code", "GENERATOR_PAUSED").
		AssertProp("generator.active", false)

	client.TravelTo(day(t, "2027-02-15"))
	client.Get(path).AssertOK().AssertProp("resumeOn", "2027-03-10")
	refusedExpenseGenerator(t, client, http.MethodDelete, path+"/pause", map[string]any{"next_occurrence_on": "2027-02-14"}).
		AssertRedirectBackWithErrors("next_occurrence_on")
	client.Get(path).AssertOK().AssertProp("generator.active", false)
	submit(t, client, http.MethodDelete, path+"/pause", map[string]any{"next_occurrence_on": "2027-03-10"}).AssertRedirect(path).
		AssertFlash("toast.code", "GENERATOR_RESUMED").AssertProp("generator.active", true).
		AssertProp("generator.next_occurrence_on", "2027-03-10").AssertProp("generator.start_on", "2027-03-10")
	if got := len(createdFrom(t, client, g.ID)); got != 0 {
		t.Errorf("resuming created %d expenses, want none", got)
	}

	client.TravelTo(day(t, "2027-04-10"))
	client.Command("expenses:create-recurring").AssertSuccessful()
	if got := len(createdFrom(t, client, g.ID)); got != 2 {
		t.Errorf("created %d expenses after resuming, want 2", got)
	}
	client.Get(path).AssertOK().AssertProp("generator.next_occurrence_on", "2027-05-10")

	stranger(client).Post(path+"/pause", nil).AssertNotFound()
	client.Get(path).AssertOK().AssertProp("generator.active", true)
}

func TestANewRecurringExpenseStartsFromTheSettingsAnExpenseOrACopy(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)

	client.Get("/expense-generators/create").AssertOK().AssertInertia("ExpenseGenerators/Create").
		AssertProp("values.name", "").AssertProp("values.start_on", "2026-12-03").AssertProp("values.draft", true).AssertProp("values.due", 14).
		AssertProp("values.period_unit", "month").AssertProp("values.lines.0.vat_rate", "21").AssertProp("values.active", true).
		AssertProp("contacts", []any{}).AssertProp("periodUnits", []string{"day", "month"})
	e := record(t, client, expenseForm(supplier.ID, map[string]any{"description": "Účetní služby", "due_on": "2026-11-12", "lines": []any{line("Účetnictví", "1", "3000", "0")}, "tags": []string{"Kancelář"}}))
	client.Get("/expense-generators/create?from_expense="+itoa(e.ID)).AssertOK().
		AssertProp("values.name", "Účetní služby").AssertProp("values.contact_id", supplier.ID).AssertProp("values.due", 10).
		AssertProp("values.start_on", "2026-12-03").AssertProp("values.lines.0.name", "Účetnictví").AssertProp("values.tags", []string{"Kancelář"})
	plain := record(t, client, expenseForm(supplier.ID, nil))
	client.Get("/expense-generators/create?from_expense="+itoa(plain.ID)).AssertProp("values.name", "Asseco Central Europe, a.s.")

	g := saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2026-12-05", "end_on": "2027-01-04", "tags": []string{"Nájem"}}))
	client.TravelTo(day(t, "2027-01-10"))
	client.Get("/expense-generators/create?duplicate_of="+itoa(g.ID)).AssertOK().
		AssertProp("values.name", "Pronájem kanceláře").AssertProp("values.start_on", "2027-01-10").AssertProp("values.end_on", nil).
		AssertProp("values.tags", []string{"Nájem"}).
		AssertProp("values.contact_id", supplier.ID).AssertProp("values.lines.0.name", "Nájem #m#/#y#")
	client.Get("/expense-generators/"+itoa(g.ID)+"/edit").AssertOK().AssertInertia("ExpenseGenerators/Edit").
		AssertProp("generator.name", "Pronájem kanceláře").AssertProp("currencies.0", "CZK")
}

func TestTheRecurringExpenseStatsSumWhatActiveOnesWillCreate(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	supplier := asseco(t, client)
	saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2026-12-20", "lines": []any{line("Nájem", "1", "1000", "21")}}))
	saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, map[string]any{
		"start_on": "2027-01-31", "period_count": 3, "currency": "EUR", "exchange_rate": "25.03", "lines": []any{line("Licence", "1", "33.33", "0")},
	}))
	saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2026-12-04", "active": false}))

	expenseGeneratorList(client).
		AssertProp("stats.active", 2).
		AssertProp("stats.next_30_days.count", 1).AssertProp("stats.next_30_days.net", "1000.00").
		AssertProp("stats.rest_of_year.count", 1).
		AssertProp("stats.year.count", 16).AssertProp("stats.year.net", "15337.00")
}

func TestRecurringExpensesAreDeletedAndTheirExpensesStay(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)
	first := saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, nil))
	second := saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2027-01-01"}))
	expenseGeneratorList(client).AssertProp("generators.0.id", second.ID).AssertProp("generators.1.id", first.ID).AssertPropCount("generators", 2)

	submit(t, client, http.MethodDelete, "/expense-generators/"+itoa(first.ID), nil).
		AssertRedirect("/expense-generators").AssertFlash("toast.code", "EXPENSE_GENERATOR_DELETED")
	assertErrorPage(client.Get("/expense-generators/"+itoa(first.ID)), http.StatusNotFound)
	submit(t, client, http.MethodDelete, "/recurring-expenses", nil).AssertRedirect("/expense-generators").
		AssertInertia("ExpenseGenerators/Index").AssertFlash("toast.code", "RECURRING_EXPENSES_DELETED").AssertProp("generators", []any{})
	client.AssertDatabaseCount("expenses", 1)
}

func TestAnotherAccountsRecurringExpensesAreHidden(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)
	foreign := stranger(client)
	alienSupplier := addContact(t, foreign, map[string]any{"name": "Cizí dodavatel"})
	mine := client.Create(factories.ExpenseGenerator.For(&account))
	alien := saveExpenseGenerator(t, foreign, expenseGeneratorForm(alienSupplier.ID, map[string]any{"start_on": "2027-01-01"}))
	path := "/expense-generators/" + itoa(alien.ID)

	expenseGeneratorList(client).AssertProp("generators.0.id", mine.ID).AssertPropCount("generators", 1).AssertProp("stats.active", 1)
	assertErrorPage(client.Get(path), http.StatusNotFound)
	assertErrorPage(client.Get(path+"/edit"), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPut, path, expenseGeneratorForm(supplier.ID, nil)), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodDelete, path, nil), http.StatusNotFound)
	assertErrorPage(client.Get("/expense-generators/create?duplicate_of="+itoa(alien.ID)), http.StatusNotFound)
	refusedExpenseGenerator(t, client, http.MethodPost, "/expense-generators", expenseGeneratorForm(alienSupplier.ID, nil)).AssertRedirectBackWithErrors("contact_id")
	submit(t, client, http.MethodDelete, "/recurring-expenses", nil).AssertRedirect("/expense-generators")

	expenseGeneratorPage(foreign, alien.ID).AssertProp("generator.next_occurrence_on", "2027-01-01")
}

func TestRecurringExpensesNeedTheExpensesSection(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)
	g := saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2027-01-01"}))

	reader := joined(client, account, models.RoleRead)
	expenseGeneratorPage(reader, g.ID)
	expenseGeneratorList(reader).AssertProp("stats.active", 1)
	assertErrorPage(submit(t, reader, http.MethodDelete, "/expense-generators/"+itoa(g.ID), nil), http.StatusForbidden)

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionInvoices)))
	writer := client.ActingAs(&user)
	assertErrorPage(writer.Get("/expense-generators"), http.StatusForbidden)
	assertErrorPage(submit(t, writer, http.MethodDelete, "/recurring-expenses", nil), http.StatusForbidden)
	client.AssertDatabaseCount("expense_generators", 1)
}

func TestRecurringExpenseForecastRepeatsTheLocalBase(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	becomeVatPayer(t, client)
	saveExpenseGenerator(t, client, expenseGeneratorForm(asseco(t, client).ID, map[string]any{
		"start_on": "2027-01-01", "currency": "EUR", "exchange_rate": "24.495", "lines": []any{line("Rent", "1", "33.33", "21")},
	}))
	expenseGeneratorList(client).AssertProp("stats.next_30_days.net", "816.42").AssertProp("stats.year.count", 12).AssertProp("stats.year.net", "9797.04")
}

func TestExpensesRoundTheGrossOnceAcrossVATBands(t *testing.T) {
	s := newInvAPISession(t)
	becomeVatPayer(t, s.web)
	supplier := s.contact("Supplier")
	lines := []any{line("A", "1", "100.20", "21"), line("B", "1", "100", "12")}
	opts := map[string]any{"round_total": true, "lines": lines, "draft": false}
	e := apiRecord(t, s.api, s.account, expenseForm(supplier.ID, opts))
	path := s.base + "/expenses/" + itoa(e.ID)
	s.api.PatchJSON(path, map[string]any{"private_note": "Kept"}).AssertOK().AssertJSONPath("total", "233.00").AssertJSONPath("rounding", "-0.24")
	g := savedExpenseGenerator(t, s.web, expenseGeneratorForm(supplier.ID, opts)).AssertProp("generator.total", "233.00").AssertProp("generator.round_total", true).Prop[expenseGeneratorView]("generator")
	generated := createdFrom(t, s.web, g.ID)
	if len(generated) != 1 {
		t.Fatalf("generated %d", len(generated))
	}
	for _, id := range []int64{e.ID, generated[0].ID} {
		expensePage(s.web, id).AssertProp("expense.total", "233.00").AssertProp("expense.rounding", "-0.24").AssertProp("expense.vat_total", "33.04").AssertProp("expense.subtotal", "200.20")
		s.web.Get("/expenses/"+itoa(id)+"/edit").AssertProp("values.round_total", true)
		xml := s.api.Get(s.base + "/expenses/" + itoa(id) + "/isdoc").AssertOK()
		assertContains(t, xml.Body, "<PayableRoundingAmount>-0.24</PayableRoundingAmount>", "<PayableAmount>233.00</PayableAmount>")
	}
	s.api.PatchJSON(path, map[string]any{"round_total": false}).AssertOK().AssertJSONPath("total", "233.24").AssertJSONPath("rounding", "0.00")
}

func TestRecurringGermanServiceKeepsClassificationAndPartialDeductionAfterEditing(t *testing.T) {
	c, a := ownerClient(t)
	c.TravelTo(day(t, "2026-12-03"))
	germanCompany(t, c, a)
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	supplier := addContact(t, c, map[string]any{"country": "AT", "name": "Lieferant", "vat_no": "ATU12345675", "city": "Wien", "street": "Ring 2", "zip": "1010"})
	form := expenseGeneratorForm(supplier.ID, map[string]any{"currency": "EUR", "start_on": "2026-12-04", "draft": false, "transferred_tax_liability": true, "eu_purchase": "service", "vat_deduction_percent": 50, "lines": []any{line("Purchase", "1", "100", "19")}})
	g := saveExpenseGenerator(t, c, form)
	path := "/expense-generators/" + itoa(g.ID)
	c.Get(path+"/edit").AssertOK().AssertInertia("ExpenseGenerators/Edit").AssertProp("values.eu_purchase", "service")
	form["name"] = "Cloud"
	form["start_on"] = "2026-12-03"
	submit(t, c, http.MethodPut, path, form).AssertRedirect(path).AssertFlash("toast.code", "EXPENSE_GENERATOR_SAVED")
	c.AssertDatabaseHas("expense_generators", db.Values{"id": g.ID, "eu_purchase": "service", "name": "Cloud"})
	c.AssertDatabaseHas("expenses", db.Values{"generator_id": g.ID, "eu_purchase": "service", "vat_deduction_percent": 50})
}

func TestRecurringExpenseCopiesRespectCurrentDeductionEligibility(t *testing.T) {
	c, a := ownerClient(t)
	c.TravelTo(day(t, "2026-12-03"))
	supplier := germanCompany(t, c, a)
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	g := saveExpenseGenerator(t, c, expenseGeneratorForm(supplier.ID, map[string]any{"currency": "EUR", "start_on": "2026-12-03", "draft": false, "vat_deduction_percent": 50, "lines": []any{line("Equipment", "1", "100", "19")}}))
	e := createdFrom(t, c, g.ID)[0]
	paths := []string{"/expense-generators/create?duplicate_of=" + itoa(g.ID), "/expense-generators/create?from_expense=" + itoa(e.ID)}
	for _, path := range paths {
		c.Get(path).AssertOK().AssertProp("values.vat_deduction_percent", 50)
	}
	companyIn(t, c, a, "DE")
	for _, path := range paths {
		c.Get(path).AssertOK().AssertProp("values.vat_deduction_percent", nil)
	}
	c.AssertDatabaseHas("expense_generators", db.Values{"id": g.ID, "vat_deduction_percent": 50})
	c.AssertDatabaseHas("expenses", db.Values{"id": e.ID, "vat_deduction_percent": 50})
	c.Get("/expense-generators/"+itoa(g.ID)+"/edit").AssertOK().AssertProp("values.vat_deduction_percent", nil)
	c.TravelTo(day(t, "2027-01-03"))
	c.Command("expenses:create-recurring").AssertSuccessful()
	c.AssertDatabaseHas("expenses", db.Values{"generator_id": g.ID, "issued_on": "2027-01-03", "vat_payer": false, "vat_deduction_percent": nil})
	c.AssertDatabaseHas("expenses", db.Values{"id": e.ID, "vat_deduction_percent": 50})
	api := mcpClient(t, c, a)
	mcpConfirmed(t, api, c, "save_recurring_expense", map[string]any{"expense_generator_id": g.ID, "name": "Office"}).AssertJSONPath("result.structuredContent.id", g.ID)
	c.AssertDatabaseHas("expense_generators", db.Values{"id": g.ID, "name": "Office", "vat_deduction_percent": nil})
}

func TestCzechNonPayerKeepsDeductionWhenRenamingAndRunningSchedule(t *testing.T) {
	s := newInvAPISession(t)
	companyIn(t, s.web, s.account, "CZ")
	s.web.TravelTo(day(t, "2026-12-03"))
	supplier := s.contact("Supplier")
	list := s.base + "/expense-generators"
	id := idOfJSON(s.api.PostJSON(list, expenseGeneratorForm(supplier.ID, map[string]any{"vat_deduction_percent": 40, "start_on": "2027-01-03"})).AssertCreated().AssertJSONPath("vat_deduction_percent", float64(40)))
	s.api.PatchJSON(list+"/"+itoa(id), map[string]any{"name": "Rent"}).AssertOK().AssertJSONPath("vat_deduction_percent", float64(40))
	s.web.TravelTo(day(t, "2027-01-03"))
	s.web.Command("expenses:create-recurring").AssertSuccessful()
	s.web.AssertDatabaseHas("expenses", db.Values{"generator_id": id, "vat_payer": false, "vat_deduction_percent": 40})
}
