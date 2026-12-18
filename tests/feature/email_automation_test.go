package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/tests"
)

func subjectsSent(emails *mailtest.Fake) []string {
	out := []string{}
	for _, e := range emails.Sent[mails.Document]() {
		out = append(out, e.Subject)
	}
	return out
}

func assertSubjects(t *testing.T, emails *mailtest.Fake, want ...string) {
	t.Helper()
	got := subjectsSent(emails)
	if len(got) != len(want) {
		t.Fatalf("sent %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sent %q, want %q", got, want)
		}
	}
}

func remind(t *testing.T, client *laraveltest.Client, on string) {
	t.Helper()
	client.TravelTo(day(t, on))
	client.Command("emails:send-reminders").AssertSuccessful()
}

func TestADueDateReminderGoesOnceToASentInvoice(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(day(t, "2026-12-01"))
	saveEmailSettings(t, client, map[string]any{"due_date_reminders": "send", "due_date_reminder_days": 3})
	buyer := emailedCustomer(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-01", "due": 4}))
	unsent := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-01", "due": 4}))
	later := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-01", "due": 10}))
	onInvoice(t, client, http.MethodPost, inv.ID, "/sent", nil)
	onInvoice(t, client, http.MethodPost, later.ID, "/sent", nil)

	remind(t, client, "2026-12-01")
	assertSubjects(t, emails)
	remind(t, client, "2026-12-02")
	remind(t, client, "2026-12-03")

	assertSubjects(t, emails, "Blíží se splatnost faktury č. "+*inv.Number)
	invoicePage(client, inv.ID).AssertProp("invoice.status", "sent").AssertProp("events.0.name", "invoice_due_reminder_sent")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "automatic": true})
	client.AssertDatabaseMissing("email_messages", db.Values{"invoice_id": unsent.ID})
}

func TestOverdueRemindersRepeatAWeekApartThreeAtMost(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(day(t, "2026-11-02"))
	saveEmailSettings(t, client, map[string]any{"overdue_reminders": "send", "overdue_reminder_days": 3, "repeated_reminders": true})
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, map[string]any{"due": 7}))

	remind(t, client, "2026-11-11")
	assertSubjects(t, emails)
	remind(t, client, "2026-11-12")
	remind(t, client, "2026-11-12")
	remind(t, client, "2026-11-18")
	assertSubjects(t, emails, "[PO SPLATNOSTI] Faktura č. "+*inv.Number)
	for _, d := range []string{"2026-11-19", "2026-11-26", "2026-12-03", "2026-12-10"} {
		remind(t, client, d)
	}

	if got := subjectsSent(emails); len(got) != 3 {
		t.Fatalf("sent %q", got)
	}
	if n := countEvents(t, client, "invoice_reminders_exhausted"); n != 1 {
		t.Errorf("%d exhausted events", n)
	}
	invoicePage(client, inv.ID).AssertProp("invoice.status", "open").AssertProp("events.0.name", "invoice_reminders_exhausted")
}

func TestReminderSweepChecksSentAndExhaustedInvoicesTogether(t *testing.T) {
	var queries tests.QueryCounter
	client := tests.New(t, &queries)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	client = client.ActingAs(&user)
	emails := mailtest.New(client)
	client.TravelTo(day(t, "2026-11-02"))
	saveEmailSettings(t, client, map[string]any{"due_date_reminders": "send", "overdue_reminders": "send", "repeated_reminders": true})
	buyer := emailedCustomer(t, client)
	for range 3 {
		issue(t, client, invoiceForm(buyer.ID, map[string]any{"due": 7}))
		upcoming := issue(t, client, invoiceForm(buyer.ID, map[string]any{"due": 33}))
		onInvoice(t, client, http.MethodPost, upcoming.ID, "/sent", nil)
	}
	client.TravelTo(time.Date(2026, 11, 11, 23, 10, 0, 0, time.UTC))
	client.Command("emails:send-reminders").AssertSuccessful()
	remind(t, client, "2026-11-18")
	emails.AssertSentTimes[mails.Document](3)
	for _, d := range []string{"2026-11-19", "2026-11-26", "2026-12-03"} {
		remind(t, client, d)
	}

	messages, events := queries.CountFrom("email_messages"), queries.CountFrom("events")
	remind(t, client, "2026-12-04")
	if m, e := queries.CountFrom("email_messages")-messages, queries.CountFrom("events")-events; m > 2 || e > 1 {
		t.Errorf("checking reminders took %d message and %d event reads", m, e)
	}
	emails.AssertSentTimes[mails.Document](12)
	if n := countEvents(t, client, "invoice_reminders_exhausted"); n != 3 {
		t.Errorf("%d exhausted events", n)
	}
}

