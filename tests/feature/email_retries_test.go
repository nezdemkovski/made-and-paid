package feature_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/jobs"
	"app/mails"
	"app/support/smtp/smtptest"
)

var retriesStart = time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)

func thankingThroughOwnSmtp(t *testing.T) (*laraveltest.Client, *smtptest.Server, int64) {
	t.Helper()
	client, _ := ownerClient(t)
	client.TravelTo(retriesStart)
	stub := smtptest.Start(t, "tajne-heslo")
	confirmPassword(t, client)
	submit(t, client, http.MethodPut, "/settings/smtp", smtpForm(stub, nil)).AssertRedirect("/settings/emails")
	saveEmailSettings(t, client, map[string]any{"thank_you_email": "automatic"})
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	return client, stub, inv.ID
}

func deliverScheduled(client *laraveltest.Client, at time.Time) *queuetest.Result {
	client.TravelTo(at)
	return client.Attempt(jobs.DeliverScheduledEmails{})
}

func TestAFailedAutomaticEmailIsRetriedAndSentOnce(t *testing.T) {
	client, stub, id := thankingThroughOwnSmtp(t)
	start := retriesStart
	stub.Refuse(1)

	onInvoice(t, client, http.MethodPost, id, "/paid", nil)
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": id, "status": "scheduled", "attempts": 1, "scheduled_for": time.Date(2026, 12, 3, 10, 5, 0, 0, time.UTC)})
	if len(stub.Messages()) != 0 {
		t.Fatal("a refused email counted as sent")
	}

	deliverScheduled(client, start.Add(4*time.Minute)).AssertSucceeded()
	deliverScheduled(client, start.Add(5*time.Minute)).AssertSucceeded()
	deliverScheduled(client, start.Add(40*time.Minute)).AssertSucceeded()
	if got := stub.Messages(); len(got) != 1 {
		t.Fatalf("the server received %d emails", len(got))
	}
	invoicePage(client, id).AssertProp("events.0.name", "invoice_thank_you_sent")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": id, "status": "sent", "attempts": 2})
}

func TestSendingAnAutomaticMessageNowReportsWhenItWillRetry(t *testing.T) {
	client, stub, invoiceID := thankingThroughOwnSmtp(t)
	stub.Refuse(2)
	onInvoice(t, client, http.MethodPost, invoiceID, "/paid", nil)
	id := client.Get("/scheduled-emails").AssertOK().Prop[int64]("emails.0.id")
	assertFlashedError(submit(t, client.From("/scheduled-emails"), http.MethodPost, "/scheduled-emails/"+itoa(id)+"/delivery", nil), "EMAIL_RETRY_SCHEDULED")
	client.AssertDatabaseHas("email_messages", db.Values{"id": id, "attempts": 2, "status": "scheduled"})
	if len(stub.Messages()) != 0 {
		t.Fatal("a refused retry counted as sent")
	}
}

func TestASweepRespectsARetryScheduledAfterItStarted(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(time.Date(2026, 12, 3, 23, 0, 0, 0, time.UTC))
	saveEmailSettings(t, client, map[string]any{
		"scheduled_emails_enabled": true, "invoice_pdf_attachments": "attach", "thank_you_email": "automatic",
	})
	buyer := emailedCustomer(t, client)
	for range 2 {
		inv := issue(t, client, invoiceForm(buyer.ID, nil))
		onInvoice(t, client, http.MethodPost, inv.ID, "/paid", nil)
	}
	second := client.Get("/scheduled-emails").AssertOK().Prop[int64]("emails.1.id")
	pdf := httpclienttest.Text("%PDF-1.7 fake")
	httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.NewSequence(
		httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
			res := submit(t, client.From("/scheduled-emails"), http.MethodPost, "/scheduled-emails/"+itoa(second)+"/delivery", nil)
			assertFlashedError(res.AssertRedirect("/scheduled-emails"), "EMAIL_RETRY_SCHEDULED")
			return pdf
		}),
		httpclienttest.Status(http.StatusServiceUnavailable), pdf,
	))

	client.Travel(6 * time.Hour)
	client.Attempt(jobs.DeliverScheduledEmails{}).AssertSucceeded()
	emails.AssertSentTimes[mails.Document](1)
	client.AssertDatabaseHas("email_messages", db.Values{"id": second, "status": "scheduled", "attempts": 1, "scheduled_for": client.Now().Add(5 * time.Minute)})

	client.Travel(5 * time.Minute)
	client.Attempt(jobs.DeliverScheduledEmails{}).AssertSucceeded()
	emails.AssertSentTimes[mails.Document](2)
	client.AssertDatabaseHas("email_messages", db.Values{"id": second, "status": "sent", "attempts": 2})
}

