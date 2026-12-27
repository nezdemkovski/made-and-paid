package feature_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"
)

type tagRef struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

func tagsPage(client *laraveltest.Client) *webtest.Response {
	return client.Get("/settings/tags").AssertOK().AssertInertia("Tags/Index")
}

func addTag(t *testing.T, client *laraveltest.Client, name, color string) tagRef {
	t.Helper()
	body := map[string]any{"name": name}
	if color != "" {
		body["color"] = color
	}
	created := submit(t, client, http.MethodPost, "/settings/tags", body).AssertRedirect("/settings/tags").AssertFlash("toast.code", "TAG_CREATED")
	for _, tag := range created.Prop[[]tagRef]("tags") {
		if tag.Name == strings.Join(strings.Fields(name), " ") {
			created.AssertFlash("createdSettingId", tag.ID)
			return tag
		}
	}
	t.Fatalf("no tag %q", name)
	return tagRef{}
}

func TestTagsAreCreatedRenamedAndDeletedInTheSettings(t *testing.T) {
	client, _ := ownerClient(t)

	first := addTag(t, client, "  Zakázka   Brno ", "")
	if first.Name != "Zakázka Brno" || first.Color != "#EE634C" {
		t.Fatalf("first tag %+v", first)
	}
	second := addTag(t, client, "Provoz", "#29b973")
	if second.Color != "#29B973" {
		t.Fatalf("color %q", second.Color)
	}
	submit(t, client.From("/settings/tags"), http.MethodPost, "/settings/tags", map[string]any{"name": "provoz"}).AssertRedirectBackWithErrors("name")
	submit(t, client.From("/settings/tags"), http.MethodPost, "/settings/tags", map[string]any{"name": "Nový", "color": "#123456"}).AssertRedirectBackWithErrors("color")
	submit(t, client.From("/settings/tags"), http.MethodPost, "/settings/tags", map[string]any{"name": ""}).AssertRedirectBackWithErrors("name")
	tagsPage(client).AssertProp("colors.0", "#EE634C").AssertProp("tags.0.name", "Provoz").AssertProp("tags.1.name", "Zakázka Brno")

	submit(t, client, http.MethodPut, "/settings/tags/"+itoa(first.ID), map[string]any{"name": "Zakázka Praha", "color": "#3A56EC"}).
		AssertRedirect("/settings/tags").AssertFlash("toast.code", "TAG_SAVED")
	submit(t, client.From("/settings/tags"), http.MethodPut, "/settings/tags/"+itoa(first.ID), map[string]any{"name": "PROVOZ"}).AssertRedirectBackWithErrors("name")
	submit(t, client, http.MethodPut, "/settings/tags/"+itoa(second.ID), map[string]any{"name": "provoz"}).AssertRedirect("/settings/tags")
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, map[string]any{"tags": []string{"Zakázka Praha"}}))

	submit(t, client, http.MethodDelete, "/settings/tags/"+itoa(first.ID), nil).AssertRedirect("/settings/tags").AssertFlash("toast.code", "TAG_DELETED")
	tagsPage(client).AssertProp("tags.0.name", "provoz").AssertProp("tags.0.color", "#29B973")
	invoicePage(client, inv.ID).AssertProp("invoice.tags", []any{})
}