func countEvents(t *testing.T, client *laraveltest.Client, name string) int {
	t.Helper()
	n, err := db.Table("events").WhereEq("name", name).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return int(n)
}

func TestWithoutRepeatingAnOverdueInvoiceIsRemindedOnceAndNotWithoutTheSetting(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(day(t, "2026-11-02"))
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, map[string]any{"due": 7}))

	remind(t, client, "2026-11-20")
	emails.AssertNothingSent()
	saveEmailSettings(t, client, map[string]any{"overdue_reminders": "send"})
	remind(t, client, "2026-11-20")
	remind(t, client, "2026-12-20")
	assertSubjects(t, emails, "[PO SPLATNOSTI] Faktura č. "+*inv.Number)
	if n := countEvents(t, client, "invoice_reminders_exhausted"); n != 0 {
		t.Errorf("%d exhausted events", n)
	}
}

func TestAnotherAccountsRemindersFollowItsOwnSettings(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(day(t, "2026-11-02"))
	issue(t, client, invoiceForm(emailedCustomer(t, client).ID, map[string]any{"due": 7}))
	other := stranger(client)
	saveEmailSettings(t, other, map[string]any{"overdue_reminders": "send"})
	theirs := issue(t, other, invoiceForm(emailedCustomer(t, other).ID, map[string]any{"due": 7}))

	remind(t, client, "2026-11-20")

	assertSubjects(t, emails, "[PO SPLATNOSTI] Faktura č. "+*theirs.Number)
	client.AssertDatabaseCount("email_messages", 1)
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": theirs.ID})
}

func TestAPaidInvoiceIsThankedAutomaticallyOrFromThePaymentForm(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(day(t, "2026-11-05"))
	buyer := emailedCustomer(t, client)
	manual := issue(t, client, invoiceForm(buyer.ID, nil))
	thanked := issue(t, client, invoiceForm(buyer.ID, nil))

	onInvoice(t, client, http.MethodPost, manual.ID, "/paid", nil)
	emails.AssertNothingSent()
	onInvoice(t, client, http.MethodPost, thanked.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "308.64", "send_thank_you": true}).
		AssertFlash("toast.params.thank_you", true).AssertProp("invoice.status", "paid")
	assertSubjects(t, emails, "[Zaplacena] Faktura č. "+*thanked.Number)
	invoicePage(client, thanked.ID).AssertProp("events.0.name", "invoice_thank_you_sent")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": thanked.ID, "kind": "thank_you"})

	saveEmailSettings(t, client, map[string]any{"thank_you_email": "automatic"})
	auto := issue(t, client, invoiceForm(buyer.ID, nil))
	refused := issue(t, client, invoiceForm(buyer.ID, nil))
	partly := issue(t, client, invoiceForm(buyer.ID, nil))
	onInvoice(t, client, http.MethodPost, auto.ID, "/paid", nil)
	onInvoice(t, client, http.MethodPost, refused.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "308.64", "send_thank_you": false})
	onInvoice(t, client, http.MethodPost, partly.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "100"})

	assertSubjects(t, emails, "[Zaplacena] Faktura č. "+*thanked.Number, "[Zaplacena] Faktura č. "+*auto.Number)
}

