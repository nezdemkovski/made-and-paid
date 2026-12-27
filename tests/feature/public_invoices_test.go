package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func tokenOf(t *testing.T, client *laraveltest.Client, id int64) string {
	t.Helper()
	return invoicePage(client, id).Prop[string]("invoice.token")
}

func ownerAndGuest(t *testing.T) (*laraveltest.Client, *laraveltest.Client, models.Account) {
	t.Helper()
	guest := tests.New(t)
	user := guest.Create(factories.User)
	account := memberOf(guest, user, models.RoleOwner, "Moje firma")
	return guest.ActingAs(&user), guest, account
}

func storedInvoice(t *testing.T, client *laraveltest.Client, id int64) models.Invoice {
	t.Helper()
	i, err := model.Find[models.Invoice](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return i
}

func TestAnIssuedInvoiceIsPublicByItsToken(t *testing.T) {
	client, guest, _ := ownerAndGuest(t)
	withBankAccount(client)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"private_note": "Jen pro nás"}))
	token := tokenOf(t, client, inv.ID)
	if len(token) != 32 {
		t.Fatalf("new invoice token has length %d, want 32", len(token))
	}
	invoicePage(client, inv.ID).AssertProp("invoice.public_url", "http://example.com/public/invoices/"+token)

	publicInvoice(guest, token).
		AssertProp("invoice.number", "2026-0001").
		AssertProp("invoice.total", "308.64").
		AssertProp("invoice.client.name", "Asseco Central Europe, a.s.").
		AssertProp("invoice.public_url", "http://example.com/public/invoices/"+token).
		AssertProp("invoice.private_note", nil).
		AssertProp("history", "last_5").
		AssertProp("paymentCode", "SPD*1.0*ACC:CZ4720100000002001234567*AM:308.64*CC:CZK*PT:IP*X-VS:20260001*MSG:ASSECO CENTRAL EUROPE, A.S.").
		AssertProp("attachments", []any{}).
		AssertProp("otherInvoices", []any{}).
		AssertProp("auth.user", nil)

	const previousToken = "abCD_12-xy"
	if _, err := db.Table("invoices").WhereEq("id", inv.ID).Update(client.Context(), db.Values{"token": previousToken}); err != nil {
		t.Fatal(err)
	}
	publicInvoice(guest, previousToken).AssertProp("invoice.number", "2026-0001")
}

func TestDraftsDeletedInvoicesAndUnknownTokensAreNotPublic(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	draft := issue(t, client, map[string]any{"draft": true, "issued_on": "2026-11-02", "lines": []any{}})
	trashed := issue(t, client, invoiceForm(buyer.ID, nil))
	draftToken, trashedToken := tokenOf(t, client, draft.ID), tokenOf(t, client, trashed.ID)
	submit(t, client, http.MethodDelete, "/invoices/"+itoa(trashed.ID), nil).AssertRedirect("/invoices")

	for _, token := range []string{draftToken, trashedToken, "nonexistent"} {
		assertErrorPage(client.Get("/public/invoices/"+token), http.StatusNotFound)
		for _, path := range []string{"", "/pdf", "/html", "/spayd", "/exports/isdoc"} {
			client.GetJSON("/public/invoices/"+token+path).AssertNotFound().AssertJSONPath("code", "INVOICE_NOT_FOUND")
		}
	}
}

func TestTheFirstViewByTheClientMarksTheInvoiceViewed(t *testing.T) {
	client, guest, account := ownerAndGuest(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	token := tokenOf(t, client, inv.ID)
	before := storedInvoice(t, client, inv.ID)

	publicInvoice(client, token)
	publicInvoice(joined(client, account, models.RoleRead), token)
	if storedInvoice(t, client, inv.ID).ViewedAt != nil {
		t.Fatal("a member's view is not the client's")
	}

	client.Travel(time.Hour)
	publicInvoice(stranger(client), token)
	viewed := storedInvoice(t, client, inv.ID)
	if viewed.ViewedAt == nil || !viewed.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatalf("viewed at %v, updated at %v (was %v)", viewed.ViewedAt, viewed.UpdatedAt, before.UpdatedAt)
	}

	client.Travel(time.Hour)
	publicInvoice(guest, token)
	if again := storedInvoice(t, client, inv.ID); !again.ViewedAt.Equal(*viewed.ViewedAt) {
		t.Fatal("only the first view is recorded")
	}
	invoicePage(client, inv.ID).AssertProp("invoice.viewed_at", viewed.ViewedAt.UTC().Format(time.RFC3339Nano))
}