func TestADocumentIsTaggedOnItsPageAndFromItsForm(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"tags": []string{"Zakázka", " zakázka ", "Brno"}}))
	invoicePage(client, inv.ID).AssertProp("invoice.tags.0.name", "Zakázka").AssertProp("invoice.tags.1.name", "Brno").
		AssertProp("tags.1.name", "Zakázka")

	onInvoice(t, client, http.MethodPut, inv.ID, "/tags", map[string]any{"tags": []string{"Projekt", "zakázka"}}).
		AssertFlash("toast.code", "TAGS_SAVED").AssertProp("invoice.tags.0.name", "Projekt").AssertProp("invoice.tags.1.name", "Zakázka")
	onInvoice(t, client, http.MethodPost, inv.ID, "/lock", nil)
	onInvoice(t, client, http.MethodPut, inv.ID, "/tags", map[string]any{"tags": []string{"Zamčeno"}}).AssertProp("invoice.tags.0.name", "Zamčeno")

	tagsPage(client).AssertPropCount("tags", 4).
		AssertProp("tags.3.name", "Zamčeno").AssertProp("tags.3.invoice_count", 1).
		AssertProp("tags.2.invoice_count", 0)
	tooMany := []string{}
	for i := range 21 {
		tooMany = append(tooMany, "Štítek "+itoa(int64(i)))
	}
	submit(t, client.From("/invoices/"+itoa(inv.ID)), http.MethodPut, "/invoices/"+itoa(inv.ID)+"/tags", map[string]any{"tags": tooMany}).
		AssertRedirectBackWithErrors("tags")

	duplicate := submit(t, client, http.MethodPost, "/invoices/"+itoa(inv.ID)+"/duplicates", nil).Prop[invoiceView]("invoice")
	invoicePage(client, duplicate.ID).AssertProp("invoice.tags.0.name", "Zamčeno")
	client.Get("/invoices/create?from="+itoa(inv.ID)).AssertOK().AssertProp("values.tags", []any{"Zamčeno"})
}

func TestDocumentFormsKeepOmittedTagsAndClearAnEmptyList(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	initial := map[string]any{"tags": []string{"Brno", "Praha"}}
	invoice := issue(t, client, invoiceForm(buyer.ID, initial))
	estimate := offer(t, client, estimateForm(buyer.ID, initial))
	expense := record(t, client, expenseForm(buyer.ID, initial))

	for _, doc := range []struct {
		path string
		prop string
		form func(int64, map[string]any) map[string]any
	}{
		{"/invoices/" + itoa(invoice.ID), "invoice.tags", invoiceForm},
		{"/estimates/" + itoa(estimate.ID), "estimate.tags", estimateForm},
		{"/expenses/" + itoa(expense.ID), "expense.tags", expenseForm},
	} {
		t.Run(doc.prop, func(t *testing.T) {
			original := client.Get(doc.path).AssertOK().Prop[[]tagRef](doc.prop)
			submit(t, client, http.MethodPut, doc.path, doc.form(buyer.ID, nil)).
				AssertRedirect(doc.path).AssertProp(doc.prop, original)
			submit(t, client, http.MethodPut, doc.path, doc.form(buyer.ID, map[string]any{"tags": []string{" praha ", "BRNO", "Praha"}})).
				AssertRedirect(doc.path).AssertProp(doc.prop, []tagRef{original[1], original[0]})
			submit(t, client, http.MethodPut, doc.path, doc.form(buyer.ID, map[string]any{"tags": []string{}})).
				AssertRedirect(doc.path).AssertProp(doc.prop, []any{})
		})
	}
}

