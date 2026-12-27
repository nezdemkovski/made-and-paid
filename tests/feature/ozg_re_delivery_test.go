package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/actions"
	"app/models"
	"app/support/smtp/smtptest"
)

func federalSeller(t *testing.T, settings map[string]any) (*laraveltest.Client, contact) {
	t.Helper()
	client, account := ownerClient(t, laraveltest.FakeDisk(), laraveltest.Env(map[string]string{"OZG_RE_EMAIL_DOMAIN": "ozg.example", "MAIL_MAILER": "smtp", "MAIL_SMTP_URL": "smtp://127.0.0.1:1026"}))
	buyer := germanCompany(t, client, account)
	if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"federal_recipient": true, "email_copy": "copy@example.org"}); err != nil {
		t.Fatal(err)
	}
	saveEmailSettings(t, client, settings)
	return client, buyer
}

func federalBill(t *testing.T, client *laraveltest.Client, buyer contact, reference string) invoiceView {
	t.Helper()
	return issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "payment_method": "bank", "order_number": reference, "lines": []any{line("Design", "1", "180", "0")}}))
}

func portalForm(client *laraveltest.Client, id int64) map[string]any {
	draft := invoicePage(client, id).ReloadOnly("emailDraft").Prop[struct {
		Confirmation string `json:"ozg_re_confirmation"`
	}]("emailDraft")
	return map[string]any{"ozg_re_confirmation": draft.Confirmation}
}

func TestOZGReSendsOnlyOneArchivedXMLToTheConfiguredPortal(t *testing.T) {
	client, buyer := federalSeller(t, map[string]any{"ozg_re_address": "seller@ozg.example"})
	emails := mailtest.New(client)
	inv := federalBill(t, client, buyer, "991-12345-73")
	path := "/invoices/" + itoa(inv.ID)
	attach(client, path+"/attachments", "terms.txt", []byte("Private terms")).AssertRedirect(path)
	form := portalForm(client, inv.ID)
	form["to"] = "elsewhere@example.org"
	form["cc"] = "copy@example.org"
	form["attachment_format"] = "pdf"
	form["body"] = "#link#"
	onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", form).AssertFlash("toast.code", "OZG_RE_SENT")
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", map[string]any{}), "OZG_RE_DUPLICATE")
	sent := sentDocuments(emails)
	if len(sent) != 1 || len(sent[0].To) != 1 || !sent[0].HasTo("seller@ozg.example") || len(sent[0].CC)+len(sent[0].BCC) != 0 || len(sent[0].Attachments) != 1 || strings.Contains(sent[0].Text, inv.Token) {
		t.Fatal("expected exactly one portal submission without copies, extra files or public link")
	}
	file := sent[0].Attachments[0]
	data, err := file.Read(client.Context())
	if err != nil || !strings.HasSuffix(file.Name(), ".xml") || !strings.Contains(string(data), "<cbc:BuyerReference>991-12345-73</cbc:BuyerReference>") {
		t.Fatalf("invalid federal XML: %s %v", file.Name(), err)
	}
	client.AssertDatabaseCount("email_messages", 1)
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "ozg_re": true, "status": "sent", "attachment_format": "xrechnung"})
	client.AssertDatabaseHas("document_archive", db.Values{"invoice_id": inv.ID, "kind": "prepared", "payload": data})
	client.AssertDatabaseHas("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
	assertErrorPage(submit(t, stranger(client), http.MethodPost, path+"/ozg-re", map[string]any{}), http.StatusNotFound)
}

func TestOZGReRejectsAnUnconfiguredSenderAndSeparateReceivingSystems(t *testing.T) {
	client, buyer := federalSeller(t, nil)
	emails := mailtest.New(client)
	inv := federalBill(t, client, buyer, "991-12345-73")
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", map[string]any{}), "OZG_RE_UNAVAILABLE")
	saveEmailSettings(t, client, map[string]any{"ozg_re_address": "seller@ozg.example"})
	other := federalBill(t, client, buyer, "993-12345-18")
	assertFlashedError(onInvoice(t, client, http.MethodPost, other.ID, "/ozg-re", map[string]any{}), "OZG_RE_UNAVAILABLE")
	if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"federal_recipient": false}); err != nil {
		t.Fatal(err)
	}
	invoicePage(client, inv.ID)
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", map[string]any{}), "OZG_RE_UNAVAILABLE")
	client.AssertDatabaseCount("email_messages", 0)
	client.AssertDatabaseMissing("document_archive", db.Values{"kind": "prepared"})
	emails.AssertNothingSent()
}

