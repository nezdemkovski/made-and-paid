package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/queuetest"

	"app/jobs"
	"app/listeners"
)

func TestSendPaymentEmailsThanksForAPaidInvoiceWhenAttempted(t *testing.T) {
	client, account := ownerClient(t)
	queued := queuetest.New(client)
	emails := mailtest.New(client)
	client.TravelTo(day(t, "2026-11-05"))
	saveEmailSettings(t, client, map[string]any{"thank_you_email": "automatic"})
	buyer := emailedCustomer(t, client)
	paid := issue(t, client, invoiceForm(buyer.ID, nil))
	partly := issue(t, client, invoiceForm(buyer.ID, nil))

	onInvoice(t, client, http.MethodPost, partly.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "100"})
	onInvoice(t, client, http.MethodPost, paid.ID, "/paid", nil)

	queued.AssertPushedTimes[listeners.SendPaymentEmails](1)
	job := queued.Pushed[listeners.SendPaymentEmails]()[0].Job
	if job.Payment.InvoiceID != paid.ID || job.Payment.AccountID != account.ID || !job.Payment.Paid {
		t.Fatalf("queued %+v", job.Payment)
	}
	emails.AssertNothingSent()

	client.Attempt(job).AssertSucceeded()
	client.Attempt(job, queuetest.Number(2)).AssertSucceeded()
	assertSubjects(t, emails, "[Zaplacena] Faktura č. "+*paid.Number)
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": paid.ID, "kind": "thank_you", "automatic": true})
	client.AssertDatabaseMissing("email_messages", db.Values{"invoice_id": partly.ID})

	onInvoice(t, client, http.MethodDelete, paid.ID, "/paid", nil)
	onInvoice(t, client, http.MethodPost, paid.ID, "/paid", nil)
	queued.AssertPushedTimes[listeners.SendPaymentEmails](2)
	client.Attempt(queued.Pushed[listeners.SendPaymentEmails]()[1].Job).AssertSucceeded()
	client.AssertDatabaseCount("email_messages", 2)
}

func TestEmailRecurringInvoiceSendsTheIssuedInvoiceWhenAttempted(t *testing.T) {
	client, _ := ownerClient(t)
	queued := queuetest.New(client)
	emails := mailtest.New(client)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := emailedCustomer(t, client)
	emailed := saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-04", "send_email": true}))
	saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-04"}))

	client.TravelTo(day(t, "2026-12-04"))
	client.Command("invoices:issue-recurring").AssertSuccessful()

	issued := issuedFrom(t, client, emailed.ID)
	if len(issued) != 1 {
		t.Fatalf("issued %d", len(issued))
	}
	queued.AssertPushedTimes[listeners.EmailRecurringInvoice](1)
	job := queued.Pushed[listeners.EmailRecurringInvoice]()[0].Job
	if job.InvoiceID != issued[0].ID {
		t.Fatalf("queued %+v for invoice %d", job, issued[0].ID)
	}
	emails.AssertNothingSent()

	client.Attempt(job).AssertSucceeded()
	client.Attempt(job, queuetest.Number(2)).AssertSucceeded()
	assertSubjects(t, emails, "Faktura č. "+*issued[0].Number)
	invoicePage(client, issued[0].ID).AssertProp("invoice.status", "sent")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": issued[0].ID, "automatic": true})
}

func TestPaymentEmailPreparationCanBeRetriedAfterRepairingTheRecipient(t *testing.T) {
	client, _ := ownerClient(t)
	queued := queuetest.New(client)
	emails := mailtest.New(client)
	saveEmailSettings(t, client, map[string]any{"thank_you_email": "automatic"})
	buyer := emailedCustomer(t, client)
	invoice := issue(t, client, invoiceForm(buyer.ID, nil))
	onInvoice(t, client, http.MethodPost, invoice.ID, "/paid", nil)
	job := queued.Pushed[listeners.SendPaymentEmails]()[0].Job
	change := func(address string) {
		t.Helper()
		if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"email": address}); err != nil {
			t.Fatal(err)
		}
	}
	change("invalid")
	client.Attempt(job).AssertFailed()
	client.AssertDatabaseMissing("email_messages", db.Values{"invoice_id": invoice.ID})
	change("corrected@example.com")
	client.Attempt(job, queuetest.Number(2)).AssertSucceeded()
	assertSubjects(t, emails, "[Zaplacena] Faktura č. "+*invoice.Number)
}

func TestReplayingAPaymentListenerKeepsTheScheduledSmtpRetry(t *testing.T) {
	client, stub, id := thankingThroughOwnSmtp(t)
	queued := queuetest.New(client)
	onInvoice(t, client, http.MethodPost, id, "/paid", nil)
	job := queued.Pushed[listeners.SendPaymentEmails]()[0].Job
	stub.Refuse(1)
	client.Attempt(job).AssertSucceeded()
	client.Attempt(job, queuetest.Number(2)).AssertSucceeded()
	client.AssertDatabaseCount("email_messages", 1)
	if len(stub.Messages()) != 0 {
		t.Fatal("listener bypassed the scheduled retry")
	}
	deliverScheduled(client, retriesStart.Add(5*time.Minute)).AssertSucceeded()
	queued.AssertPushedTimes[jobs.DeliverScheduledEmail](1)
	client.Attempt(queued.Pushed[jobs.DeliverScheduledEmail]()[0].Job).AssertSucceeded()
	if len(stub.Messages()) != 1 {
		t.Fatal("expected a single SMTP delivery")
	}
}

func TestOnlyTheCurrentPaymentTriggersThanksAfterRepayment(t *testing.T) {
	client, stub, id := thankingThroughOwnSmtp(t)
	queued := queuetest.New(client)
	onInvoice(t, client, http.MethodPost, id, "/paid", nil)
	onInvoice(t, client, http.MethodDelete, id, "/paid", nil)
	onInvoice(t, client, http.MethodPost, id, "/paid", nil)

	queued.AssertPushedTimes[listeners.SendPaymentEmails](2)
	for _, job := range queued.Pushed[listeners.SendPaymentEmails]() {
		client.Attempt(job.Job).AssertSucceeded()
	}
	client.AssertDatabaseCount("email_messages", 1)
	client.AssertDatabaseHas("email_messages", db.Values{"source_id": queued.Pushed[listeners.SendPaymentEmails]()[1].Job.Payment.PaymentID, "status": "sent"})
	if len(stub.Messages()) != 1 {
		t.Fatal("expected one thank you for the remaining payment")
	}
}