func TestAPaidProformasFinalInvoiceIsEmailedWhenTheAccountSaysSo(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	saveEmailSettings(t, client, map[string]any{"invoice_from_proforma_email": "automatic", "thank_you_email": "automatic"})
	p := proforma(t, client, emailedCustomer(t, client), "final_invoice_paid", []any{line("Záloha", "1", "5000", "0")})

	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "5000"})

	final := related(t, client, p.ID, "invoice")
	if len(final) != 1 {
		t.Fatalf("final invoices %v", final)
	}
	sent := emails.Sent[mails.Document]()
	if len(sent) != 1 || sent[0].Mailable.Kind != "invoice_from_proforma" || !sent[0].HasTo("klient@example.com") {
		t.Fatalf("sent %q", subjectsSent(emails))
	}
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": final[0], "kind": "invoice_from_proforma", "status": "sent"})
}

func TestATaxDocumentIsEmailedWhenThePaymentAsksForIt(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	becomeVatPayer(t, client)
	buyer := emailedCustomer(t, client)
	p := proforma(t, client, buyer, "tax_document", proformaLines)

	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "6050", "mark_as_paid": false})
	emails.AssertNothingSent()
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-25", "amount": "8290", "send_tax_document_email": true})

	docs := related(t, client, p.ID, "tax_document")
	if len(docs) != 2 {
		t.Fatalf("tax documents %v", docs)
	}
	emails.AssertSent(func(m mails.Document, email *mail.Email) bool {
		return m.Kind == "tax_document" && strings.HasPrefix(email.Subject, "Daňový doklad")
	})
	emails.AssertSentTimes[mails.Document](1)
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": docs[1], "kind": "tax_document"})
}

func TestARecurringInvoiceIsEmailedWhenItsTemplateSaysSo(t *testing.T) {
	client, _ := ownerClient(t)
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
	assertSubjects(t, emails, "Faktura č. "+*issued[0].Number)
	invoicePage(client, issued[0].ID).AssertProp("invoice.status", "sent")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": issued[0].ID, "automatic": true})
}

func TestHeldEmailsGoOutOnceTheSendingWindowOpens(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	prague, _ := time.LoadLocation("Europe/Prague")
	client.TravelTo(time.Date(2026, 12, 3, 23, 10, 0, 0, prague))
	saveEmailSettings(t, client, map[string]any{"scheduled_emails_enabled": true})
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	emailInvoice(t, client, inv.ID, draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID))), "EMAIL_SCHEDULED")

	client.TravelTo(time.Date(2026, 12, 4, 5, 55, 0, 0, prague))
	client.Attempt(jobs.DeliverScheduledEmails{}).AssertSucceeded()
	emails.AssertNothingSent()
	client.TravelTo(time.Date(2026, 12, 4, 6, 0, 0, 0, prague))
	client.Attempt(jobs.DeliverScheduledEmails{}).AssertSucceeded()
	client.Attempt(jobs.DeliverScheduledEmails{}).AssertSucceeded()

	emails.AssertSentTimes[mails.Document](1)
	invoicePage(client, inv.ID).AssertProp("invoice.status", "sent")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "sent"})
}

func TestAnAutomaticEmailWithoutARecipientIsSkipped(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(day(t, "2026-11-02"))
	saveEmailSettings(t, client, map[string]any{"overdue_reminders": "send"})
	issue(t, client, invoiceForm(asseco(t, client).ID, map[string]any{"due": 7}))

	remind(t, client, "2026-11-20")

	emails.AssertNothingSent()
	client.AssertDatabaseCount("email_messages", 0)
}

func TestThePaymentDialogShowsTheAccountsEmailDefaults(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))

	invoicePage(client, inv.ID).AssertProp("paymentEmailDefaults", map[string]any{"thank_you": false, "invoice_from_proforma": false, "tax_document": false})
	saveEmailSettings(t, client, map[string]any{"thank_you_email": "automatic"})
	invoicePage(client, inv.ID).AssertProp("paymentEmailDefaults.thank_you", true).AssertProp("paymentEmailDefaults.invoice_from_proforma", false)
}