func TestOZGReScheduledSubmissionCannotBeRedirectedAfterApproval(t *testing.T) {
	client, buyer := federalSeller(t, map[string]any{"ozg_re_address": "seller@ozg.example", "scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "18:00"})
	client.TravelTo(time.Date(2026, 12, 3, 22, 10, 0, 0, time.UTC))
	emails := mailtest.New(client)
	inv := federalBill(t, client, buyer, "992-AZ-85")
	onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", portalForm(client, inv.ID)).AssertFlash("toast.code", "OZG_RE_SCHEDULED")
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", map[string]any{}), "OZG_RE_DUPLICATE")
	saveEmailSettings(t, client, map[string]any{"ozg_re_address": "other@ozg.example", "scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "18:00"})
	scheduled := client.Get("/scheduled-emails").AssertOK().Prop[[]emailView]("emails")
	if len(scheduled) != 1 {
		t.Fatalf("expected one queued submission, got %d", len(scheduled))
	}
	assertFlashedError(submit(t, client, http.MethodPost, "/scheduled-emails/"+itoa(scheduled[0].ID)+"/delivery", nil), "EMAIL_FAILED")
	emails.AssertNothingSent()
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "failed"})
	client.AssertDatabaseMissing("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
}

func TestOZGReVerifiesTheApprovedXMLBeforeTheWorkerSends(t *testing.T) {
	client, buyer := federalSeller(t, map[string]any{"ozg_re_address": "seller@ozg.example", "scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "18:00"})
	client.TravelTo(time.Date(2026, 12, 3, 22, 10, 0, 0, time.UTC))
	emails := mailtest.New(client)
	inv := federalBill(t, client, buyer, "992-AZ-85")
	onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", portalForm(client, inv.ID)).AssertFlash("toast.code", "OZG_RE_SCHEDULED")
	if _, err := db.Table("invoices").WhereEq("id", inv.ID).Update(client.Context(), db.Values{"order_number": "991-12345-73"}); err != nil {
		t.Fatal(err)
	}
	deliverScheduled(client, time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)).AssertFailed()
	emails.AssertNothingSent()
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "failed", "error": "Check the OZG-RE address, federal recipient and invoice before submitting"})
	client.AssertDatabaseMissing("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
}

func TestOZGReRejectsNonSMTPTransports(t *testing.T) {
	for _, mailer := range []string{"log", "resend"} {
		t.Run(mailer, func(t *testing.T) {
			client, account := ownerClient(t, laraveltest.Env(map[string]string{"OZG_RE_EMAIL_DOMAIN": "ozg.example", "MAIL_MAILER": mailer, "RESEND_API_KEY": "test"}))
			buyer := germanCompany(t, client, account)
			if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"federal_recipient": true}); err != nil {
				t.Fatal(err)
			}
			saveEmailSettings(t, client, map[string]any{"ozg_re_address": "seller@ozg.example"})
			emails := mailtest.New(client)
			inv := federalBill(t, client, buyer, "991-12345-73")
			assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", portalForm(client, inv.ID)), "SMTP_NOT_CONFIGURED")
			client.AssertDatabaseCount("email_messages", 0)
			emails.AssertNothingSent()
		})
	}
}

func TestOZGReCannotBeCopiedOnRegularCustomerMail(t *testing.T) {
	client, buyer := federalSeller(t, map[string]any{"ozg_re_address": "seller@ozg.example"})
	if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"federal_recipient": false}); err != nil {
		t.Fatal(err)
	}
	emails := mailtest.New(client)
	inv := federalBill(t, client, buyer, "991-12345-73")
	form := draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID)))
	form["cc"] = "accounts%billing@ozg.example"
	form["attachment_format"] = "xrechnung"
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/emails", form), "OZG_RE_UNAVAILABLE")
	client.AssertDatabaseCount("email_messages", 0)
	emails.AssertNothingSent()
}

