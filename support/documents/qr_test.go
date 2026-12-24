package documents_test

import (
	"strings"
	"testing"

	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/documents"
)

func TestPaymentCodeUsesTheConfiguredMessageAndRejectsAnUnrepresentableBalance(t *testing.T) {
	t.Parallel()
	i := models.Invoice{PaymentMethod: models.PaymentMethodBank, Currency: "CZK", Remaining: numeric.MustParse("12.34"), IBAN: new("CZ6508000000192000145399")}
	i.Supplier.V.Country, i.Supplier.V.Name, i.Client.V.Name = new("CZ"), "Seller", "Buyer"
	for mode, want := range map[models.QrMessage]string{
		models.QrMessageAccountName: "SELLER",
		models.QrMessageClientName:  "BUYER",
		models.QrMessageQrPlatba:    "QRPLATBA",
	} {
		code := documents.InvoicePaymentCode(i, documents.QrMessage(i, mode))
		if code == nil || !strings.HasSuffix(code.Text, "*MSG:"+want) {
			t.Fatalf("payment code for %s: %+v", mode, code)
		}
	}
	i.Remaining = numeric.MustParse("9223372036854775808")
	if code := documents.InvoicePaymentCode(i, "BUYER"); code != nil {
		t.Fatalf("unexpected payment instructions for an overflowing balance: %+v", code)
	}
}

func TestOversizedPaymentReferenceStopsInvoiceRendering(t *testing.T) {
	t.Parallel()
	i := models.Invoice{PaymentMethod: models.PaymentMethodBank, Currency: "CZK", Remaining: numeric.FromInt(100), IBAN: new("CZ6508000000192000145399"), PaymentReference: new("20261201")}
	i.Supplier.V.Country = new("CZ")
	in := documents.PageInput{Invoice: i, LocalCurrency: "CZK", Appearance: models.DefaultAppearance(1)}
	if printedPage(t, in).QrSvg == "" {
		t.Fatal("missing payment code for a valid reference")
	}
	in.Invoice.PaymentReference = new(strings.Repeat("1", 8000))
	page, err := documents.NewInvoicePage(languagestest.Context(t, languages.English), in)
	if err == nil || err.Error() != "documents: qr code: content too long to encode" || page.QrSvg != "" {
		t.Fatalf("oversized reference produced SVG length %d and error %v", len(page.QrSvg), err)
	}
}
