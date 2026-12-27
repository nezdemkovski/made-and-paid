package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/models"
)

func appearanceForm(overrides map[string]any) map[string]any {
	form := map[string]any{"theme": "flare", "theme_color": "#1A7F37", "show_qr": false, "header_cover": "cover-3", "condensed_lines": true, "supplier_title": "supplier", "invoice_qr_message": "qrplatba", "expense_qr_message": "supplier_name", "domestic_totals": false, "webinvoice_history": "portal", "pdf_name_with_slug": false}
	for k, v := range overrides {
		form[k] = v
	}
	return form
}

func TestDocumentsStartWithTheDefaultLook(t *testing.T) {
	client, _ := ownerClient(t)

	client.Get("/settings/appearance").AssertOK().AssertInertia("Appearance/Show").
		AssertProp("appearance.theme", "folio").AssertProp("appearance.theme_color", "#333333").
		AssertProp("appearance.show_qr", true).AssertProp("appearance.invoice_qr_message", "client_name")
}

func TestInvoiceDesignsPrintTheCustomerTaxTotalAndPaymentCode(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	withBankAccount(client)
	buyer := asseco(t, client)
	for _, design := range models.ThemeDesigns {
		submit(t, client, http.MethodPut, "/settings/appearance", appearanceForm(map[string]any{
			"theme": design.Value, "theme_color": design.Color, "show_qr": true,
		})).AssertRedirect("/settings/appearance")
		inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Vývoj", "2", "1000", "21")}}))
		html := htmlOf(client, inv.ID)
		for _, want := range []string{"l-" + string(design.Value), "Asseco Central Europe", "Vývoj", ">420,00 Kč<", "2 420,00 Kč", `<svg xmlns="http://www.w3.org/2000/svg"`} {
			if !strings.Contains(html, want) {
				t.Errorf("%s invoice missing %q", design.Name, want)
			}
		}
	}
}

func TestTheLookOfDocumentsIsChanged(t *testing.T) {
	client, account := ownerClient(t)

	submit(t, client, http.MethodPut, "/settings/appearance", appearanceForm(nil)).
		AssertRedirect("/settings/appearance").AssertFlash("toast.code", "APPEARANCE_SAVED").AssertProp("appearance.theme_color", "#1a7f37")

	client.AssertDatabaseHas("appearances", db.Values{"account_id": account.ID, "theme": "flare", "show_qr": false, "webinvoice_history": "portal"})
}

func TestAppearanceUpdatesOnlySubmittedFields(t *testing.T) {
	c, _ := ownerClient(t)
	submit(t, c, http.MethodPut, "/settings/appearance", map[string]any{"theme": "flare", "theme_color": "#ABCD99"}).AssertFlash("toast.code", "APPEARANCE_SAVED")
	submit(t, c, http.MethodPut, "/settings/appearance?tab=options", map[string]any{"invoice_qr_message": "qrplatba", "show_qr": false}).AssertFlash("toast.code", "APPEARANCE_SAVED").
		AssertProp("appearance.theme", "flare").AssertProp("appearance.theme_color", "#abcd99")
	submit(t, c, http.MethodPut, "/settings/appearance", map[string]any{"condensed_lines": true}).AssertFlash("toast.code", "APPEARANCE_SAVED").
		AssertProp("appearance.invoice_qr_message", "qrplatba").AssertProp("appearance.show_qr", false).AssertProp("appearance.condensed_lines", true)
}

func TestTheLookIsValidated(t *testing.T) {
	client, _ := ownerClient(t)

	submit(t, client, http.MethodPut, "/settings/appearance", appearanceForm(map[string]any{"theme": "neon", "theme_color": "red", "invoice_qr_message": "supplier_name"})).
		AssertInvalid("theme", "theme_color", "invoice_qr_message")
	client.Get("/settings/appearance").AssertProp("appearance.theme", "folio").AssertProp("appearance.show_qr", true)
}

func TestReadersCannotChangeTheLook(t *testing.T) {
	client, account := ownerClient(t)

	assertErrorPage(submit(t, joined(client, account, models.RoleRead), http.MethodPut, "/settings/appearance", appearanceForm(nil)), http.StatusForbidden)
	client.Get("/settings/appearance").AssertProp("appearance.theme", "folio").AssertProp("appearance.show_qr", true)
}

func TestTheLookIsPreviewedOnASampleInvoiceWithoutSavingIt(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	client.Get("/settings/appearance").AssertOK().AssertProp("slug", "moje-firma")

	html := string(client.PostJSON("/settings/appearance/preview", appearanceForm(map[string]any{"theme": "flare", "theme_color": "#AB12CD"})).
		AssertOK().AssertHeader("Content-Type", "text/html; charset=utf-8").Body)
	assertContains(t, html, "Malování zdí", "Štukování", "Firma s.r.o.", "2026-0008", "#ab12cd")
	client.AssertDatabaseMissing("invoices", db.Values{"account_id": account.ID})
	client.AssertDatabaseHas("appearances", db.Values{"account_id": account.ID, "theme": "folio"})

	client.PostJSON("/settings/appearance/preview", appearanceForm(map[string]any{"theme": "neon"})).AssertUnprocessable()
	submit(t, joined(client, account, models.RoleRead), http.MethodPost, "/settings/appearance/preview", appearanceForm(nil)).AssertForbidden()
}

