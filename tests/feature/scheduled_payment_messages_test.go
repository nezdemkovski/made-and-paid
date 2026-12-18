package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/mails"
)

func TestManualReminderAfterPayment(t *testing.T) {
	for _, tc := range []struct {
		kind string
		paid bool
	}{
		{"reminder", true}, {"reminder", false}, {"thank_you", true}, {"thank_you", false},
	} {
		status := "open"
		if tc.paid {
			status = "paid"
		}
		t.Run(tc.kind+"/"+status, func(t *testing.T) {
			c, _ := ownerClient(t)
			email := mailtest.New(c)
			c.TravelTo(moment(t, "2026-12-03T22:10:00Z"))
			saveEmailSettings(t, c, map[string]any{"scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "18:00"})
			inv := issue(t, c, invoiceForm(emailedCustomer(t, c).ID, map[string]any{"issued_on": "2026-11-02", "due": 7}))
			thank := tc.kind == "thank_you"
			if thank {
				onInvoice(t, c, http.MethodPost, inv.ID, "/paid", nil).AssertFlash("toast.code", "INVOICE_PAID")
			}
			draft := emailDraftOf(c, "/invoices/"+itoa(inv.ID)+"?email_kind="+tc.kind)
			if string(draft.Kind) != tc.kind {
				t.Fatalf("unexpected draft kind %s", draft.Kind)
			}
			form := draftForm(draft)
			form["attach_pdf"] = false
			emailInvoice(t, c, inv.ID, form, "EMAIL_SCHEDULED")
			if thank != tc.paid {
				if tc.paid {
					onInvoice(t, c, http.MethodPost, inv.ID, "/paid", nil).AssertFlash("toast.code", "INVOICE_PAID")
				} else {
					onInvoice(t, c, http.MethodDelete, inv.ID, "/paid", nil).AssertFlash("toast.code", "INVOICE_UNPAID")
				}
			}
			c.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "status": status})
			deliverScheduled(c, moment(t, "2026-12-04T07:05:00Z")).AssertSucceeded()
			if thank == tc.paid {
				email.AssertSentTimes[mails.Document](1)
				return
			}
			if len(sentDocuments(email)) != 0 {
				t.Fatalf("customer received %s despite invoice status %s", tc.kind, status)
			}
			c.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "kind": tc.kind, "status": "cancelled"})
		})
	}
}