func TestOZGReQueueHidesTheMailboxAndDeliversOnceWhenTheWindowOpens(t *testing.T) {
	client, buyer := federalSeller(t, map[string]any{"ozg_re_address": "seller@ozg.example", "scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "18:00"})
	client.TravelTo(time.Date(2026, 12, 3, 22, 10, 0, 0, time.UTC))
	emails := mailtest.New(client)
	inv := federalBill(t, client, buyer, "992-AZ-85")
	onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", portalForm(client, inv.ID)).AssertFlash("toast.code", "OZG_RE_SCHEDULED")
	path := "/invoices/" + itoa(inv.ID)
	attach(client, path+"/attachments", "internal.pdf", pdf).AssertRedirect(path)
	client.Get("/scheduled-emails").AssertOK().AssertProp("emails.0.to", "OZG-RE")
	invoicePage(client, inv.ID).ReloadOnly("emailDraft").AssertProp("emailDraft.ozg_re_pending", true)
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/sent", nil), "OZG_RE_PENDING")
	invoicePage(client, inv.ID).AssertProp("invoice.sent_at", nil)
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "scheduled", "attempts": 0})
	emails.AssertNothingSent()
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	deliverScheduled(client, now).AssertSucceeded()
	deliverScheduled(client, now.Add(time.Hour)).AssertSucceeded()
	sent := sentDocuments(emails)
	if len(sent) != 1 || !sent[0].HasTo("seller@ozg.example") {
		t.Fatal("expected exactly one message to the saved portal mailbox")
	}
	client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "sent_at": now})
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "sent", "attempts": 1})
}

func TestOZGReDoesNotClaimManualStatusIsAPortalSubmission(t *testing.T) {
	client, buyer := federalSeller(t, map[string]any{"ozg_re_address": "seller@ozg.example"})
	emails := mailtest.New(client)
	inv := federalBill(t, client, buyer, "991-12345-73")
	onInvoice(t, client, http.MethodPost, inv.ID, "/sent", nil).AssertFlash("toast.code", "INVOICE_SENT")
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", map[string]any{}), "OZG_RE_MARKED_SENT")
	client.AssertDatabaseCount("email_messages", 0)
	emails.AssertNothingSent()
}

func TestOZGReConfirmationExpiresWhenTheRouteOrMailboxChanges(t *testing.T) {
	client, buyer := federalSeller(t, map[string]any{"ozg_re_address": "seller@ozg.example"})
	emails := mailtest.New(client)
	inv := federalBill(t, client, buyer, "991-12345-73")
	form := portalForm(client, inv.ID)
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", map[string]any{}), "OZG_RE_STALE")
	if _, err := db.Table("invoices").WhereEq("id", inv.ID).Update(client.Context(), db.Values{"order_number": "992-AZ-85"}); err != nil {
		t.Fatal(err)
	}
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", form), "OZG_RE_STALE")
	form = portalForm(client, inv.ID)
	saveEmailSettings(t, client, map[string]any{"ozg_re_address": "other@ozg.example"})
	invoicePage(client, inv.ID)
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", form), "OZG_RE_STALE")
	client.AssertDatabaseCount("email_messages", 0)
	client.AssertDatabaseMissing("document_archive", db.Values{"kind": "prepared"})
	emails.AssertNothingSent()
}

