package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func (s invAPISession) contact(name string) models.Contact {
	return s.guest.Create(factories.Contact.For(&s.account), func(c *models.Contact) { c.Name = name })
}

func TestTheAPIPagesRecurringGeneratorsWithScopedContacts(t *testing.T) {
	var queries tests.QueryCounter
	s := newInvAPISession(t, &queries)
	own := s.contact("Local contact")
	foreign := foreignOf(s.guest)
	other := s.guest.Create(factories.Contact.For(foreign))

	for i := 1; i <= 81; i++ {
		s.guest.Create(factories.Generator.For(&s.account), func(g *models.Generator) {
			g.Name, g.Recurring, g.ContactID = fmt.Sprintf("Schedule %02d", i), true, &own.ID
			if i == 81 {
				g.ContactID = &other.ID
			}
		})
		s.guest.Create(factories.ExpenseGenerator.For(&s.account), func(g *models.ExpenseGenerator) {
			g.Name, g.ContactID = fmt.Sprintf("Schedule %02d", 82-i), &own.ID
			if i == 1 {
				g.ContactID = &other.ID
			}
		})
	}
	s.guest.Create(factories.Generator.For(&s.account))
	s.guest.Create(factories.ExpenseGenerator.For(&s.account), func(g *models.ExpenseGenerator) { g.Active = false })
	s.guest.Create(factories.Generator.For(foreign), func(g *models.Generator) { g.Recurring = true })
	s.guest.Create(factories.ExpenseGenerator.For(foreign))

	for _, endpoint := range []struct{ path, filter string }{
		{"/generators", "recurring"},
		{"/expense-generators", "active"},
	} {
		t.Run(endpoint.filter, func(t *testing.T) {
			path := s.base + endpoint.path
			filtered := path + "?" + endpoint.filter + "=true"
			before := queries.CountFrom("contacts")
			middle := s.api.Get(filtered+"&page=2").AssertOK().
				AssertJSONPath("total", float64(81)).AssertJSONPath("current_page", float64(2)).
				AssertJSONPath("last_page", float64(3)).AssertJSONPath("per_page", float64(40)).
				AssertJSONPath("from", float64(41)).AssertJSONPath("to", float64(80)).
				AssertJSONCount("data", 40).
				AssertJSONPath("data.0.name", "Schedule 41").AssertJSONPath("data.39.name", "Schedule 80").
				AssertJSONPath("data.0.contact_name", own.Name).AssertJSONPath("data.39.contact_name", own.Name)
			if n := queries.CountFrom("contacts") - before; n != 1 {
				t.Errorf("middle page read contacts %d times, want 1", n)
			}
			for field, page := range map[string]string{"first_page_url": "1", "prev_page_url": "1", "next_page_url": "3", "last_page_url": "3"} {
				middle.AssertJSONPathWhere[string](field, func(link string) bool {
					u, err := url.Parse(link)
					return err == nil && u.Path == path && u.Query().Get(endpoint.filter) == "true" && u.Query().Get("page") == page
				})
			}

			s.api.Get(filtered+"&page=3").AssertOK().
				AssertJSONPath("total", float64(81)).AssertJSONPath("current_page", float64(3)).
				AssertJSONPath("from", float64(81)).AssertJSONPath("to", float64(81)).
				AssertJSONPath("next_page_url", nil).AssertJSONCount("data", 1).
				AssertJSONPath("data.0.name", "Schedule 81").AssertJSONPath("data.0.contact_id", float64(other.ID)).
				AssertJSONPath("data.0.contact_name", nil)
			s.api.Get(filtered+"&page=4").AssertOK().
				AssertJSONPath("total", float64(81)).AssertJSONPath("current_page", float64(4)).
				AssertJSONPath("from", nil).AssertJSONPath("to", nil).AssertJSONCount("data", 0)
			s.api.Get(path+"?"+endpoint.filter+"=false").AssertOK().
				AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.contact_name", nil)
		})
	}
}