func TestAnIssuedInvoiceKeepsTheLookItWasIssuedWith(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	submit(t, client, http.MethodPut, "/settings/appearance", appearanceForm(map[string]any{"theme_color": "#595959", "header_cover": "cover-2"})).AssertRedirect("/settings/appearance")
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	draft := issue(t, client, invoiceForm(buyer.ID, map[string]any{"draft": true}))

	submit(t, client, http.MethodPut, "/settings/appearance", appearanceForm(map[string]any{"theme": "studio", "theme_color": "#E11D48", "header_cover": "cover-3"})).AssertRedirect("/settings/appearance")
	submit(t, client, http.MethodPut, "/invoices/"+itoa(inv.ID), invoiceForm(buyer.ID, map[string]any{"note": "Změna po vystavení"})).AssertRedirectContains("/invoices/")

	html := htmlOf(client, inv.ID)
	assertContains(t, html, "#595959", "l-flare")
	assertLacks(t, html, "#e11d48")
	assertContains(t, string(client.Get("/public/invoices/"+inv.Token+"/html").AssertOK().Body), "#595959")
	assertContains(t, htmlOf(client, draft.ID), "#e11d48", "l-flare")
	next := issue(t, client, invoiceForm(buyer.ID, nil))
	assertContains(t, htmlOf(client, next.ID), "#e11d48", "l-studio")
}

func TestAnEstimateIsPrintedWithTheDefaultLook(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	submit(t, client, http.MethodPut, "/settings/appearance", appearanceForm(map[string]any{"theme": "flare", "theme_color": "#E11D48"})).AssertRedirect("/settings/appearance")
	e := offer(t, client, estimateForm(buyer.ID, nil))

	for _, html := range []string{
		string(client.Get("/estimates/" + itoa(e.ID) + "/html").AssertOK().Body),
		string(client.Get("/public/estimates/" + e.Token + "/html").AssertOK().Body),
	} {
		assertContains(t, html, "Nabídka NB2026-0001", "#333333")
		assertLacks(t, html, "#e11d48")
	}
}

func assertLacks(t *testing.T, doc string, unwanted ...string) {
	t.Helper()
	for _, u := range unwanted {
		if strings.Contains(doc, u) {
			t.Errorf("the document shows %q", u)
		}
	}
}

func TestSavingInvoiceOptionsStaysOnTheOptionsPage(t *testing.T) {
	client, _ := ownerClient(t)
	submit(t, client, http.MethodPut, "/settings/appearance?tab=options", appearanceForm(nil)).
		AssertRedirect("/settings/appearance?tab=options").AssertProp("tab", "options").AssertProp("appearance.invoice_qr_message", "qrplatba")
}

func TestIssuedForeignInvoicesKeepTheDomesticTotalOption(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	form := invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "exchange_rate": "27.485", "lines": []any{line("Design", "1", "200", "0")}})
	original := issue(t, client, form)
	submit(t, client, http.MethodPut, "/settings/appearance", appearanceForm(map[string]any{"domestic_totals": false})).AssertRedirect("/settings/appearance")
	fresh := issue(t, client, form)
	assertContains(t, htmlOf(client, original.ID), "27,485")
	assertLacks(t, htmlOf(client, fresh.ID), "27,485")
	client.AssertDatabaseHas("invoices", db.Values{"id": original.ID, "total_local": "5497.00"})
}

func TestAppearancePreviewUsesDocumentLanguageAndLocalCurrency(t *testing.T) {
	for _, tc := range []struct{ country, language, currency, sample, client, title, symbol string }{
		{"CZ", "en", "CZK", "Consulting", "Firma s.r.o.", "Invoice", "CZK"},
		{"DE", "de", "EUR", "Beratung", "Example Studio", "Rechnung", "€"},
		{"SK", "sk", "EUR", "Poradenstvo", "Example Studio", "Faktúra", "€"},
		{"GB", "cs", "GBP", "Malování zdí", "Example Studio", "Faktura", "£"},
		{"US", "en", "EUR", "Consulting", "Example Studio", "Invoice", "US$"},
	} {
		t.Run(tc.country, func(t *testing.T) {
			client, account := ownerClient(t)
			companyIn(t, client, account, tc.country)
			submit(t, client, http.MethodPut, "/settings/documents", documentsForm(map[string]any{
				"language": tc.language, "currency": tc.currency, "default_vat_rate": 0,
			})).AssertValid()
			html := string(client.PostJSON("/settings/appearance/preview", appearanceForm(nil)).AssertOK().Body)
			assertContains(t, html, tc.sample, tc.client, tc.title, tc.symbol)
			sample := client.Get("/settings/appearance").AssertOK().Prop[string]("themes.0.sample")
			assertContains(t, sample, `<html lang="`+tc.language+`">`, tc.title, tc.symbol)
			client.AssertDatabaseMissing("invoices", db.Values{"account_id": account.ID})
		})
	}
}