func TestThePublicPageListsTheClientsOtherInvoicesByTheHistoryMode(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	other := addContact(t, client, map[string]any{"name": "Jiný klient"})
	var last invoiceView
	for day := 1; day <= 7; day++ {
		last = issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-11-0" + itoa(int64(day))}))
	}
	cancelled := issue(t, client, invoiceForm(buyer.ID, nil))
	onInvoice(t, client, http.MethodPost, cancelled.ID, "/cancellation", nil)
	issue(t, client, invoiceForm(other.ID, nil))
	token := tokenOf(t, client, last.ID)

	others := publicInvoice(client, token).AssertProp("history", "last_5").
		AssertProp("otherInvoices.0.number", "2026-0006").
		AssertProp("otherInvoices.0.display_status", "overdue").
		AssertProp("otherInvoices.0.document_type", "invoice").
		AssertProp("otherInvoices.4.number", "2026-0002").Prop[[]publicSibling]("otherInvoices")
	if len(others) != 5 {
		t.Fatalf("%d other invoices, want 5", len(others))
	}

	submit(t, client, http.MethodPut, "/settings/appearance", appearanceForm(map[string]any{"webinvoice_history": "portal"})).AssertRedirect("/settings/appearance")
	if others := publicInvoice(client, token).AssertProp("history", "portal").Prop[[]publicSibling]("otherInvoices"); len(others) != 6 {
		t.Fatalf("%d other invoices in the portal, want 6", len(others))
	}

	client.AssertDatabaseHas("contacts", db.Values{"id": buyer.ID})
	_, err := model.Query[models.Contact]().WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"webinvoice_history": models.WebinvoiceHistoryNone})
	if err != nil {
		t.Fatal(err)
	}
	publicInvoice(client, token).AssertProp("history", "none").AssertProp("otherInvoices", []any{})
}

type publicSibling struct {
	Number string `json:"number"`
	Token  string `json:"token"`
}

func publicInvoice(client *laraveltest.Client, token string) *webtest.Response {
	return client.Get("/public/invoices/" + token).AssertOK().AssertInertia("PublicInvoices/Show")
}

func TestThePublicDocumentsOfAnInvoice(t *testing.T) {
	client, guest, _ := ownerAndGuest(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	token := tokenOf(t, client, inv.ID)
	pdfs := httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 public"))

	guest.Get("/public/invoices/"+token+"/html").AssertOK().AssertHeader("Content-Type", "text/html; charset=utf-8").AssertSee("Faktura 2026-0001")
	guest.Get("/public/invoices/"+token+"/pdf?download=1").AssertOK().
		AssertHeader("Content-Type", "application/pdf").
		AssertHeader("Content-Disposition", `attachment; filename="moje-firma-2026-0001.pdf"`)
	pdfs.AssertSent(func(req *httpclienttest.Request) bool {
		return req.HasFile("files", "index.html") && strings.Contains(string(req.Files[0].Contents), "2026-0001")
	})
	guest.Get("/public/invoices/"+token+"/exports/isdoc").AssertOK().
		AssertHeader("Content-Disposition", `attachment; filename="2026-0001.isdoc"`).AssertSee("<ID>2026-0001</ID>")
	guest.GetJSON("/public/invoices/"+token+"/exports/peppol-ubl").AssertUnprocessable().AssertJSONPath("code", "DOCUMENT_INVALID").
		AssertJSONPath("faults", []any{"SUPPLIER_ADDRESS_REQUIRED"})
	guest.Get("/public/invoices/"+token).AssertOK().AssertProp("issuerCapabilities.invoiceFormats", []any{"isdoc", "peppol-ubl"})
	guest.GetJSON("/public/invoices/"+token+"/spayd").AssertNotFound().AssertJSONPath("code", "INVOICE_SPAYD_MISSING")
}

func TestThePublicInvoiceIsRateLimited(t *testing.T) {
	client, guest, _ := ownerAndGuest(t)
	buyer := asseco(t, client)
	token := tokenOf(t, client, issue(t, client, invoiceForm(buyer.ID, nil)).ID)
	guest.Freeze()

	guest.Freeze()
	for range 60 {
		publicInvoice(guest, token)
	}
	guest.Get("/public/invoices/" + token).AssertStatus(http.StatusTooManyRequests)
	guest.Get("/public/invoices/" + token + "/pdf").AssertStatus(http.StatusTooManyRequests)
	publicInvoice(guest.WithIP("203.0.113.7"), token)

	guest.Travel(time.Second)
	publicInvoice(guest, token)
	guest.Get("/public/invoices/" + token).AssertStatus(http.StatusTooManyRequests)
}

func TestAViewOfAnOlderCopyPreservesTheLastEdit(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	invoice := issue(t, client, invoiceForm(buyer.ID, nil))
	before := storedInvoice(t, client, invoice.ID)
	edited := before.UpdatedAt.Add(time.Hour)
	ctx := client.Context()
	if _, err := db.Table("invoices").WhereEq("id", invoice.ID).Update(ctx, db.Values{"updated_at": edited}); err != nil {
		t.Fatal(err)
	}
	if err := actions.MarkInvoiceViewed(ctx, before, nil); err != nil {
		t.Fatal(err)
	}
	after := storedInvoice(t, client, invoice.ID)
	if after.ViewedAt == nil || !after.UpdatedAt.Equal(edited) {
		t.Fatalf("viewed at %v, updated at %v, expected %v", after.ViewedAt, after.UpdatedAt, edited)
	}
}