func TestTheAPICreatesListsAndChangesTemplatesAndRecurringInvoices(t *testing.T) {
	s := newInvAPISession(t)
	buyer, other := s.contact("Asseco"), s.contact("Alza")
	list := s.base + "/generators"

	template := idOfJSON(s.api.PostJSON(list, generatorForm(buyer.ID, map[string]any{"name": "Šablona webu"})).
		AssertStatus(http.StatusCreated).AssertJSONPath("recurring", false).AssertJSONPath("state", nil).
		AssertJSONPath("contact_name", "Asseco").AssertJSONPath("total", "500.00").AssertJSONPath("line_summaries.0.amount", "500.00"))
	recurring := idOfJSON(s.api.PostJSON(list, recurringForm(other.ID, map[string]any{"start_on": "2026-12-05"})).
		AssertStatus(http.StatusCreated).AssertJSONPath("state", "active").AssertJSONPath("next_occurrence_on", "2026-12-05"))

	invAPIInvalid(s.api.PostJSON(list, recurringForm(buyer.ID, map[string]any{"name": "", "period_count": 0})), "name", "period_count")
	assertAPIError(s.api.PostJSON(list, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-02"})), http.StatusBadRequest, "START_IN_PAST").
		AssertJSONPathWhere[[]any]("errors.start_on", func(m []any) bool { return len(m) > 0 })
	s.guest.AssertDatabaseCount("generators", 2)

	s.api.Get(list).AssertOK().AssertJSONPath("total", float64(2)).AssertJSONPath("data.0.name", "Hosting").AssertJSONPath("data.1.id", float64(template))
	s.api.Get(list+"?recurring=true").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(recurring))
	s.api.Get(list+"?recurring=false").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(template))
	s.api.Get(list+"?contact_id="+itoa(other.ID)).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.contact_name", "Alza")
	s.api.Get(list+"?q=webu").AssertOK().AssertJSONPath("total", float64(1))
	s.api.Get(list+"?since=2026-12-04T00:00:00Z").AssertOK().AssertJSONPath("total", float64(0))
	s.api.Get(list+"?updated_since=2026-12-02T00:00:00Z").AssertOK().AssertJSONPath("total", float64(2))

	path := list + "/" + itoa(recurring)
	s.api.Get(path).AssertOK().AssertJSONPath("period_unit", "month").AssertJSONPath("period_count", float64(1))
	s.api.PatchJSON(path, map[string]any{"name": "Hosting a doména", "lines": []any{line("Hosting", "2", "300", "0")}}).
		AssertOK().AssertJSONPath("name", "Hosting a doména").AssertJSONPath("total", "600.00").AssertJSONPath("state", "active").
		AssertJSONPath("contact_name", "Alza").AssertJSONPath("start_on", "2026-12-05").AssertJSONPath("next_occurrence_on", "2026-12-05")
	invAPIInvalid(s.api.PatchJSON(path, map[string]any{"name": ""}), "name")

	s.api.Post(path+"/pause", nil).AssertOK().AssertJSONPath("state", "paused").AssertJSONPath("active", false)
	s.guest.TravelTo(day(t, "2027-01-10"))
	s.api = s.guest.WithToken(accessToken(t, s.guest, issueCredential(t, s.web, "Po měsíci")))
	s.api.Delete(path+"/pause").AssertOK().AssertJSONPath("state", "active").AssertJSONPath("next_occurrence_on", "2027-02-05")
	assertAPIError(s.api.Post(list+"/"+itoa(template)+"/pause", nil), http.StatusBadRequest, "NOT_RECURRING")

	copied := idOfJSON(s.api.Post(path+"/duplicates", nil).AssertStatus(http.StatusCreated).
		AssertJSONPath("name", "Hosting a doména").AssertJSONPath("start_on", "2027-01-10"))
	if copied == recurring {
		t.Fatal("the duplicate is the original")
	}

	s.api.Post(list+"/"+itoa(template)+"/invoices", nil).AssertStatus(http.StatusCreated).
		AssertJSONPath("total", "500.00").AssertJSONPath("generator_id", float64(template)).AssertJSONPath("client.name", "Asseco")
	s.guest.AssertDatabaseCount("invoices", 1)

	s.api.Delete(path).AssertNoContent()
	assertAPIError(s.api.Get(path), http.StatusNotFound, "TEMPLATE_NOT_FOUND")
	s.guest.AssertDatabaseCount("generators", 2)
}

