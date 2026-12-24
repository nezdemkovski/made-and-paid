package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
)

const gotenbergConvert = "/forms/chromium/convert/html"

func htmlOf(client *laraveltest.Client, id int64) string {
	return string(client.Get("/invoices/"+itoa(id)+"/html").AssertOK().AssertHeader("Content-Type", "text/html; charset=utf-8").Body)
}

func TestTheInvoiceHtmlIsWrittenInTheInvoicesLanguage(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)

	cases := []struct {
		language string
		texts    []string
	}{
		{"cs", []string{`<html lang="cs">`, "Faktura 2026-0001", "Dodavatel", "Odběratel", "Datum splatnosti", "16. 11. 2026", "Neplátce DPH", "308,64 Kč", "Převodem"}},
		{"sk", []string{`<html lang="sk">`, "Faktúra 2026-0002", "Dodávateľ", "Odberateľ", "Dátum splatnosti", "Variabilný symbol", "Neplatiteľ DPH", "308,64 CZK", "Prevodom"}},
		{"en", []string{`<html lang="en">`, "Invoice 2026-0003", "Supplier", "Customer", "Due date", "16/11/2026", "Not a VAT payer", "CZK 308.64", "Bank transfer"}},
		{"de", []string{`<html lang="de">`, "Rechnung 2026-0004", "Lieferant", "Kunde", "Fälligkeitsdatum", "16.11.2026", "Nicht umsatzsteuerpflichtig", "308,64 CZK", "Überweisung"}},
	}
	for _, c := range cases {
		inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"language": c.language}))
		html := htmlOf(client, inv.ID)
		for _, want := range append(c.texts, "Asseco Central Europe, a.s.", "Vývoj", "2,5") {
			if c.language == "en" && want == "2,5" {
				want = "2.5"
			}
			if !strings.Contains(html, want) {
				t.Errorf("%s: the HTML lacks %q", c.language, want)
			}
		}
	}
}

func TestAVatPayersInvoiceHtmlShowsVatPerRate(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Služba A", "3", "1000", "21"), line("Služba B", "2", "250.555", "12")}}))

	html := htmlOf(client, inv.ID)
	for _, want := range []string{
		"DIČ", "CZ87654326", "Datum zdan. plnění", "21 %", "12 %", "3 000,00 Kč", "630,00 Kč", "501,11 Kč", "60,13 Kč",
		"4 191,24 Kč",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("the HTML lacks %q", want)
		}
	}
	if strings.Contains(html, "Neplátce DPH") {
		t.Error("a VAT payer is not a non-payer")
	}
}

func TestTheQrPaymentOfACzkInvoiceWithAnIban(t *testing.T) {
	client, _ := ownerClient(t)
	withBankAccount(client)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	token := tokenOf(t, client, inv.ID)

	if html := htmlOf(client, inv.ID); !strings.Contains(html, `<div class="qr"><svg xmlns="http://www.w3.org/2000/svg"`) || !strings.Contains(html, "QR Platba") {
		t.Error("the HTML has no QR payment")
	}
	spayd := client.Get("/public/invoices/"+token+"/spayd").AssertOK().
		AssertHeader("Content-Type", "application/x-shortpaymentdescriptor; charset=utf-8").Body
	if want := "SPD*1.0*ACC:CZ4720100000002001234567*AM:308.64*CC:CZK*PT:IP*X-VS:20260001*MSG:ASSECO CENTRAL EUROPE, A.S."; string(spayd) != want {
		t.Errorf("the SPAYD is %q, want %q", spayd, want)
	}
	large := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Dodávka", "1", "10000000", "0")}}))
	if got, want := string(client.Get("/public/invoices/"+tokenOf(t, client, large.ID)+"/spayd").AssertOK().Body), "SPD*1.0*ACC:CZ4720100000002001234567*CC:CZK*PT:IP*X-VS:20260002*MSG:ASSECO CENTRAL EUROPE, A.S."; got != want {
		t.Errorf("the SPAYD of 10,000,000 CZK is %q, want %q", got, want)
	}

	submit(t, client, http.MethodPut, "/settings/appearance", appearanceForm(map[string]any{"show_qr": false})).AssertRedirect("/settings/appearance")
	assertContains(t, htmlOf(client, inv.ID), `class="qr"`)
	again := client.Get("/public/invoices/" + token + "/spayd").AssertOK().Body
	if string(again) != string(spayd) {
		t.Fatalf("original payment descriptor changed to %s", again)
	}
	fresh := issue(t, client, invoiceForm(buyer.ID, nil))
	assertLacks(t, htmlOf(client, fresh.ID), `class="qr"`)
}