func TestOZGReMissingSMTPReplyBlocksASecondSubmission(t *testing.T) {
	client, buyer := federalSeller(t, map[string]any{"ozg_re_address": "seller@ozg.example"})
	stub := smtptest.Start(t, "tajne-heslo")
	client.PasswordConfirmed()
	submit(t, client, http.MethodPut, "/settings/smtp", smtpForm(stub, nil)).AssertRedirect("/settings/emails")
	inv := federalBill(t, client, buyer, "991-12345-73")
	form := portalForm(client, inv.ID)
	stub.DisconnectAfterData(false)
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", form), "OZG_RE_UNCONFIRMED")
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", form), "OZG_RE_DUPLICATE")
	if len(stub.Messages()) != 1 {
		t.Fatal("expected only the original SMTP attempt")
	}
	client.AssertDatabaseHas("mail_deliveries", db.Values{"accepted_at": nil})
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "scheduled", "attempts": 1})
	client.AssertDatabaseMissing("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
	path := "/invoices/" + itoa(inv.ID)
	client.Get(path+"?email_kind=reminder").ReloadOnly("emailDraft").AssertProp("emailDraft.kind", "reminder").AssertProp("emailDraft.ozg_re_pending", true)
	assertFlashedError(submit(t, client, http.MethodDelete, path, nil), "OZG_RE_PENDING")
	client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "deleted_at": nil})
	ctx := client.Context()
	if _, err := db.Table("invoices").WhereEq("id", inv.ID).Update(ctx, db.Values{"deleted_at": time.Now().AddDate(-1, 0, 0)}); err != nil {
		t.Fatal(err)
	}
	assertFlashedError(submit(t, client, http.MethodDelete, "/trashed-invoices/"+itoa(inv.ID), nil), "OZG_RE_PENDING")
	if err := actions.PurgeTrash(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID})
	client.AssertDatabaseHas("mail_deliveries", db.Values{"accepted_at": nil})
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "scheduled", "attempts": 1})
}