func TestRecurringDocumentPatchesKeepOrClearTheEndDate(t *testing.T) {
	s := newInvAPISession(t)
	contact := s.contact("Asseco")
	for _, tc := range []struct {
		path string
		form func(int64, map[string]any) map[string]any
	}{
		{"/generators", recurringForm},
		{"/expense-generators", expenseGeneratorForm},
	} {
		path := s.base + tc.path
		body := tc.form(contact.ID, map[string]any{"start_on": "2026-12-05", "end_on": "2027-03-01"})
		id := idOfJSON(s.api.PostJSON(path, body).AssertCreated())
		path += "/" + itoa(id)
		s.api.PatchJSON(path, map[string]any{"start_on": "2027-01-05"}).AssertOK().AssertJSONPath("end_on", "2027-03-01")
		s.api.PatchJSON(path, map[string]any{"end_on": nil}).AssertOK().AssertJSONPath("end_on", nil)
		s.api.Get(path).AssertOK().AssertJSONPath("start_on", "2027-01-05").AssertJSONPath("end_on", nil)
	}
}

func TestTheAPIManagesRecurringExpenses(t *testing.T) {
	s := newInvAPISession(t)
	supplier := s.contact("Pronajímatel")
	list := s.base + "/expense-generators"

	id := idOfJSON(s.api.PostJSON(list, expenseGeneratorForm(supplier.ID, nil)).AssertStatus(http.StatusCreated).
		AssertJSONPath("occurrences", float64(1)).AssertJSONPath("next_occurrence_on", "2027-01-03").AssertJSONPath("total", "15000.00").
		AssertJSONPath("contact_name", "Pronajímatel"))
	s.guest.AssertDatabaseHas("expenses", db.Values{"generator_id": id, "account_id": s.account.ID})
	other := s.contact("Sklad")
	future := idOfJSON(s.api.PostJSON(list, expenseGeneratorForm(other.ID, map[string]any{"start_on": "2027-03-01", "active": false})).
		AssertStatus(http.StatusCreated).AssertJSONPath("occurrences", float64(0)))

	invAPIInvalid(s.api.PostJSON(list, map[string]any{"name": " ", "period_count": 0}), "name", "contact_id", "start_on", "period_count")
	assertAPIError(s.api.PostJSON(list, expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2027-01-10", "end_on": "2027-01-09"})), http.StatusBadRequest, "END_BEFORE_START")
	s.guest.AssertDatabaseCount("expense_generators", 2)

	s.api.Get(list).AssertOK().AssertJSONPath("total", float64(2)).AssertJSONPath("data.0.id", float64(id))
	s.api.Get(list+"?active=false").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(future))
	s.api.Get(list+"?contact_id="+itoa(other.ID)).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(future))
	s.api.Get(list+"?since=2026-12-04T00:00:00Z").AssertOK().AssertJSONPath("total", float64(0))

	path := list + "/" + itoa(future)
	s.api.Get(path).AssertOK().AssertJSONPath("active", false)
	s.api.PatchJSON(path, map[string]any{"name": "Nájem skladu", "active": true}).AssertOK().
		AssertJSONPath("name", "Nájem skladu").AssertJSONPath("active", true).AssertJSONPath("start_on", "2027-03-01").AssertJSONPath("total", "15000.00")
	invAPIInvalid(s.api.PatchJSON(path, map[string]any{"name": " ", "period_count": 0}), "name", "period_count")
	s.api.Delete(path).AssertNoContent()
	assertAPIError(s.api.Get(path), http.StatusNotFound, "EXPENSE_GENERATOR_NOT_FOUND")
}

func TestTheAPIKeepsAndClearsRecurringExpenseTaxOptions(t *testing.T) {
	s := newInvAPISession(t)
	becomeVatPayer(t, s.web)
	supplier := s.contact("Supplier")
	list := s.base + "/expense-generators"
	bad := map[string]any{"reverse_charge_code": "!", "vat_deduction_percent": 101}
	invAPIInvalid(s.api.PostJSON(list, expenseGeneratorForm(supplier.ID, bad)), "reverse_charge_code", "vat_deduction_percent")
	id := idOfJSON(s.api.PostJSON(list, expenseGeneratorForm(supplier.ID, map[string]any{
		"vat_deduction_percent": 0, "start_on": "2027-01-03",
	})).AssertCreated().AssertJSONPath("vat_deduction_percent", float64(0)))
	path := list + "/" + itoa(id)
	invAPIInvalid(s.api.PatchJSON(path, bad), "reverse_charge_code", "vat_deduction_percent")
	s.api.PatchJSON(path, map[string]any{"name": "Rent"}).AssertOK().AssertJSONPath("vat_deduction_percent", float64(0))
	s.api.PatchJSON(path, map[string]any{"vat_deduction_percent": nil, "transferred_tax_liability": true, "reverse_charge_code": "1a"}).
		AssertOK().AssertJSONPath("reverse_charge_code", "1a").AssertJSONPath("vat_deduction_percent", nil)
	s.api.PatchJSON(path, map[string]any{"active": false}).AssertOK().AssertJSONPath("reverse_charge_code", "1a")
	s.api.PatchJSON(path, map[string]any{"reverse_charge_code": nil}).AssertOK().AssertJSONPath("reverse_charge_code", nil)
}

