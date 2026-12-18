package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
)

func scheduledInvoice(t *testing.T, c *laraveltest.Client, pdf bool) int64 {
	t.Helper()
	c.TravelTo(time.Date(2026, 12, 3, 22, 10, 0, 0, time.UTC))
	saveEmailSettings(t, c, map[string]any{"scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "18:00"})
	i := issue(t, c, invoiceForm(emailedCustomer(t, c).ID, nil))
	f := draftForm(emailDraftOf(c, "/invoices/"+itoa(i.ID)))
	f["attach_pdf"] = pdf
	emailInvoice(t, c, i.ID, f, "EMAIL_SCHEDULED")
	c.AssertDatabaseHas("email_messages", db.Values{"invoice_id": i.ID, "status": "scheduled", "attach_pdf": pdf})
	return i.ID
}

func TestScheduledMailAfterBuyerRemoval(t *testing.T) {
	c, _ := ownerClient(t)
	emails := mailtest.New(c)
	id := scheduledInvoice(t, c, false)
	buyer, err := db.SelectOne[int64](c.Context(), "select contact_id from invoices where id = ?", id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("contacts").WhereEq("id", buyer).Delete(c.Context()); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("invoices", db.Values{"id": id, "contact_id": nil})
	deliverScheduled(c, moment(t, "2026-12-04T07:05:00Z")).AssertSucceeded()
	emails.AssertNothingSent()
	c.AssertDatabaseHas("email_messages", db.Values{"invoice_id": id, "recipient_contact_id": buyer, "status": "cancelled"})
}

func TestScheduledEstimateMailAfterBuyerChange(t *testing.T) {
	c, _ := ownerClient(t)
	emails := mailtest.New(c)
	c.TravelTo(moment(t, "2026-12-03T22:10:00Z"))
	saveEmailSettings(t, c, map[string]any{"scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "18:00"})
	e := offer(t, c, estimateForm(emailedCustomer(t, c).ID, nil))
	path := "/estimates/" + itoa(e.ID)
	f := draftForm(emailDraftOf(c, path))
	f["attach_pdf"] = false
	submit(t, c, "POST", path+"/emails", f).AssertFlash("toast.code", "EMAIL_SCHEDULED")
	other := asseco(t, c)
	submit(t, c, "PUT", path, estimateForm(other.ID, nil)).AssertFlash("toast.code", "ESTIMATE_SAVED")
	c.AssertDatabaseHas("estimates", db.Values{"id": e.ID, "contact_id": other.ID})
	deliverScheduled(c, moment(t, "2026-12-04T07:05:00Z")).AssertSucceeded()
	emails.AssertNothingSent()
	c.AssertDatabaseHas("email_messages", db.Values{"estimate_id": e.ID, "status": "cancelled"})
}

func TestScheduledManualMailRechecksPaymentBeforeDelivery(t *testing.T) {
	for _, tc := range []struct {
		kind   string
		change string
	}{
		{"reminder", http.MethodPost},
		{"thank_you", http.MethodDelete},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			client, _ := ownerClient(t)
			client.TravelTo(moment(t, "2026-12-03T22:10:00Z"))
			emails := mailtest.New(client)
			saveEmailSettings(t, client, map[string]any{"scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "18:00", "thank_you_email": "manual"})
			inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, map[string]any{"issued_on": "2026-11-02", "due": 7}))
			if tc.kind == "thank_you" {
				onInvoice(t, client, http.MethodPost, inv.ID, "/paid", nil).AssertProp("invoice.status", "paid")
			}
			draft := emailDraftOf(client, "/invoices/"+itoa(inv.ID)+"?email_kind="+tc.kind)
			emailInvoice(t, client, inv.ID, draftForm(draft), "EMAIL_SCHEDULED")
			client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "kind": tc.kind, "automatic": false, "status": "scheduled"})
			onInvoice(t, client, tc.change, inv.ID, "/paid", nil)

			deliverScheduled(client, moment(t, "2026-12-04T07:05:00Z")).AssertSucceeded()
			emails.AssertNothingSent()
			client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "kind": tc.kind, "status": "cancelled", "attempts": 0})
		})
	}
}
