package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/queuetest"

	"app/jobs"
	"app/support/smtp/smtptest"
)

func TestAFailingAccountDoesNotHoldBackTheOthersScheduledEmails(t *testing.T) {
	client, _ := ownerClient(t)
	prague, _ := time.LoadLocation("Europe/Prague")
	client.TravelTo(time.Date(2026, 12, 3, 23, 10, 0, 0, prague))
	stub := smtptest.Start(t, "tajne-heslo")
	confirmPassword(t, client)
	submit(t, client, http.MethodPut, "/settings/smtp", smtpForm(stub, nil)).AssertRedirect("/settings/emails")
	saveEmailSettings(t, client, map[string]any{"scheduled_emails_enabled": true})
	failing := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	emailInvoice(t, client, failing.ID, draftForm(emailDraftOf(client, "/invoices/"+itoa(failing.ID))), "EMAIL_SCHEDULED")

	other := stranger(client)
	saveEmailSettings(t, other, map[string]any{"scheduled_emails_enabled": true})
	delivered := issue(t, other, invoiceForm(emailedCustomer(t, other).ID, nil))
	emailInvoice(t, other, delivered.ID, draftForm(emailDraftOf(other, "/invoices/"+itoa(delivered.ID))), "EMAIL_SCHEDULED")

	stub.SetPassword("zmenene")
	client.TravelTo(time.Date(2026, 12, 4, 6, 0, 0, 0, prague))
	queued := queuetest.New(client)
	client.Attempt(jobs.DeliverScheduledEmails{}).AssertSucceeded()
	client.Travel(5 * time.Minute)
	client.Attempt(jobs.DeliverScheduledEmails{}).AssertSucceeded()
	queued.AssertPushedTimes[jobs.DeliverScheduledEmail](2)
	deliveries := queued.Pushed[jobs.DeliverScheduledEmail]()
	client.Attempt(deliveries[0].Job).AssertFailed()
	client.Attempt(deliveries[1].Job).AssertSucceeded()

	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": failing.ID, "status": "failed"})
	invoicePage(other, delivered.ID).AssertProp("invoice.status", "sent")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": delivered.ID, "status": "sent"})
}