func TestAnAutomaticEmailFailsAfterThreeAttempts(t *testing.T) {
	client, stub, id := thankingThroughOwnSmtp(t)
	start := retriesStart
	stub.Refuse(10)

	onInvoice(t, client, http.MethodPost, id, "/paid", nil)
	deliverScheduled(client, start.Add(5*time.Minute)).AssertSucceeded()
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": id, "status": "scheduled", "attempts": 2, "scheduled_for": time.Date(2026, 12, 3, 10, 35, 0, 0, time.UTC)})
	deliverScheduled(client, start.Add(35*time.Minute)).AssertFailed()
	deliverScheduled(client, start.Add(5*time.Hour)).AssertSucceeded()

	invoicePage(client, id).AssertProp("events.0.name", "invoice_email_failed")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": id, "status": "failed", "attempts": 3})
	client.AssertDatabaseCount("email_messages", 1)
	client.AssertDatabaseHas("email_settings", db.Values{"smtp_enabled": true})
}

func TestAManualEmailFailsAtOnce(t *testing.T) {
	client, stub, id := thankingThroughOwnSmtp(t)
	stub.Refuse(1)

	assertFlashedError(submit(t, client.From("/invoices/"+itoa(id)), http.MethodPost, "/invoices/"+itoa(id)+"/emails",
		draftForm(emailDraftOf(client, "/invoices/"+itoa(id)))), "EMAIL_FAILED")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": id, "status": "failed", "attempts": 1})
}

func TestRejectedCopyStopsDeliveryToAllRecipientsUntilCorrected(t *testing.T) {
	client, stub, id := thankingThroughOwnSmtp(t)
	path := "/invoices/" + itoa(id)
	draft := emailDraftOf(client, path)
	stub.RejectRecipient("ucetni@example.com")
	assertFlashedError(submit(t, client.From(path), http.MethodPost, path+"/emails", draftForm(draft)), "EMAIL_FAILED")
	if len(stub.Messages()) != 0 {
		t.Fatal("SMTP received the message despite rejecting the copy recipient")
	}
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": id, "status": "failed", "attempts": 1})
	invoicePage(client, id).AssertProp("invoice.status", "open").AssertProp("invoice.sent_at", nil)
	emailSettingsPage(client).AssertProp("settings.own_smtp", true)

	draft.Cc = "corrected@example.com"
	emailInvoice(t, client, id, draftForm(draft), "EMAIL_SENT").AssertProp("invoice.status", "sent")
	got := stub.Messages()
	if len(got) != 1 || !slices.Equal(got[0].To, []string{"klient@example.com", "corrected@example.com"}) {
		t.Fatal("expected a single SMTP delivery to the corrected recipients")
	}
}

func rejectDeliveryUpdate(t *testing.T, client *laraveltest.Client, table, column string) func() {
	t.Helper()
	exec := func(query string) {
		t.Helper()
		if _, err := db.Exec(client.Context(), query); err != nil {
			t.Fatal(err)
		}
	}
	exec("create function reject_delivery() returns trigger language plpgsql as $$ begin raise exception 'delivery update failed'; end $$")
	exec("create trigger reject_delivery before update of " + column + " on " + table + " for each row execute function reject_delivery()")
	return func() { exec("drop trigger reject_delivery on " + table) }
}

func TestAcceptedAutomaticEmailResumesRecordingAfterDatabaseFailure(t *testing.T) {
	client, stub, id := thankingThroughOwnSmtp(t)
	stub.Refuse(1)
	onInvoice(t, client, http.MethodPost, id, "/paid", nil)
	restore := rejectDeliveryUpdate(t, client, "email_messages", "status")
	deliverScheduled(client, retriesStart.Add(5*time.Minute)).AssertFailed()
	if len(stub.Messages()) != 1 {
		t.Fatal("expected an accepted email before the database error")
	}
	restore()
	onInvoice(t, client, http.MethodDelete, id, "/paid", nil)
	deliverScheduled(client, retriesStart.Add(time.Hour)).AssertSucceeded()
	if got := len(stub.Messages()); got != 1 {
		t.Fatalf("the server accepted %d copies", got)
	}
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": id, "status": "sent", "attempts": 2, "sent_at": retriesStart.Add(5 * time.Minute)})
	invoicePage(client, id).AssertProp("events.0.name", "invoice_thank_you_sent")
}

