package feature_test

import (
	"net/http"
	"testing"
)

func TestMalformedRecordIDsRenderTheNotFoundPage(t *testing.T) {
	client, _ := ownerClient(t)
	assertErrorPage(client.Get("/invoices/abc"), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodDelete, "/invoices/abc/lock", nil), http.StatusNotFound)
}

func TestTheAPIAnswersANonNumericIDWithTheRecordsNotFoundCode(t *testing.T) {
	s := newInvoicesAPI(t)
	for path, code := range map[string]string{
		"/invoices/abc":           "INVOICE_NOT_FOUND",
		"/invoices/abc/pdf":       "INVOICE_NOT_FOUND",
		"/estimates/abc":          "ESTIMATE_NOT_FOUND",
		"/expenses/abc":           "EXPENSE_NOT_FOUND",
		"/contacts/abc":           "CONTACT_NOT_FOUND",
		"/generators/abc":         "TEMPLATE_NOT_FOUND",
		"/expense-generators/abc": "EXPENSE_GENERATOR_NOT_FOUND",
		"/inventory-items/abc":    "INVENTORY_ITEM_NOT_FOUND",
		"/inventory-moves/abc":    "INVENTORY_MOVE_NOT_FOUND",
		"/webhooks/abc":           "WEBHOOK_NOT_FOUND",
		"/inbox/files/abc":        "INBOX_FILE_NOT_FOUND",
		"/bank/accounts/abc":      "BANK_ACCOUNT_NOT_FOUND",
	} {
		t.Run(path, func(t *testing.T) {
			assertAPIError(s.api.Get(s.path(path)), http.StatusNotFound, code)
		})
	}
	mine := s.create(t, nil)
	assertAPIError(s.api.Delete(s.on(mine.ID, "/payments/abc")), http.StatusNotFound, "PAYMENT_NOT_FOUND")
}