func TestListsFilterByTagAndKeepTheTagsInOrder(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	tagged := issue(t, client, invoiceForm(buyer.ID, map[string]any{"tags": []string{"Filtr", "Druhý"}}))
	issue(t, client, invoiceForm(buyer.ID, nil))
	filter := tagsPage(client).Prop[[]tagRef]("tags")[1]

	invoiceList(client, "?tag_id="+itoa(filter.ID)).AssertProp("invoices.total", 1).AssertProp("invoices.data.0.id", tagged.ID).
		AssertProp("invoices.data.0.tags.0.name", "Filtr").AssertProp("invoices.data.0.tags.1.name", "Druhý").AssertProp("filters.tag_ids", []int64{filter.ID})
	invoiceList(client, "").AssertProp("invoices.total", 2).AssertProp("invoices.data.0.tags", []any{})

	expense := record(t, client, expenseForm(buyer.ID, map[string]any{"tags": []string{"První", "Druhý"}}))
	record(t, client, expenseForm(buyer.ID, nil))
	expensePage(client, expense.ID).AssertProp("expense.tags.0.name", "První").AssertProp("expense.tags.1.name", "Druhý")
	second := expensePage(client, expense.ID).Prop[tagRef]("expense.tags.1")
	tagsPage(client).AssertProp("tags.0.id", second.ID).
		AssertProp("tags.0.invoice_count", 1).AssertProp("tags.0.expense_count", 1)
	expenseList(client, "?tag_id="+itoa(second.ID)).AssertProp("expenses.total", 1).AssertProp("expenses.data.0.id", expense.ID).
		AssertProp("expenses.data.0.tags.1.name", "Druhý")
	onExpense(t, client, http.MethodPut, expense.ID, "/tags", map[string]any{"tags": []string{}}, "TAGS_SAVED").AssertProp("expense.tags", []any{})

	est := offer(t, client, estimateForm(buyer.ID, map[string]any{"tags": []string{"Nabídka"}}))
	estimatePage(client, est.ID).AssertProp("estimate.tags.0.name", "Nabídka")
	offered := estimatePage(client, est.ID).Prop[tagRef]("estimate.tags.0")
	estimateList(client, "?tag_id="+itoa(offered.ID)).AssertProp("estimates.total", 1).AssertProp("estimates.data.0.tags.0.name", "Nabídka")
	estimateList(client, "?tag_id="+itoa(second.ID)).AssertProp("estimates.total", 0)
	submit(t, client, http.MethodPut, "/estimates/"+itoa(est.ID)+"/tags", map[string]any{"tags": []string{"Jiná"}}).
		AssertRedirect("/estimates/"+itoa(est.ID)).AssertProp("estimate.tags.0.name", "Jiná")
}

func TestARecurringExpenseTagsTheExpensesItCreates(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)

	g := saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, map[string]any{"tags": []string{"Nájem", "nájem", "Kancelář"}}))
	expenseGeneratorPage(client, g.ID).AssertProp("generator.tags", []any{"Nájem", "Kancelář"})
	created := createdFrom(t, client, g.ID)
	if len(created) != 1 {
		t.Fatalf("created %d", len(created))
	}
	expensePage(client, created[0].ID).AssertProp("expense.tags.0.name", "Nájem").AssertProp("expense.tags.1.name", "Kancelář")
}

func TestTheTagReportCountsEveryDocumentCarryingTheTag(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	sell(t, client, buyer.ID, "2026-03-02", "1000", map[string]any{"tags": []string{"Brno", "Praha"}})
	sell(t, client, buyer.ID, "2026-04-02", "500", map[string]any{"tags": []string{"Praha"}})
	sell(t, client, buyer.ID, "2026-04-03", "70", nil)
	cost := record(t, client, expenseForm(buyer.ID, map[string]any{"issued_on": "2026-03-05", "lines": []any{line("Nájem", "1", "300", "0")}, "tags": []string{"Praha"}}))
	tags := tagsPage(client).Prop[[]tagRef]("tags")
	brno, praha := tags[0], tags[1]

	client.Get("/reports/period?year=2026&period=years").AssertOK().
		AssertProp("period.tags.0.tag_id", nil).AssertProp("period.tags.0.income", "70.00").
		AssertProp("period.tags.1.name", "Brno").AssertProp("period.tags.1.color", brno.Color).AssertProp("period.tags.1.income", "1000.00").
		AssertProp("period.tags.2.name", "Praha").AssertProp("period.tags.2.income", "500.00").AssertProp("period.tags.2.expenses", "300.00")

	client.Get("/reports/tags?tag="+itoa(praha.ID)).AssertOK().AssertInertia("Reports/Tags").
		AssertProp("filters.tag", itoa(praha.ID)).AssertProp("filters.year", 2026).
		AssertProp("report.tag.name", "Praha").
		AssertProp("report.totals", map[string]any{"income": "1500.00", "expenses": "300.00", "result": "1200.00"}).
		AssertProp("report.months.2.key", "2026-03").AssertProp("report.months.2.income", "1000.00").AssertProp("report.months.2.expenses", "300.00").
		AssertProp("report.months.3.income", "500.00").AssertProp("report.months.3.profit", "500.00").
		AssertProp("report.invoices.0.tags.0.name", "Praha").AssertProp("report.expenses.0.id", cost.ID).
		AssertProp("report.documents.0.kind", "invoice").AssertProp("report.documents.0.date", "2026-04-02")
	unused := addTag(t, client, "Zlín", "")
	if got := client.Get("/reports/tags?tag=none").AssertOK().Prop[[]tagRef]("tags"); fmt.Sprint(got) != fmt.Sprint([]tagRef{brno, praha, unused}) {
		t.Errorf("the report's tags %+v", got)
	}
	stranger(client).Get("/reports/tags").AssertOK().AssertProp("tags", []any{})
	client.Get("/reports/tags?tag=none").AssertOK().AssertProp("report.tag", nil).
		AssertProp("report.totals.income", "70.00").AssertProp("report.invoices.0.client_name", "Asseco Central Europe, a.s.")
	assertErrorPage(client.Get("/reports/tags?tag=abc"), http.StatusNotFound)
	assertErrorPage(stranger(client).Get("/reports/tags?tag="+itoa(praha.ID)), http.StatusNotFound)
}