func TestTheQrPaymentOutsideCzechiaIsASepaTransferInEuros(t *testing.T) {
	for _, tc := range []struct {
		country, currency, want string
	}{
		{country: "DE", currency: "EUR", want: "BCD\n002\n1\nSCT\nCOBADEFFXXX\nMoje firma\nDE89370400440532013000\nEUR100.00\n\n\n2026-0001 BUYER"},
		{country: "US", currency: "USD"},
	} {
		t.Run(tc.country, func(t *testing.T) {
			client, account := ownerClient(t)
			companyIn(t, client, account, tc.country)
			client.Post("/settings/user/confirm-password", url.Values{"password": {factoryPassword}}).AssertValid()
			submit(t, client, http.MethodPost, "/settings/bank-accounts", map[string]any{"name": "Commerzbank", "currency": tc.currency, "iban": "DE89370400440532013000", "swift_bic": "COBADEFFXXX"}).
				AssertRedirect("/settings/bank-accounts").AssertValid()
			buyer := addContact(t, client, map[string]any{"name": "Buyer", "country": "CZ"})
			inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": tc.currency, "lines": []any{line("Design", "1", "100", "0")}}))
			token := tokenOf(t, client, inv.ID)

			page := client.Get("/public/invoices/"+token).AssertOK().AssertProp("issuerCapabilities.paymentQRCode", false)
			client.GetJSON("/public/invoices/"+token+"/spayd").AssertNotFound().AssertJSONPath("code", "INVOICE_SPAYD_MISSING")
			if tc.want == "" {
				page.AssertProp("paymentCode", nil)
				assertLacks(t, htmlOf(client, inv.ID), `class="qr"`)
				return
			}
			page.AssertProp("paymentCode", tc.want)
			assertContains(t, htmlOf(client, inv.ID), `<div class="qr"><svg xmlns="http://www.w3.org/2000/svg"`)
		})
	}
}

func TestAnInvoicePaidInCashHasNoQrPayment(t *testing.T) {
	client, _ := ownerClient(t)
	withBankAccount(client)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"payment_method": "cash"}))

	client.GetJSON("/public/invoices/"+tokenOf(t, client, inv.ID)+"/spayd").AssertNotFound().AssertJSONPath("code", "INVOICE_SPAYD_MISSING")
	if html := htmlOf(client, inv.ID); strings.Contains(html, `class="qr"`) || !strings.Contains(html, "Hotově") {
		t.Error("a cash invoice shows no QR payment and its payment method")
	}
}

func TestAPaidInvoiceHasNoQrPayment(t *testing.T) {
	client, _ := ownerClient(t)
	withBankAccount(client)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	onInvoice(t, client, http.MethodPost, inv.ID, "/paid", nil).AssertProp("invoice.status", "paid")

	client.GetJSON("/public/invoices/"+tokenOf(t, client, inv.ID)+"/spayd").AssertNotFound().AssertJSONPath("code", "INVOICE_SPAYD_MISSING")
	if html := htmlOf(client, inv.ID); strings.Contains(html, `class="qr"`) {
		t.Error("nothing is left to pay by QR")
	}
}

func TestTheInvoicePdfIsPrintedByGotenberg(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	pdfs := httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 fake")).PreventStrayRequests()

	res := client.Get("/invoices/"+itoa(inv.ID)+"/pdf").AssertOK().
		AssertHeader("Content-Type", "application/pdf").
		AssertHeader("Content-Disposition", `inline; filename="moje-firma-2026-0001.pdf"`)
	if string(res.Body) != "%PDF-1.7 fake" {
		t.Fatalf("the PDF is %q", res.Body)
	}
	client.Get("/invoices/"+itoa(inv.ID)+"/pdf?download=1").AssertOK().
		AssertHeader("Content-Disposition", `attachment; filename="moje-firma-2026-0001.pdf"`)

	pdfs.AssertSentCount(2)
	pdfs.AssertSent(func(req *httpclienttest.Request) bool {
		if req.Method != http.MethodPost || !req.HasFile("files", "index.html") || req.Data()["printBackground"] != "true" || req.Data()["marginTop"] != "0" {
			return false
		}
		html := string(req.Files[0].Contents)
		selfContained := !strings.Contains(html, `src="http`) && !strings.Contains(html, "url(http")
		return strings.Contains(html, "Faktura 2026-0001") && strings.Contains(html, "font/woff2;base64,") && selfContained
	})
}

func TestThePdfFileNameLeavesTheSlugOutWhenTheAppearanceSaysSo(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"number": "FA 7/2026"}))
	httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF"))
	submit(t, client, http.MethodPut, "/settings/appearance", appearanceForm(map[string]any{"pdf_name_with_slug": false})).AssertRedirect("/settings/appearance")

	client.Get("/invoices/"+itoa(inv.ID)+"/pdf").AssertOK().AssertHeader("Content-Disposition", `inline; filename="FA-7-2026.pdf"`)
}

func TestAFailingPdfServiceAnswers502(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	httpclienttest.New(client).
		Respond(gotenbergConvert, httpclienttest.NewSequence(httpclienttest.Status(http.StatusServiceUnavailable), httpclienttest.FailedConnection()))

	for range 2 {
		client.GetJSON("/invoices/"+itoa(inv.ID)+"/pdf").AssertStatus(http.StatusBadGateway).AssertJSONPath("code", "PDF_UNAVAILABLE")
	}
}

