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

func TestDomainErrorsUseTheInterfaceLanguage(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	locked := issue(t, client, invoiceForm(buyer.ID, nil))
	onInvoice(t, client, http.MethodPost, locked.ID, "/lock", nil)
	path := "/invoices/" + itoa(locked.ID)
	clientless := invoiceForm(0, map[string]any{"contact_id": nil})
	for _, tc := range []struct{ locale, field, flash, lookup, switched string }{
		{"en", "Choose a client", "Unlock this invoice first.", "Enter a valid company registration number.", "You switched accounts in another tab."},
		{"cs", "Vyberte odběratele", "Nejdřív fakturu odemkněte.", "Zadejte platné registrační číslo.", "V jiné kartě jste změnili účet."},
		{"de-DE", "Wählen Sie einen Kunden", "Entsperren Sie zuerst diese Rechnung.", "Geben Sie eine gültige Registernummer ein.", "Sie haben in einem anderen Tab das Konto gewechselt."},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			browser := asInertia(client).WithHeader("X-Interface-Language", tc.locale)
			submit(t, browser.From("/invoices/create"), http.MethodPost, "/invoices", clientless).
				AssertInvalidMessage("contact_id", tc.field).AssertFlash("error.message", tc.field)
			submit(t, browser.From(path), http.MethodDelete, path, nil).
				AssertFlash("error.code", "INVOICE_LOCKED").AssertFlash("error.message", tc.flash)
			lookUp(client.WithHeader("X-Interface-Language", tc.locale), "registryCompany", "registration=12x").
				AssertProp("registryCompany.error.code", "INVALID_REGISTRATION_NO").AssertProp("registryCompany.error.message", tc.lookup)
			bulk(t, browser, "invoices", map[string]any{"action": "lock", "ids": []int64{locked.ID}}).
				AssertFlash("bulkResult.skipped.0.reason", "INVOICE_LOCKED").AssertFlash("bulkResult.skipped.0.message", tc.flash)
			browser.WithHeader("X-Account-ID", "0").Delete(path).AssertStatus(http.StatusConflict).
				AssertJSONPath("code", "ACCOUNT_CHANGED").AssertJSONPathWhere[string]("message", func(m string) bool { return strings.HasPrefix(m, tc.switched) })
		})
	}
}

func TestAFirstPageLoadExplainsARefusalInTheUsersLanguage(t *testing.T) {
	client, _ := ownerClient(t)
	locked := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	onInvoice(t, client, http.MethodPost, locked.ID, "/lock", nil)
	edit := "/invoices/" + itoa(locked.ID) + "/edit"

	german := client.WithHeader("Accept-Language", "de-AT,de;q=0.9,en;q=0.8")
	german.Get(edit).AssertFlash("error.message", "Entsperren Sie zuerst diese Rechnung.")
	asInertia(client).WithHeader("X-Interface-Language", "en").Get("/dashboard").AssertOK()
	german.Get(edit).AssertFlash("error.message", "Unlock this invoice first.")
	submit(t, client, http.MethodPut, "/settings/interface", map[string]any{"interface_language": "cs"})
	german.Get(edit).AssertFlash("error.message", "Nejdřív fakturu odemkněte.")
}

func TestTheAPIKeepsEnglishErrorsWhateverLanguageARequestNames(t *testing.T) {
	o := newAPIOwner(t)
	api := apiAs(t, o, &o.user).WithHeader("X-Interface-Language", "cs").WithHeader("Accept-Language", "cs")
	const message = "Choose a client"
	assertAPIError(api.PostJSON(accountPath(o.account, "/invoices"), invoiceForm(0, map[string]any{"contact_id": nil})), http.StatusBadRequest, "CLIENT_REQUIRED").
		AssertExactJSON(map[string]any{"message": message, "code": "CLIENT_REQUIRED", "errors": map[string]any{"contact_id": []any{message}}})
	o.guest.AssertDatabaseCount("invoices", 0)
}
