package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/jobs"
	"app/mails"
	"app/models"
	"app/support/smtp"
	"app/support/smtp/smtptest"
)

type emailDraftView struct {
	Kind      string `json:"kind"`
	To        string `json:"to"`
	Cc        string `json:"cc"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
	AttachPdf bool   `json:"attach_pdf"`
	LinksWork bool   `json:"links_work"`
}

type emailView struct {
	ID             int64   `json:"id"`
	Kind           string  `json:"kind"`
	Status         string  `json:"status"`
	To             string  `json:"to"`
	Cc             *string `json:"cc"`
	Subject        string  `json:"subject"`
	Automatic      bool    `json:"automatic"`
	ScheduledFor   *string `json:"scheduled_for"`
	SentAt         *string `json:"sent_at"`
	Error          *string `json:"error"`
	InvoiceNumber  *string `json:"invoice_number"`
	EstimateNumber *string `json:"estimate_number"`
}

func emailedCustomer(t *testing.T, client *laraveltest.Client) contact {
	return addContact(t, client, map[string]any{"name": "Klient s emailem", "email": "klient@example.com", "email_copy": "ucetni@example.com"})
}

func emailDraftOf(client *laraveltest.Client, path string) emailDraftView {
	return client.Get(path).AssertOK().AssertPropMissing("emailDraft").ReloadOnly("emailDraft").Prop[emailDraftView]("emailDraft")
}

func draftForm(d emailDraftView) map[string]any {
	return map[string]any{"kind": d.Kind, "to": d.To, "cc": d.Cc, "subject": d.Subject, "body": d.Body, "attach_pdf": d.AttachPdf}
}

func emailInvoice(t *testing.T, client *laraveltest.Client, id int64, form map[string]any, code string) *webtest.Response {
	t.Helper()
	return onInvoice(t, client, http.MethodPost, id, "/emails", form).AssertFlash("toast.code", code)
}

func sentDocuments(emails *mailtest.Fake) []mailtest.Email[mails.Document] {
	return emails.Sent[mails.Document]()
}

func TestAnInvoiceIsEmailedFromTheDialogsStartingValues(t *testing.T) {
	client, account := ownerClient(t)
	hook := subscribeForTest(t, client, []models.WebhookEvent{models.WebhookInvoiceSent, models.WebhookInvoiceReminderSent})
	emails := mailtest.New(client)
	client.TravelTo(day(t, "2026-11-05"))
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	path := "/invoices/" + itoa(inv.ID)
	invoicePage(client, inv.ID).AssertProp("invoice.actions.email", true).AssertProp("invoice.actions.email_kind", nil)
	client.AssertDatabaseMissing("email_messages", db.Values{"invoice_id": inv.ID})

	draft := emailDraftOf(client, path)
	if draft != (emailDraftView{Kind: "invoice", To: "klient@example.com", Cc: "ucetni@example.com", Subject: "Faktura č. #no#",
		Body: "Dobrý den,\n\nposíláme vám fakturu i s platebními údaji.\n\n#link#\n\nDěkujeme za spolupráci.\n" + account.Name, LinksWork: true}) {
		t.Fatalf("draft %+v", draft)
	}
	emailInvoice(t, client, inv.ID, draftForm(draft), "EMAIL_SENT").
		AssertFlash("toast.params.to", "klient@example.com").AssertFlash("toast.params.kind", "invoice").
		AssertProp("invoice.status", "sent").AssertProp("invoice.display_status", "sent").
		AssertProp("events.0.name", "invoice_emailed").AssertProp("events.0.detail", "klient@example.com")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "sent", "subject": "Faktura č. 2026-0001", "cc": "ucetni@example.com"})

	emails.AssertSentTimes[mails.Document](1)
	emails.AssertSent(func(m mails.Document, email *mail.Email) bool {
		return email.HasTo("klient@example.com") && email.HasCC("ucetni@example.com") && email.Subject == "Faktura č. 2026-0001" &&
			strings.Contains(email.Text, "/public/invoices/"+inv.Token) && email.From.Email == "hello@example.com" &&
			email.From.Name == account.Name && len(email.Attachments) == 0 && m.Smtp == nil
	})
	assertWebhookSequence(t, deliveriesOf(t, client, hook.ID), models.WebhookInvoiceSent)
}

func TestAnEmailCarriesTheInvoicePdfAndItsAttachments(t *testing.T) {
	client, _ := inboxOwner(t)
	emails := mailtest.New(client)
	httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 fake"))
	saveEmailSettings(t, client, map[string]any{"invoice_pdf_attachments": "attach"})
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	path := "/invoices/" + itoa(inv.ID)
	attach(client, path+"/attachments", "podminky.txt", []byte("Obchodní podmínky")).AssertRedirect(path)

	draft := emailDraftOf(client, path)
	if !draft.AttachPdf {
		t.Fatal("the account attaches PDFs, the draft does not")
	}
	emailInvoice(t, client, inv.ID, draftForm(draft), "EMAIL_SENT")

	sent := sentDocuments(emails)
	if len(sent) != 1 || len(sent[0].Attachments) != 2 {
		t.Fatalf("sent %d emails", len(sent))
	}
	files := sent[0].Attachments
	pdf, _ := files[0].Read(client.Context())
	text, _ := files[1].Read(client.Context())
	if files[0].Name() != "moje-firma-2026-0001.pdf" || files[0].ContentType() != "application/pdf" || string(pdf) != "%PDF-1.7 fake" ||
		files[1].Name() != "podminky.txt" || string(text) != "Obchodní podmínky" {
		t.Errorf("attachments %s %s, %s %s", files[0].Name(), files[0].ContentType(), files[1].Name(), text)
	}
}

func TestMissingInvoiceAttachmentStopsTheWholeEmail(t *testing.T) {
	client, _ := inboxOwner(t)
	emails := mailtest.New(client)
	httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 fake"))
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	path := "/invoices/" + itoa(inv.ID)
	attach(client, path+"/attachments", "terms.pdf", pdf).AssertRedirect(path)
	file := attachmentsOf(client, path, "invoice")[0]
	if err := storage.Delete(client.Context(), storedFile(t, client, file.ID).Path); err != nil {
		t.Fatal(err)
	}
	draft := emailDraftOf(client, path)
	draft.AttachPdf = true
	assertFlashedError(submit(t, client.From(path), http.MethodPost, path+"/emails", draftForm(draft)), "EMAIL_FAILED")
	emails.AssertSentTimes[mails.Document](0)
	invoicePage(client, inv.ID).AssertProp("invoice.sent_at", nil).AssertProp("events.0.name", "invoice_email_failed")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "failed", "sent_at": nil})
}

func TestEstimateCanBeResentAfterPDFGenerationFails(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	emails := mailtest.New(client)
	httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.NewSequence(
		httpclienttest.Status(http.StatusServiceUnavailable), httpclienttest.Text("%PDF-1.7 estimate"),
	))
	e := offer(t, client, estimateForm(emailedCustomer(t, client).ID, nil))
	path := "/estimates/" + itoa(e.ID)
	draft := emailDraftOf(client, path)
	draft.AttachPdf = true
	send := func() *webtest.Response {
		return submit(t, client.From(path), http.MethodPost, path+"/emails", draftForm(draft))
	}
	assertFlashedError(send(), "EMAIL_FAILED")
	emails.AssertSentTimes[mails.Document](0)
	client.AssertDatabaseHas("email_messages", db.Values{"estimate_id": e.ID, "status": "failed", "sent_at": nil})
	estimatePage(client, e.ID).AssertProp("estimate.sent_at", nil).AssertProp("estimate.actions.mark_as_sent", true)

	send().AssertRedirect(path).AssertFlash("toast.code", "EMAIL_SENT").AssertProp("estimate.display_status", "sent")
	emails.AssertSentTimes[mails.Document](1)
	files := sentDocuments(emails)[0].Attachments
	if len(files) != 1 {
		t.Fatalf("got %d attachments, want the estimate PDF", len(files))
	}
	data, err := files[0].Read(client.Context())
	if err != nil || string(data) != "%PDF-1.7 estimate" {
		t.Fatalf("estimate PDF %q, error %v", data, err)
	}
}

func TestPdfNamesCarryTheAccountSlugUnlessTheAppearanceLeavesItOut(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 fake"))
	customer := emailedCustomer(t, client)
	inv := issue(t, client, invoiceForm(customer.ID, nil))
	e := offer(t, client, estimateForm(customer.ID, nil))
	send := func() []string {
		for _, path := range []string{"/invoices/" + itoa(inv.ID), "/estimates/" + itoa(e.ID)} {
			draft := emailDraftOf(client, path)
			draft.AttachPdf = true
			submit(t, client, http.MethodPost, path+"/emails", draftForm(draft)).AssertRedirect(path)
		}
		names := []string{}
		for _, m := range sentDocuments(emails) {
			names = append(names, m.Attachments[0].Name())
		}
		return names
	}

	client.Get("/invoices/"+itoa(inv.ID)+"/pdf").AssertOK().AssertHeader("Content-Disposition", `inline; filename="moje-firma-2026-0001.pdf"`)
	client.Get("/estimates/"+itoa(e.ID)+"/pdf").AssertOK().AssertHeader("Content-Disposition", `inline; filename="moje-firma-NB2026-0001.pdf"`)
	if names := send(); strings.Join(names, " ") != "moje-firma-2026-0001.pdf moje-firma-NB2026-0001.pdf" {
		t.Errorf("attachments with the slug %v", names)
	}

	submit(t, client, http.MethodPut, "/settings/appearance", appearanceForm(nil)).AssertRedirect("/settings/appearance")
	client.Get("/invoices/"+itoa(inv.ID)+"/pdf").AssertOK().AssertHeader("Content-Disposition", `inline; filename="2026-0001.pdf"`)
	client.Get("/public/estimates/"+e.Token+"/pdf?download=1").AssertOK().AssertHeader("Content-Disposition", `attachment; filename="NB2026-0001.pdf"`)
	if names := send()[2:]; strings.Join(names, " ") != "2026-0001.pdf NB2026-0001.pdf" {
		t.Errorf("attachments without the slug %v", names)
	}
}

func TestAnOverdueInvoiceIsRemindedWithoutBeingSentAgain(t *testing.T) {
	client, _ := ownerClient(t)
	hook := subscribeForTest(t, client, []models.WebhookEvent{models.WebhookInvoiceSent, models.WebhookInvoiceReminderSent})
	emails := mailtest.New(client)
	client.TravelTo(day(t, "2026-12-03"))
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, map[string]any{"issued_on": "2026-11-02", "due": 7}))
	path := "/invoices/" + itoa(inv.ID)
	invoicePage(client, inv.ID).AssertProp("invoice.actions.email_kind", "reminder")

	draft := emailDraftOf(client, path+"?email_kind=reminder")
	if draft.Kind != "reminder" || draft.Subject != "[PO SPLATNOSTI] Faktura č. #no#" {
		t.Fatalf("draft %+v", draft)
	}
	draft.Body = "Faktura #no# je #overdue# dní po splatnosti (#due#), VS #payment_reference#, #price#."
	emailInvoice(t, client, inv.ID, draftForm(draft), "EMAIL_SENT").
		AssertProp("invoice.status", "open").AssertProp("invoice.sent_at", nil).AssertProp("events.0.name", "invoice_reminder_sent")
	emails.AssertSent(func(_ mails.Document, email *mail.Email) bool {
		return email.Subject == "[PO SPLATNOSTI] Faktura č. 2026-0001" && email.Text == "Faktura 2026-0001 je 24 dní po splatnosti (09. 11. 2026), VS 20260001, 308,64\u00a0Kč."
	})
	client.Get(path+"?email_kind=estimate").AssertOK().ReloadOnly("emailDraft").AssertProp("emailDraft.kind", "invoice")
	assertWebhookSequence(t, deliveriesOf(t, client, hook.ID), models.WebhookInvoiceReminderSent)
}

func TestARecipientMustBeGivenValidAndAtMostThree(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	from := client.From("/invoices/" + itoa(inv.ID))
	form := func(overrides map[string]any) map[string]any {
		f := map[string]any{"kind": "invoice", "to": "klient@example.com", "subject": "S", "body": "B"}
		for k, v := range overrides {
			f[k] = v
		}
		return f
	}

	submit(t, from, http.MethodPost, "/invoices/"+itoa(inv.ID)+"/emails", form(map[string]any{"to": "neplatny-email"})).AssertRedirectBackWithErrors("to")
	submit(t, from, http.MethodPost, "/invoices/"+itoa(inv.ID)+"/emails", form(map[string]any{"to": " "})).AssertRedirectBackWithErrors("to")
	submit(t, from, http.MethodPost, "/invoices/"+itoa(inv.ID)+"/emails", form(map[string]any{"cc": "a@b.cz c@d.cz e@f.cz g@h.cz"})).AssertRedirectBackWithErrors("cc")
	submit(t, from, http.MethodPost, "/invoices/"+itoa(inv.ID)+"/emails", form(map[string]any{"subject": "", "kind": "newsletter"})).AssertRedirectBackWithErrors("subject", "kind")
	emails.AssertNothingSent()
	client.AssertDatabaseCount("email_messages", 0)
}

func TestADraftOrCancelledInvoiceIsNotEmailed(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	buyer := emailedCustomer(t, client)
	draft := submit(t, client, http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"draft": true})).Prop[invoiceView]("invoice")
	invoicePage(client, draft.ID).AssertProp("invoice.actions.email", false)

	assertFlashedError(submit(t, client.From("/invoices/"+itoa(draft.ID)), http.MethodPost, "/invoices/"+itoa(draft.ID)+"/emails",
		map[string]any{"kind": "invoice", "to": "klient@example.com", "subject": "S", "body": "B"}), "DRAFT_CANNOT_BE_SENT")
	cancelled := issue(t, client, invoiceForm(buyer.ID, nil))
	onInvoice(t, client, http.MethodPost, cancelled.ID, "/cancellation", nil).AssertProp("invoice.actions.email", false)
	path := "/invoices/" + itoa(cancelled.ID)
	assertFlashedError(submit(t, client.From(path), http.MethodPost, path+"/emails",
		map[string]any{"kind": "invoice", "to": "klient@example.com", "subject": "S", "body": "B"}), "INVOICE_STATE_UNCHANGED")
	client.AssertDatabaseCount("email_messages", 0)
	emails.AssertNothingSent()
}

func TestAnEstimateIsEmailedAndMarkedSent(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(day(t, "2026-11-05"))
	e := offer(t, client, estimateForm(emailedCustomer(t, client).ID, nil))
	path := "/estimates/" + itoa(e.ID)

	draft := emailDraftOf(client, path)
	if draft.Kind != "estimate" || draft.Subject != "Nabídka č. #no#" || draft.To != "klient@example.com" {
		t.Fatalf("draft %+v", draft)
	}
	draft.Kind = "invoice"
	submit(t, client, http.MethodPost, path+"/emails", draftForm(draft)).AssertRedirect(path).AssertFlash("toast.code", "EMAIL_SENT").
		AssertProp("estimate.display_status", "sent").AssertProp("estimate.actions.mark_as_sent", false).
		AssertProp("events.0.name", "estimate_emailed")
	client.AssertDatabaseHas("email_messages", db.Values{"estimate_id": e.ID, "kind": "estimate"})
	emails.AssertSent(func(_ mails.Document, email *mail.Email) bool {
		return email.Subject == "Nabídka č. "+*e.Number && strings.Contains(email.Text, "/public/estimates/"+e.Token)
	})

	onEstimate(t, client, http.MethodPost, e.ID, "/rejection", "ESTIMATE_REJECTED")
	assertFlashedError(submit(t, client.From(path), http.MethodPost, path+"/emails", draftForm(draft)), "DRAFT_CANNOT_BE_SENT")
	emails.AssertSentTimes[mails.Document](1)
	client.AssertDatabaseCount("email_messages", 1)
}

func TestAnEmailOutsideTheSendingWindowWaitsUntilSentByHand(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	prague, _ := time.LoadLocation("Europe/Prague")
	client.TravelTo(time.Date(2026, 12, 3, 23, 10, 0, 0, prague))
	saveEmailSettings(t, client, map[string]any{"scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "18:00"})
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	other := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))

	emailInvoice(t, client, inv.ID, draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID))), "EMAIL_SCHEDULED").
		AssertProp("invoice.status", "open")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "scheduled", "scheduled_for": time.Date(2026, 12, 4, 7, 0, 0, 0, time.UTC)})
	emailInvoice(t, client, other.ID, draftForm(emailDraftOf(client, "/invoices/"+itoa(other.ID))), "EMAIL_SCHEDULED")
	emails.AssertNothingSent()

	scheduled := client.Get("/scheduled-emails").AssertOK().AssertInertia("ScheduledEmails/Index").Prop[[]emailView]("emails")
	if len(scheduled) != 2 || *scheduled[0].InvoiceNumber != *inv.Number {
		t.Fatalf("scheduled %+v", scheduled)
	}
	submit(t, client, http.MethodPost, "/scheduled-emails/"+itoa(scheduled[0].ID)+"/delivery", nil).
		AssertRedirect("/scheduled-emails").AssertFlash("toast.code", "EMAIL_SENT").AssertProp("emails.0.id", float64(scheduled[1].ID))
	submit(t, client, http.MethodDelete, "/scheduled-emails/"+itoa(scheduled[1].ID), nil).
		AssertRedirect("/scheduled-emails").AssertFlash("toast.code", "EMAIL_CANCELLED").AssertProp("emails", []any{})

	emails.AssertSentTimes[mails.Document](1)
	invoicePage(client, inv.ID).AssertProp("invoice.status", "sent")
	invoicePage(client, other.ID).AssertProp("invoice.status", "open")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": other.ID, "status": "cancelled"})
	assertErrorPage(submit(t, client, http.MethodPost, "/scheduled-emails/"+itoa(scheduled[1].ID)+"/delivery", nil), http.StatusNotFound)
}

func TestAScheduledEmailBeingDeliveredCannotBeSentAgainOrCancelled(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(time.Date(2026, 12, 3, 23, 0, 0, 0, time.UTC))
	saveEmailSettings(t, client, map[string]any{"scheduled_emails_enabled": true, "invoice_pdf_attachments": "attach"})
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	emailInvoice(t, client, inv.ID, draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID))), "EMAIL_SCHEDULED")
	id := client.Get("/scheduled-emails").AssertOK().Prop[int64]("emails.0.id")
	path := "/scheduled-emails/" + itoa(id)
	pdf := httpclienttest.Text("%PDF-1.7 fake")
	pdfs := httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.NewSequence(
		httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
			assertFlashedError(submit(t, client.From("/scheduled-emails"), http.MethodPost, path+"/delivery", nil), "EMAIL_IN_PROGRESS")
			assertFlashedError(submit(t, client.From("/scheduled-emails"), http.MethodDelete, path, nil), "EMAIL_IN_PROGRESS")
			client.Attempt(jobs.DeliverScheduledEmails{}).AssertSucceeded()
			return pdf
		}), pdf,
	))

	client.Travel(6 * time.Hour)
	client.Attempt(jobs.DeliverScheduledEmails{}).AssertSucceeded()

	pdfs.AssertSentCount(1)
	emails.AssertSentTimes[mails.Document](1)
	client.AssertDatabaseHas("email_messages", db.Values{"id": id, "attempts": 1, "status": "sent"})
	if n := countEvents(t, client, "invoice_emailed"); n != 1 {
		t.Errorf("logged %d invoice emails", n)
	}
}

func TestOwnSmtpSendsTheEmailAndARejectedLoginTurnsItOff(t *testing.T) {
	client, _ := ownerClient(t)
	stub := smtptest.Start(t, "tajne-heslo")
	confirmPassword(t, client)
	submit(t, client, http.MethodPut, "/settings/smtp", smtpForm(stub, nil)).AssertRedirect("/settings/emails")
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	form := draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID)))

	emailInvoice(t, client, inv.ID, form, "EMAIL_SENT")
	got := stub.Messages()
	if len(got) != 1 || got[0].From != "faktury@seznam.cz" || strings.Join(got[0].To, ",") != "klient@example.com,ucetni@example.com" ||
		!strings.Contains(got[0].Data, "/public/invoices/"+inv.Token) {
		t.Fatalf("the server received %+v", got)
	}

	stub.SetPassword("zmenene")
	assertFlashedError(submit(t, client.From("/invoices/"+itoa(inv.ID)), http.MethodPost, "/invoices/"+itoa(inv.ID)+"/emails", form), "EMAIL_FAILED")
	invoicePage(client, inv.ID).AssertProp("events.0.name", "invoice_email_failed")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "failed"})
	emailSettingsPage(client).AssertProp("settings.own_smtp", false)
	client.AssertDatabaseHas("events", db.Values{"name": "smtp_disabled", "detail": "127.0.0.1"})
}

func TestOwnSmtpIsNamedOnTheEmail(t *testing.T) {
	client, _ := ownerClient(t)
	stub := smtptest.Start(t, "tajne-heslo")
	confirmPassword(t, client)
	submit(t, client, http.MethodPut, "/settings/smtp", smtpForm(stub, nil)).AssertRedirect("/settings/emails")
	emails := mailtest.New(client)
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))

	emailInvoice(t, client, inv.ID, draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID))), "EMAIL_SENT")
	emails.AssertSent(func(_ mails.Document, email *mail.Email) bool {
		server, ok, err := email.Option[smtp.Server]()
		return ok && err == nil && server.Host == "127.0.0.1" && server.Port == stub.Port && server.Password == "tajne-heslo" &&
			email.From.Email == "faktury@seznam.cz" && email.From.Name == "Faktury"
	})
}

func TestAnotherAccountCannotEmailOrTouchTheAccountsEmails(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	prague, _ := time.LoadLocation("Europe/Prague")
	client.TravelTo(time.Date(2026, 12, 3, 23, 10, 0, 0, prague))
	saveEmailSettings(t, client, map[string]any{"scheduled_emails_enabled": true})
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	e := offer(t, client, estimateForm(emailedCustomer(t, client).ID, nil))
	emailInvoice(t, client, inv.ID, draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID))), "EMAIL_SCHEDULED")
	scheduled, err := model.Query[models.EmailMessage]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	other := stranger(client.NewBrowser())
	invoice := "/invoices/" + itoa(inv.ID)
	estimate := "/estimates/" + itoa(e.ID)
	assertErrorPage(submit(t, other, http.MethodPost, invoice+"/emails", draftForm(emailDraftOf(client, invoice))), http.StatusNotFound)
	assertErrorPage(submit(t, other, http.MethodPost, estimate+"/emails", draftForm(emailDraftOf(client, estimate))), http.StatusNotFound)
	assertErrorPage(submit(t, other, http.MethodPost, "/scheduled-emails/"+itoa(scheduled.ID)+"/delivery", nil), http.StatusNotFound)
	assertErrorPage(submit(t, other, http.MethodDelete, "/scheduled-emails/"+itoa(scheduled.ID), nil), http.StatusNotFound)
	other.Get("/scheduled-emails").AssertOK().AssertProp("emails", []any{})
	assertErrorPage(other.Get("/invoices/"+itoa(inv.ID)), http.StatusNotFound)

	emails.AssertNothingSent()
	client.AssertDatabaseCount("email_messages", 1)
	client.AssertDatabaseHas("email_messages", db.Values{"id": scheduled.ID, "status": "scheduled"})
	estimatePage(client, e.ID).AssertProp("estimate.sent_at", nil)
}

func TestAReadOnlyMemberCanViewScheduledMailButCannotSendInvoices(t *testing.T) {
	client, account := ownerClient(t)
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	reader := joined(client, account, models.RoleRead)

	submit(t, reader, http.MethodPost, "/invoices/"+itoa(inv.ID)+"/emails", map[string]any{"kind": "invoice", "to": "x@example.com", "subject": "S", "body": "B"}).
		AssertForbidden()
	reader.Get("/scheduled-emails").AssertOK()
	client.AssertDatabaseCount("email_messages", 0)
}

func TestDraftPdfNamesFollowTheDocumentLanguage(t *testing.T) {
	client, _ := ownerClient(t)
	httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 fake"))
	customer := emailedCustomer(t, client)
	for _, tc := range []struct{ language, invoice, estimate string }{
		{"en", "draft", "estimate"},
		{"cs", "koncept", "nabidka"},
		{"de", "entwurf", "angebot"},
	} {
		for _, kind := range draftKinds {
			id := draftSaved(t, client, kind, kind.form(customer.ID, map[string]any{"draft": true, "language": tc.language}))
			name := tc.invoice
			if kind.table == "estimates" {
				name = tc.estimate
			}
			client.Get(kind.path+"/"+itoa(id)+"/pdf").AssertOK().AssertHeader("Content-Disposition", `inline; filename="moje-firma-`+name+`.pdf"`)
		}
	}
}
