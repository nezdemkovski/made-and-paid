package feature_test

import (
	"bytes"
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"
)

func TestAnIsdocAttachedOnTheExpenseFormPrefillsIt(t *testing.T) {
	client, _ := inboxOwner(t)
	client.TravelTo(day(t, "2026-12-03"))

	res := client.From("/expenses/create").Upload("/files", nil, webtest.File{Field: "file", Name: "FV-301.isdoc", Content: isdocInvoice("FV-301", "27082440", "Konzultant s.r.o.", "false")}).
		AssertRedirect("/expenses/create").AssertFlash("uploadedFile.structured", true).AssertFlash("uploadedFile.name", "FV-301.isdoc")
	f := res.Flash[fileRef]("uploadedFile")
	client.From("/expenses/create").Upload("/files", nil, webtest.File{Field: "file", Name: "smlouva.pdf", Content: pdf}).
		AssertFlash("uploadedFile.structured", false)

	client.Get("/expenses/create?file_id="+itoa(f.ID)).AssertOK().
		AssertProp("values.isdoc.currency", "CZK").AssertProp("values.inbox_file", nil).AssertProp("values.original_number", "FV-301").
		AssertProp("values.payment_reference", "202611").AssertProp("values.issued_on", "2026-11-20").AssertProp("values.due_on", "2026-12-04").
		AssertProp("values.lines.0.name", "Konzultace").AssertProp("values.contact_id", nil)
	id := createSuggestedSupplier(t, client, "/expenses/create?file_id="+itoa(f.ID))
	client.AssertDatabaseHas("contacts", db.Values{"id": id, "name": "Konzultant s.r.o.", "type": "supplier"})
	client.Get("/expenses/create?file_id="+itoa(f.ID)).AssertProp("values.contact_id", id)
	client.AssertDatabaseCount("contacts", 1)
	client.AssertDatabaseHas("files", db.Values{"id": f.ID, "inbox_status": nil, "expense_id": nil})

	e := record(t, client, expenseForm(id, map[string]any{"attachment_ids": []int64{f.ID}}))
	assertErrorPage(client.Get("/expenses/create?file_id="+itoa(f.ID)), http.StatusNotFound)
	client.AssertDatabaseHas("files", db.Values{"id": f.ID, "expense_id": e.ID})

	foreign := stranger(client)
	alien := foreign.From("/expenses/create").Upload("/files", nil, webtest.File{Field: "file", Name: "cizi.isdoc", Content: isdocInvoice("CIZI-1", "11111111", "Cizí s.r.o.", "false")}).
		Flash[fileRef]("uploadedFile")
	assertErrorPage(client.Get("/expenses/create?file_id="+itoa(alien.ID)), http.StatusNotFound)
	client.AssertDatabaseMissing("contacts", db.Values{"name": "Cizí s.r.o."})
	client.AssertDatabaseHas("files", db.Values{"id": alien.ID, "expense_id": nil, "inbox_status": nil})
}

func TestLocalExpenseImportPreservesSupplierCountryAndRespectsCompanyCountry(t *testing.T) {
	doc := isdocInvoice("FV-302", "27082440", "Studio", "false")
	withoutCountry := bytes.Replace(doc, []byte("<Country><IdentificationCode>CZ</IdentificationCode></Country>"), nil, 1)
	foreign := bytes.Replace(doc, []byte(">CZ<"), []byte(">DE<"), 1)
	client, _ := inboxOwner(t)
	for _, tc := range []struct {
		content []byte
		country string
	}{{withoutCountry, "CZ"}, {foreign, "DE"}} {
		file := uploaded(t, client, tc.country+".isdoc", tc.content)
		client.Get("/expenses/create?inbox_file_id="+itoa(file.ID)).AssertOK().
			AssertProp("values.suggested_supplier.country", tc.country)
	}

	submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"country": "US", "name": "Studio"}).AssertRedirect("/dashboard")
	file := uploaded(t, client, "invoice.isdoc", doc)
	if file.Structured {
		t.Error("an .isdoc file is offered as structured to a company whose country reads no e-invoice format")
	}
	client.Get("/expenses/create?inbox_file_id="+itoa(file.ID)).AssertOK().
		AssertProp("values.isdoc", nil).AssertProp("values.suggested_supplier", nil).AssertProp("values.currency", "USD")
}
