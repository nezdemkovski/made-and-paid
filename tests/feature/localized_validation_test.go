package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestWebValidationUsesTheInterfaceLanguage(t *testing.T) {
	client := tests.New(t)
	for _, tc := range []struct{ locale, email string }{
		{"en", "The email field must be a valid email address."},
		{"cs", "Pole „e-mail“ musí obsahovat platnou e-mailovou adresu."},
		{"de-DE", "Das Feld „E-Mail-Adresse“ muss eine gültige E-Mail-Adresse enthalten."},
		{"de-AT", "Das Feld „E-Mail-Adresse“ muss eine gültige E-Mail-Adresse enthalten."},
		{"sk", "The email field must be a valid email address."},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			browser := asInertia(client.NewBrowser()).WithHeader("X-Interface-Language", tc.locale).From("/login")
			submit(t, browser, http.MethodPost, "/login", credentials("no-at-sign")).
				AssertRedirect("/login").AssertProp("errors.email", tc.email).AssertGuest()
		})
	}
}

func TestWebValidationLabelsTheRejectedInvoiceItemAndKeepsItsPosition(t *testing.T) {
	client, account := ownerClient(t)
	contact := addContact(t, client, map[string]any{"name": "Synthetic customer"})
	form := invoiceForm(contact.ID, map[string]any{
		"lines": []any{
			line("Consulting", "1", "20", "0"),
			line(strings.Repeat("a", 1001), "1", "10", "0"),
		},
	})
	browser := asInertia(client).WithHeader("X-Interface-Language", "de-AT").From("/invoices/create")
	submit(t, browser, http.MethodPost, "/invoices", form).
		AssertRedirect("/invoices/create").AssertInvalidMessage("lines.1.name", "Das Feld „Beschreibung (Position 2)“ darf höchstens 1000 Zeichen lang sein.")
	client.AssertDatabaseMissing("invoices", db.Values{"account_id": account.ID, "contact_id": contact.ID})
}

func TestWebValidationLabelsTheRejectedInvoiceTagAndKeepsItsPosition(t *testing.T) {
	client, account := ownerClient(t)
	contact := addContact(t, client, map[string]any{"name": "Synthetic customer"})
	tags := []string{"Consulting", strings.Repeat("a", 51)}
	browser := asInertia(client).WithHeader("X-Interface-Language", "de-AT")
	message := "Das Feld „Schlagwort (Position 2)“ darf höchstens 50 Zeichen lang sein."

	submit(t, browser.From("/invoices/create"), http.MethodPost, "/invoices", invoiceForm(contact.ID, map[string]any{"tags": tags})).
		AssertRedirect("/invoices/create").AssertInvalidMessage("tags.1", message)
	client.AssertDatabaseMissing("invoices", db.Values{"account_id": account.ID, "contact_id": contact.ID})
	client.AssertDatabaseMissing("tags", db.Values{"account_id": account.ID, "name": "Consulting"})

	invoice := issue(t, client, invoiceForm(contact.ID, map[string]any{"tags": []string{"Original"}}))
	path := "/invoices/" + itoa(invoice.ID)
	submit(t, browser.From(path), http.MethodPut, path+"/tags", map[string]any{"tags": tags}).
		AssertRedirect(path).AssertInvalidMessage("tags.1", message)
	invoicePage(client, invoice.ID).AssertProp("invoice.tags.0.name", "Original").AssertPropMissing("invoice.tags.1")
	client.AssertDatabaseMissing("tags", db.Values{"account_id": account.ID, "name": "Consulting"})
}