func TestHeldRemindersRespectPaymentAndCancellation(t *testing.T) {
	for _, kind := range []string{"due_date_reminders", "overdue_reminders"} {
		t.Run(kind, func(t *testing.T) {
			client, _ := ownerClient(t)
			emails := mailtest.New(client)
			client.TravelTo(moment(t, "2026-12-03T22:10:00Z"))
			saveEmailSettings(t, client, map[string]any{kind: "send", "scheduled_emails_enabled": true})
			buyer := emailedCustomer(t, client)
			for range 2 {
				form := invoiceForm(buyer.ID, map[string]any{"due": 7})
				if kind == "due_date_reminders" {
					form["issued_on"] = "2026-11-29"
				}
				inv := issue(t, client, form)
				onInvoice(t, client, http.MethodPost, inv.ID, "/sent", nil)
			}
			client.Command("emails:send-reminders").AssertSuccessful()
			scheduled := client.Get("/scheduled-emails").AssertOK().Prop[[]models.EmailMessage]("emails")
			if len(scheduled) != 2 {
				t.Fatalf("scheduled %d reminders", len(scheduled))
			}
			submit(t, client, http.MethodDelete, "/scheduled-emails/"+itoa(scheduled[0].ID), nil).AssertFlash("toast.code", "EMAIL_CANCELLED")
			onInvoice(t, client, http.MethodPost, *scheduled[1].InvoiceID, "/paid", nil)
			client.Command("emails:send-reminders").AssertSuccessful()

			deliverScheduled(client, moment(t, "2026-12-04T07:05:00Z")).AssertSucceeded()
			emails.AssertNothingSent()
			client.AssertDatabaseCount("email_messages", 2)
			for _, m := range scheduled {
				client.AssertDatabaseHas("email_messages", db.Values{"id": m.ID, "status": "cancelled", "attempts": 0})
			}
		})
	}
}

func TestDisablingRemindersCancelsScheduledMailDespiteContactOptIn(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(moment(t, "2026-12-03T22:10:00Z"))
	saveEmailSettings(t, client, map[string]any{"overdue_reminders": "send", "scheduled_emails_enabled": true})
	buyer := addContact(t, client, map[string]any{"name": "Buyer", "email": "buyer@example.com", "overdue_reminders": true})
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	client.Command("emails:send-reminders").AssertSuccessful()
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "scheduled", "automatic": true})

	saveEmailSettings(t, client, map[string]any{"overdue_reminders": "disabled", "scheduled_emails_enabled": true})
	deliverScheduled(client, moment(t, "2026-12-04T07:05:00Z")).AssertSucceeded()
	emails.AssertNothingSent()
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "cancelled", "attempts": 0})
}

func TestCancelledReminderWaitsAWeekAndDoesNotCountAsSent(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(moment(t, "2026-12-03T22:10:00Z"))
	saveEmailSettings(t, client, map[string]any{"overdue_reminders": "send", "repeated_reminders": true, "scheduled_emails_enabled": true})
	issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	client.Command("emails:send-reminders").AssertSuccessful()
	id := client.Get("/scheduled-emails").AssertOK().Prop[int64]("emails.0.id")
	submit(t, client, http.MethodDelete, "/scheduled-emails/"+itoa(id), nil).AssertFlash("toast.code", "EMAIL_CANCELLED")

	remind(t, client, "2026-12-04")
	emails.AssertNothingSent()
	client.AssertDatabaseCount("email_messages", 1)
	for _, day := range []string{"2026-12-10", "2026-12-17", "2026-12-24"} {
		remind(t, client, day)
	}
	emails.AssertSentTimes[mails.Document](3)
	if countEvents(t, client, "invoice_reminders_exhausted") != 0 {
		t.Fatal("a cancelled reminder counted against the three sent reminders")
	}
}