func TestAnotherAccountsTagsStayItsOwn(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	tags := map[string]any{"tags": []string{"Tajné"}}
	inv := issue(t, client, invoiceForm(buyer.ID, tags))
	est := offer(t, client, estimateForm(buyer.ID, tags))
	exp := record(t, client, expenseForm(buyer.ID, tags))
	secret := tagsPage(client).Prop[[]tagRef]("tags")[0]

	other := stranger(client)
	tagsPage(other).AssertProp("tags", []any{})
	assertErrorPage(submit(t, other, http.MethodPut, "/settings/tags/"+itoa(secret.ID), map[string]any{"name": "Ukradeno"}), http.StatusNotFound)
	assertErrorPage(submit(t, other, http.MethodDelete, "/settings/tags/"+itoa(secret.ID), nil), http.StatusNotFound)
	assertErrorPage(submit(t, other, http.MethodPut, "/invoices/"+itoa(inv.ID)+"/tags", map[string]any{"tags": []string{"Cizí"}}), http.StatusNotFound)
	assertErrorPage(submit(t, other, http.MethodPut, "/estimates/"+itoa(est.ID)+"/tags", map[string]any{"tags": []string{"Cizí"}}), http.StatusNotFound)
	assertErrorPage(submit(t, other, http.MethodPut, "/expenses/"+itoa(exp.ID)+"/tags", map[string]any{"tags": []string{"Cizí"}}), http.StatusNotFound)
	local := addTag(t, other, "Tajné", "")
	otherBuyer := asseco(t, other)
	own := issue(t, other, invoiceForm(otherBuyer.ID, tags))
	ownEstimate := offer(t, other, estimateForm(otherBuyer.ID, tags))
	ownExpense := record(t, other, expenseForm(otherBuyer.ID, tags))
	invoiceList(other, "?tag_id="+itoa(local.ID)).AssertProp("invoices.data.0.id", own.ID)
	invoiceList(other, "?tag_id="+itoa(secret.ID)).AssertProp("invoices.total", 0)
	estimateList(other, "?tag_id="+itoa(secret.ID)).AssertProp("estimates.total", 0)
	expenseList(other, "?tag_id="+itoa(secret.ID)).AssertProp("expenses.total", 0)
	estimatePage(other, ownEstimate.ID).AssertProp("estimate.tags.0.id", local.ID)
	expensePage(other, ownExpense.ID).AssertProp("expense.tags.0.id", local.ID)

	client.AssertDatabaseHas("tags", db.Values{"id": secret.ID, "name": "Tajné"})
	invoicePage(client, inv.ID).AssertPropCount("invoice.tags", 1).AssertProp("invoice.tags.0.id", secret.ID)
	estimatePage(client, est.ID).AssertPropCount("estimate.tags", 1).AssertProp("estimate.tags.0.id", secret.ID)
	expensePage(client, exp.ID).AssertPropCount("expense.tags", 1).AssertProp("expense.tags.0.id", secret.ID)
	tagsPage(client).AssertPropCount("tags", 1).AssertProp("tags.0.id", secret.ID)
}
