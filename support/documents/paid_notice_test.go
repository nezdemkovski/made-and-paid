package documents_test

import (
	"testing"

	"app/models"
	"app/support/documents"
)

func TestPaidNotice(t *testing.T) {
	t.Parallel()
	for _, status := range []models.InvoiceStatus{models.InvoiceOpen, models.InvoicePaid, models.InvoiceCancelled} {
		for _, enabled := range []bool{false, true} {
			inv := models.Invoice{Status: status, Currency: "CZK", ShowAlreadyPaidNote: enabled, DocumentType: models.DocumentTypeInvoice}
			page, err := documents.NewInvoicePage(documents.PageInput{Invoice: inv, LocalCurrency: "CZK"})
			if err != nil {
				t.Fatal(err)
			}
			if (page.AlreadyPaid != "") != (enabled && status == models.InvoicePaid) {
				t.Errorf("status %s, notice enabled %t, got %q", status, enabled, page.AlreadyPaid)
			}
		}
	}
}