func TestTheAPIServesNoOtherAccountsGenerators(t *testing.T) {
	s := newInvAPISession(t)
	_, foreign := strangerWithAccount(s.guest)
	theirs := s.guest.Create(factories.Generator.For(&foreign), func(g *models.Generator) { g.Name = "Cizí šablona"; g.Recurring = true })
	theirExpense := s.guest.Create(factories.ExpenseGenerator.For(&foreign), func(g *models.ExpenseGenerator) { g.Name = "Cizí náklad" })
	mine := s.contact("Asseco")
	path, expensePath := s.base+"/generators/"+itoa(theirs.ID), s.base+"/expense-generators/"+itoa(theirExpense.ID)

	s.api.Get(s.base+"/generators").AssertOK().AssertJSONPath("total", float64(0))
	s.api.Get(s.base+"/expense-generators").AssertOK().AssertJSONPath("total", float64(0))
	assertAPIError(s.api.Get(path), http.StatusNotFound, "TEMPLATE_NOT_FOUND")
	assertAPIError(s.api.PatchJSON(path, generatorForm(mine.ID, nil)), http.StatusNotFound, "TEMPLATE_NOT_FOUND")
	assertAPIError(s.api.Post(path+"/pause", nil), http.StatusNotFound, "TEMPLATE_NOT_FOUND")
	assertAPIError(s.api.Post(path+"/duplicates", nil), http.StatusNotFound, "TEMPLATE_NOT_FOUND")
	assertAPIError(s.api.Post(path+"/invoices", nil), http.StatusNotFound, "TEMPLATE_NOT_FOUND")
	assertAPIError(s.api.Delete(path), http.StatusNotFound, "TEMPLATE_NOT_FOUND")
	assertAPIError(s.api.Get(expensePath), http.StatusNotFound, "EXPENSE_GENERATOR_NOT_FOUND")
	assertAPIError(s.api.PatchJSON(expensePath, expenseGeneratorForm(mine.ID, nil)), http.StatusNotFound, "EXPENSE_GENERATOR_NOT_FOUND")
	assertAPIError(s.api.Delete(expensePath), http.StatusNotFound, "EXPENSE_GENERATOR_NOT_FOUND")

	s.guest.AssertDatabaseHas("generators", db.Values{"id": theirs.ID, "name": "Cizí šablona", "active": true, "account_id": foreign.ID})
	s.guest.AssertDatabaseHas("expense_generators", db.Values{"id": theirExpense.ID, "name": "Cizí náklad", "account_id": foreign.ID})
	s.guest.AssertDatabaseCount("generators", 1)
	s.guest.AssertDatabaseCount("invoices", 0)
	s.guest.AssertDatabaseCount("expenses", 0)
}

func TestTheAPIGeneratorsFollowTheirSections(t *testing.T) {
	s := newInvAPISession(t)
	buyer := s.contact("Asseco")
	template := idOfJSON(s.api.PostJSON(s.base+"/generators", recurringForm(buyer.ID, nil)).AssertStatus(http.StatusCreated))
	path := s.base + "/generators/" + itoa(template)

	expensesOnly := s.memberAPI(t, models.RoleWrite, models.SectionExpenses)
	assertAPIError(expensesOnly.Get(s.base+"/generators"), http.StatusForbidden, "FORBIDDEN")
	assertAPIError(expensesOnly.Post(path+"/pause", nil), http.StatusForbidden, "FORBIDDEN")
	expensesOnly.Get(s.base + "/expense-generators").AssertOK()

	invoicesOnly := s.memberAPI(t, models.RoleWrite, models.SectionInvoices)
	assertAPIError(invoicesOnly.Get(s.base+"/expense-generators"), http.StatusForbidden, "FORBIDDEN")
	assertAPIError(invoicesOnly.PostJSON(s.base+"/expense-generators", expenseGeneratorForm(buyer.ID, nil)), http.StatusForbidden, "FORBIDDEN")

	reader := s.memberAPI(t, models.RoleRead, models.SectionInvoices)
	reader.Get(path).AssertOK()
	assertAPIError(reader.Post(path+"/invoices", nil), http.StatusForbidden, "FORBIDDEN")
	assertAPIError(reader.Delete(path), http.StatusForbidden, "FORBIDDEN")

	s.guest.AssertDatabaseHas("generators", db.Values{"id": template, "active": true})
	s.guest.AssertDatabaseCount("invoices", 0)
	s.guest.AssertDatabaseCount("expense_generators", 0)
}