func TestOZGReUnconfirmedSubmissionWaitsForReconciliationWithoutRetrying(t *testing.T) {
	client, buyer := federalSeller(t, map[string]any{"ozg_re_address": "seller@ozg.example", "scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "18:00"})
	client.TravelTo(time.Date(2026, 12, 3, 22, 10, 0, 0, time.UTC))
	stub := smtptest.Start(t, "tajne-heslo")
	client.PasswordConfirmed()
	submit(t, client, http.MethodPut, "/settings/smtp", smtpForm(stub, nil)).AssertRedirect("/settings/emails")
	inv := federalBill(t, client, buyer, "991-12345-73")
	form := portalForm(client, inv.ID)
	onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", form).AssertFlash("toast.code", "OZG_RE_SCHEDULED")
	stub.DisconnectAfterData(false)
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	deliverScheduled(client, now).AssertSucceeded()
	deliverScheduled(client, now.Add(time.Hour)).AssertSucceeded()
	ctx := client.Context()
	if due, err := actions.DueEmails(ctx).Exists(ctx); err != nil || due {
		t.Fatalf("unconfirmed submission still due: %v, %v", due, err)
	}
	id := client.Get("/scheduled-emails").AssertOK().AssertProp("emails.0.ozg_re_unconfirmed", true).Prop[int64]("emails.0.id")
	account, err := db.Table("invoices").WhereEq("id", inv.ID).Value[int64](ctx, "account_id")
	if err != nil {
		t.Fatal(err)
	}
	page, err := actions.MCPScheduledEmails(ctx, account, actions.MCPPageQuery{Page: 1})
	if err != nil || len(page.Items) != 1 || !page.Items[0].OZGRe || !page.Items[0].OZGReUnconfirmed || page.Items[0].ScheduledFor != nil {
		t.Fatalf("MCP schedule: %+v, %v", page, err)
	}
	path := "/scheduled-emails/" + itoa(id)
	assertFlashedError(submit(t, client.From("/scheduled-emails"), http.MethodPost, path+"/delivery", nil), "OZG_RE_UNCONFIRMED")
	assertFlashedError(submit(t, client.From("/scheduled-emails"), http.MethodDelete, path, nil), "OZG_RE_UNCONFIRMED")
	invoicePage(client, inv.ID).ReloadOnly("emailDraft").AssertProp("emailDraft.ozg_re_pending", true)
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", form), "OZG_RE_DUPLICATE")
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/sent", nil), "OZG_RE_PENDING")
	client.AssertDatabaseHas("email_messages", db.Values{"id": id, "attempts": 1, "status": "scheduled"})
	client.AssertDatabaseMissing("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
	if _, err := db.Table("mail_deliveries").WhereEq("email_message_id", id).Update(ctx, db.Values{"accepted_at": now}); err != nil {
		t.Fatal(err)
	}
	deliverScheduled(client, now.Add(2*time.Hour)).AssertSucceeded()
	client.AssertDatabaseHas("email_messages", db.Values{"id": id, "attempts": 1, "status": "sent", "sent_at": now})
	client.AssertDatabaseHas("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
	if len(stub.Messages()) != 1 {
		t.Fatal("expected only the original SMTP attempt")
	}
}

func TestOZGReRefusedMailboxStaysPrivateOnImmediateAndScheduledSends(t *testing.T) {
	const address = "private@ozg.example"
	client, buyer := federalSeller(t, map[string]any{"ozg_re_address": address, "scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "18:00"})
	stub := smtptest.Start(t, "tajne-heslo")
	client.PasswordConfirmed()
	submit(t, client, http.MethodPut, "/settings/smtp", smtpForm(stub, nil)).AssertRedirect("/settings/emails")
	stub.RejectRecipient(address)
	inv := federalBill(t, client, buyer, "991-12345-73")
	form := portalForm(client, inv.ID)
	client.PostJSON("/invoices/"+itoa(inv.ID)+"/ozg-re", form).AssertBadRequest().AssertJSONPath("code", "EMAIL_FAILED").AssertJSONMissingPath("reason").AssertDontSee(address)
	client.TravelTo(time.Date(2026, 12, 3, 22, 10, 0, 0, time.UTC))
	onInvoice(t, client, http.MethodPost, inv.ID, "/ozg-re", form).AssertFlash("toast.code", "OZG_RE_SCHEDULED")
	id := client.Get("/scheduled-emails").AssertOK().Prop[int64]("emails.0.id")
	client.PostJSON("/scheduled-emails/"+itoa(id)+"/delivery", nil).AssertBadRequest().AssertJSONPath("code", "EMAIL_FAILED").AssertJSONMissingPath("reason").AssertDontSee(address)
	client.AssertDatabaseHas("email_messages", db.Values{"id": id, "status": "failed"})
	client.AssertDatabaseMissing("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
	if len(stub.Messages()) != 0 {
		t.Fatal("a refused portal address received an invoice")
	}
}

func TestOZGReRechecksOriginalSenderBeforeScheduledDelivery(t *testing.T) {
	client, buyer := federalSeller(t, map[string]any{"ozg_re_address": "seller@ozg.example", "scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "18:00"})
	client.TravelTo(time.Date(2026, 12, 3, 22, 10, 0, 0, time.UTC))
	emails := mailtest.New(client)
	inv := federalBill(t, client, buyer, "991-12345-73")
	ctx := client.Context()
	id, err := db.Table("invoices").WhereEq("id", inv.ID).Value[int64](ctx, "account_id")
	if err != nil {
		t.Fatal(err)
	}
	writer := joined(client.NewBrowser(), models.Account{ID: id}, models.RoleWrite)
	onInvoice(t, writer, http.MethodPost, inv.ID, "/ozg-re", portalForm(writer, inv.ID)).AssertFlash("toast.code", "OZG_RE_SCHEDULED")
	if _, err := db.Table("memberships").WhereEq("account_id", id).WhereEq("role", models.RoleWrite).Update(ctx, db.Values{"role": models.RoleRead}); err != nil {
		t.Fatal(err)
	}
	deliverScheduled(client, time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)).AssertSucceeded()
	emails.AssertNothingSent()
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": models.EmailCancelled, "attempts": 0})
	client.AssertDatabaseHas("document_archive", db.Values{"invoice_id": inv.ID, "kind": "prepared"})
	client.AssertDatabaseMissing("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
	client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "sent_at": nil})
}
