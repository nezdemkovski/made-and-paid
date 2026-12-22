package documents_test

import (
	"testing"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/documents"
)

func TestPaidNotice(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	for _, status := range []models.InvoiceStatus{models.InvoiceOpen, models.InvoicePaid, models.InvoiceCancelled} {
		for _, enabled := range []bool{false, true} {
			inv := models.Invoice{Status: status, Currency: "CZK", ShowAlreadyPaidNote: enabled, DocumentType: models.DocumentTypeInvoice}
			page, err := documents.NewInvoicePage(ctx, documents.PageInput{Invoice: inv, LocalCurrency: "CZK"})
			if err != nil {
				t.Fatal(err)
			}
			if (page.AlreadyPaid != "") != (enabled && status == models.InvoicePaid) {
				t.Errorf("status %s, notice enabled %t, got %q", status, enabled, page.AlreadyPaid)
			}
		}
	}
}