func TestTemplateSupplyCodeCanBeKeptChangedAndCleared(t *testing.T) {
	s := newInvAPISession(t)
	list := s.base + "/generators"
	id := idOfJSON(s.api.PostJSON(list, generatorForm(s.contact("Buyer").ID, map[string]any{"reverse_charge_code": "0"})).AssertStatus(http.StatusCreated).AssertJSONPath("reverse_charge_code", "0"))
	path := list + "/" + itoa(id)
	s.api.PatchJSON(path, map[string]any{"name": "Changed"}).AssertOK().AssertJSONPath("reverse_charge_code", "0")
	invAPIInvalid(s.api.PatchJSON(path, map[string]any{"reverse_charge_code": "1234"}), "reverse_charge_code")
	s.api.PatchJSON(path, map[string]any{"reverse_charge_code": "12"}).AssertOK().AssertJSONPath("reverse_charge_code", "12")
	s.api.PatchJSON(path, map[string]any{"reverse_charge_code": nil}).AssertOK().AssertJSONPath("reverse_charge_code", nil)
}

func TestTheAPIPausesOnlyAnActiveSchedule(t *testing.T) {
	s := newInvAPISession(t)
	list := s.base + "/generators"
	buyer := s.contact("Buyer")
	create := func(start string) string {
		id := idOfJSON(s.api.PostJSON(list, recurringForm(buyer.ID, map[string]any{"start_on": start, "end_on": start})).AssertCreated())
		return list + "/" + itoa(id)
	}
	upcoming := create("2026-12-05")
	assertAPIError(s.api.Delete(upcoming+"/pause"), http.StatusUnprocessableEntity, "GENERATOR_ALREADY_ACTIVE")
	s.api.Post(upcoming+"/pause", nil).AssertOK()
	assertAPIError(s.api.Post(upcoming+"/pause", nil), http.StatusUnprocessableEntity, "GENERATOR_ALREADY_PAUSED")
	s.api.Get(upcoming).AssertJSONPath("state", "paused").AssertJSONPath("next_occurrence_on", "2026-12-05")
	finished := create("2026-12-03")
	s.guest.Command("invoices:issue-recurring").AssertSuccessful()
	assertAPIError(s.api.Post(finished+"/pause", nil), http.StatusUnprocessableEntity, "GENERATOR_FINISHED")
	assertAPIError(s.api.Delete(finished+"/pause"), http.StatusUnprocessableEntity, "GENERATOR_FINISHED")
	s.api.Get(finished).AssertJSONPath("state", "finished").AssertJSONPath("next_occurrence_on", "2027-01-03")
	s.guest.AssertDatabaseCount("invoices", 1)
}

func TestAnInventoryReferenceAloneCannotDisappearFromATemplate(t *testing.T) {
	s := newInvAPISession(t)
	buyer := s.contact("Buyer")
	item := addStock(t, s.web, "REF", nil)
	list := s.base + "/generators"
	fields := map[string]any{"lines": []any{map[string]any{"inventory_item_id": item.ID}}}
	s.api.PostJSON(list, generatorForm(buyer.ID, fields)).AssertUnprocessable().AssertJSONPathWhere[map[string]any]("errors", func(fields map[string]any) bool { return fields["lines.0.name"] != nil })
	g := saveGenerator(t, s.web, generatorForm(buyer.ID, nil))
	path := list + "/" + itoa(g.ID)
	s.api.PatchJSON(path, fields).AssertUnprocessable().AssertJSONPathWhere[map[string]any]("errors", func(fields map[string]any) bool { return fields["lines.0.name"] != nil })
	s.api.Get(path).AssertOK().AssertJSONPath("lines.0.name", "Hosting #m#/#y#")
	s.guest.AssertDatabaseCount("generators", 1)
}