func TestScheduledMailWithUnknownOutcomeIsNotResentOrCancelled(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(moment(t, "2026-12-03T23:00:00Z"))
	saveEmailSettings(t, client, map[string]any{"scheduled_emails_enabled": true})
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	emailInvoice(t, client, inv.ID, draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID))), "EMAIL_SCHEDULED")
	id := client.Get("/scheduled-emails").AssertOK().Prop[int64]("emails.0.id")
	path := "/scheduled-emails/" + itoa(id)
	restore := rejectDeliveryUpdate(t, client, "mail_deliveries", "accepted_at")
	deliverScheduled(client, moment(t, "2026-12-04T10:00:00Z")).AssertFailed()
	emails.AssertSentTimes[mails.Document](1)
	restore()
	client.Travel(time.Hour)
	client.Attempt(jobs.DeliverScheduledEmails{}).AssertFailed()
	assertFlashedError(submit(t, client.From("/scheduled-emails"), http.MethodDelete, path, nil), "EMAIL_IN_PROGRESS")
	assertFlashedError(submit(t, client.From("/scheduled-emails"), http.MethodPost, path+"/delivery", nil), "EMAIL_IN_PROGRESS")
	emails.AssertSentTimes[mails.Document](1)
	client.AssertDatabaseHas("mail_deliveries", db.Values{"email_message_id": id, "accepted_at": nil})
	client.AssertDatabaseHas("email_messages", db.Values{"id": id, "attempts": 1, "status": "scheduled"})
}

func TestSweepFinishesRecordingAnImmediateEmail(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	form := draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID)))
	restore := rejectDeliveryUpdate(t, client, "email_messages", "status")
	emailInvoice(t, client, inv.ID, form, "EMAIL_SENT")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "scheduled"})
	restore()
	client.Attempt(jobs.DeliverScheduledEmails{}).AssertSucceeded()
	emails.AssertSentTimes[mails.Document](1)
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "attempts": 1, "status": "sent"})
}

func TestSMTPDisconnectAfterAcceptanceDoesNotRepeatDelivery(t *testing.T) {
	client, stub, id := thankingThroughOwnSmtp(t)
	stub.DisconnectAfterData(true)
	onInvoice(t, client, http.MethodPost, id, "/paid", nil)
	deliverScheduled(client, retriesStart.Add(time.Hour)).AssertSucceeded()
	if got := len(stub.Messages()); got != 1 {
		t.Fatalf("received %d copies", got)
	}
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": id, "status": "sent", "attempts": 1})
	invoicePage(client, id).AssertProp("events.0.name", "invoice_thank_you_sent")
}

func TestMissingSMTPReplyKeepsTheAttemptForReconciliation(t *testing.T) {
	client, stub, id := thankingThroughOwnSmtp(t)
	stub.DisconnectAfterData(false)
	onInvoice(t, client, http.MethodPost, id, "/paid", nil)
	client.AssertDatabaseHas("mail_deliveries", db.Values{"accepted_at": nil})
	deliverScheduled(client, retriesStart.Add(time.Hour)).AssertFailed()
	if got := len(stub.Messages()); got != 1 {
		t.Fatalf("received %d copies", got)
	}
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": id, "status": "scheduled", "attempts": 1})
}

func TestUndoingPaymentCancelsThePendingThankYouRetry(t *testing.T) {
	client, stub, id := thankingThroughOwnSmtp(t)
	stub.Refuse(1)
	onInvoice(t, client, http.MethodPost, id, "/paid", nil)
	onInvoice(t, client, http.MethodDelete, id, "/paid", nil)
	deliverScheduled(client, retriesStart.Add(5*time.Minute)).AssertSucceeded()
	if len(stub.Messages()) != 0 {
		t.Fatal("thanked the customer for a removed payment")
	}
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": id, "status": "cancelled", "attempts": 1})
	client.AssertDatabaseCount("mail_deliveries", 0)
}

func TestReminderSweepDoesNotRestartExhaustedRetries(t *testing.T) {
	client, stub, id := thankingThroughOwnSmtp(t)
	saveEmailSettings(t, client, map[string]any{"overdue_reminders": "send"})
	stub.Refuse(3)
	if n, err := actions.SendAllReminders(client.Context(), nil); err != nil || n != 0 {
		t.Fatalf("sent %d reminders during SMTP refusal: %v", n, err)
	}
	deliverScheduled(client, retriesStart.Add(5*time.Minute)).AssertSucceeded()
	deliverScheduled(client, retriesStart.Add(35*time.Minute)).AssertFailed()
	client.TravelTo(retriesStart.Add(time.Hour))
	client.Command("emails:send-reminders").AssertSuccessful()

	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": id, "kind": "reminder", "status": "failed", "attempts": 3})
	client.AssertDatabaseCount("email_messages", 1)
	if len(stub.Messages()) != 0 {
		t.Fatal("a new reminder bypassed exhausted retries")
	}
}