func TestAnotherAccountsInvoiceHasNoPdfOrHtml(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	other := stranger(client)

	for _, path := range []string{"/pdf", "/html"} {
		other.GetJSON("/invoices/"+itoa(inv.ID)+path).AssertNotFound().AssertJSONPath("code", "INVOICE_NOT_FOUND")
		assertErrorPage(other.Get("/invoices/"+itoa(inv.ID)+path), http.StatusNotFound)
	}
}

func TestAnEUSaleOfGoodsStatesItsExemptionInsteadOfTheReverseChargeNote(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	becomeVatPayer(t, client)
	buyer := addContact(t, client, map[string]any{"name": "D GmbH", "country": "DE", "vat_no": "DE123456788"})
	reverseCharge := "Faktura je v režimu přenesené daňové povinnosti. Daň odvede zákazník."
	exempt := "Osvobozeno od daně: dodání zboží do jiného členského státu (čl. 138 směrnice 2006/112/ES)."
	triangulation := "Třístranný obchod (čl. 141 a 197 směrnice 2006/112/ES). Daň odvede zákazník."
	goods := line("Zboží", "1", "1000", "0")
	goods["vat_treatment"] = "intra-community"
	form := map[string]any{"lines": []any{goods}, "language": "cs"}
	explicit := sell(t, client, buyer.ID, "2026-12-13", "1000", form)
	assertContains(t, htmlOf(client, explicit.ID), exempt)
	invoicePage(client, explicit.ID).AssertProp("invoice.supply_note", "exempt_eu_goods")
	lookUpOnForm(client, "/invoices/create", "preview", invoiceForm(buyer.ID, form)).AssertProp("preview.supply_note", "exempt_eu_goods")
	for _, sale := range []struct{ code, language, note, want string }{
		{"0", "cs", "exempt_eu_goods", exempt},
		{"1", "cs", "exempt_eu_goods", exempt},
		{"2", "cs", "triangulation", triangulation},
		{"3", "cs", "reverse_charge", reverseCharge},
		{"0", "sk", "exempt_eu_goods", "Oslobodené od dane: dodanie tovaru do iného členského štátu (čl. 138 smernice 2006/112/ES)."},
		{"0", "en", "exempt_eu_goods", "Exempt intra-Community supply of goods (Article 138 of Directive 2006/112/EC)."},
		{"0", "de", "exempt_eu_goods", "Steuerfreie innergemeinschaftliche Lieferung (Art. 138 der Richtlinie 2006/112/EG)."},
		{"2", "de", "triangulation", "Innergemeinschaftliches Dreiecksgeschäft (Art. 141 und 197 der Richtlinie 2006/112/EG). Steuerschuldnerschaft des Leistungsempfängers."},
	} {
		inv := sell(t, client, buyer.ID, "2026-12-13", "1000", map[string]any{
			"transferred_tax_liability": true, "reverse_charge_code": sale.code, "language": sale.language,
		})
		html := htmlOf(client, inv.ID)
		for _, note := range []string{reverseCharge, exempt, triangulation} {
			if note != sale.want && strings.Contains(html, note) {
				t.Errorf("code %s (%s) prints %q", sale.code, sale.language, note)
			}
		}
		if !strings.Contains(html, sale.want) {
			t.Errorf("code %s (%s) lacks %q", sale.code, sale.language, sale.want)
		}
		invoicePage(client, inv.ID).AssertProp("invoice.supply_note", sale.note)
		lookUpOnForm(client, "/invoices/create", "preview", invoiceForm(buyer.ID, map[string]any{
			"transferred_tax_liability": true, "reverse_charge_code": sale.code, "lines": []any{line("Zboží", "1", "1000", "0")},
		})).AssertProp("preview.supply_note", sale.note)
	}
}

func TestOnlyACzechIssuerPrintsTheCzechSupplyNotes(t *testing.T) {
	client, _ := ownerClient(t)
	submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"name": "Seller", "country": "DE", "vat_mode": "vat_payer", "vat_no": "DE123456788"}).AssertRedirect("/dashboard")
	buyer := addContact(t, client, map[string]any{"name": "Kupec s.r.o.", "country": "SK", "vat_no": "SK2022222202"})
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"language": "de", "transferred_tax_liability": true, "lines": []any{line("Ware", "1", "1000", "0")}}))
	html := htmlOf(client, inv.ID)
	if !strings.Contains(html, "Steuerschuldnerschaft des Leistungsempfängers (Reverse Charge).") || strings.Contains(html, "Steuerfreie") {
		t.Error("a German issuer keeps the reverse-charge note")
	}
	invoicePage(client, inv.ID).AssertProp("invoice.supply_note", "reverse_charge")
}
