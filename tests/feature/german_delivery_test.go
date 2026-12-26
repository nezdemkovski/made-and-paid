package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/mailtest"

	"app/actions"
)

func TestGermanPDFRequiresConsentAndRechecksTheDeliveryYear(t *testing.T) {
	client, buyer := germanSeller(t)
	client.TravelTo(time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC))
	emails := mailtest.New(client)
	httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF-allowed")).PreventStrayRequests()
	saveEmailSettings(t, client, map[string]any{"scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "18:00"})
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-31", "currency": "EUR", "lines": []any{line("Design", "1", "180", "0")}}))
	form := draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID)))
	form["attach_pdf"], form["attachment_format"] = true, "pdf"
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/emails", form), "DE_PDF_CONSENT")
	client.AssertDatabaseCount("email_messages", 0)
	form["pdf_consent"] = true
	emailInvoice(t, client, inv.ID, form, "EMAIL_SCHEDULED")
	client.TravelTo(time.Date(2027, 1, 1, 11, 0, 0, 0, time.UTC))
	scheduled := client.Get("/scheduled-emails").AssertOK().Prop[[]emailView]("emails")
	assertFlashedError(submit(t, client, http.MethodPost, "/scheduled-emails/"+itoa(scheduled[0].ID)+"/delivery", nil), "EMAIL_FAILED")
	emails.AssertNothingSent()
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "failed"})
	client.AssertDatabaseMissing("document_archive", db.Values{"invoice_id": inv.ID, "kind": "prepared"})
}

func TestGermanPDFUsesOnlyTheConsentingRecipientAndRequires2027Evidence(t *testing.T) {
	client, buyer := germanSeller(t)
	client.TravelTo(time.Date(2027, 3, 3, 11, 0, 0, 0, time.UTC))
	emails := mailtest.New(client)
	httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF-allowed")).PreventStrayRequests()
	if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"pdf_consent": true}); err != nil {
		t.Fatal(err)
	}
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2027-03-03", "currency": "EUR", "lines": []any{line("Design", "1", "180", "0")}}))
	form := draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID)))
	form["attach_pdf"], form["attachment_format"] = true, "pdf"
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/emails", form), "DE_PDF_TURNOVER")
	form["pdf_basis"] = "turnover_2026"
	form["cc"] = "someone@example.org"
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/emails", form), "DE_PDF_CONSENT")
	emails.AssertNothingSent()
	client.AssertDatabaseCount("email_messages", 0)
	delete(form, "cc")
	emailInvoice(t, client, inv.ID, form, "EMAIL_SENT")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "pdf_basis": "turnover_2026", "status": "sent"})
	record, err := db.SelectOne[struct {
		Basis   string
		Consent bool
	}](client.Context(), "select metadata->>'pdf_basis' as basis, (metadata->>'pdf_consent')::boolean as consent from document_archive where invoice_id=? and kind='prepared'", inv.ID)
	if err != nil || record.Basis != "turnover_2026" || record.Consent {
		t.Fatalf("expected saved consent and turnover declaration, got %+v %v", record, err)
	}
	if len(sentDocuments(emails)) != 1 {
		t.Fatal("expected one accepted invoice")
	}
}

func TestGermanFederalEmailCannotBypassPortalWithLinkOnly(t *testing.T) {
	client, buyer := germanSeller(t)
	emails := mailtest.New(client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "991-12345-73", "lines": []any{line("Design", "1", "180", "0")}}))
	form := draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID)))
	if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"federal_recipient": true}); err != nil {
		t.Fatal(err)
	}
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/emails", form), "DE_FEDERAL_PORTAL")
	form["kind"] = "reminder"
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/emails", form), "DE_FEDERAL_PORTAL")
	client.AssertDatabaseCount("email_messages", 0)
	emails.AssertNothingSent()
}

func TestFederalRecipientSkipsRepeatedOverdueReminders(t *testing.T) {
	client, buyer := germanSeller(t)
	emails := mailtest.New(client)
	saveEmailSettings(t, client, map[string]any{"overdue_reminders": "send", "overdue_reminder_days": 3, "repeated_reminders": true})
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "due": 7, "order_number": "991-12345-73", "lines": []any{line("Design", "1", "180", "0")}}))
	if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"federal_recipient": true}); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"2026-12-03", "2026-12-10"} {
		client.TravelTo(day(t, d))
		n, err := actions.SendAllReminders(client.Context(), nil)
		if err != nil || n != 0 {
			t.Fatalf("sent %d reminders on %s: %v", n, d, err)
		}
	}
	emails.AssertNothingSent()
	client.AssertDatabaseMissing("email_messages", db.Values{"invoice_id": inv.ID})
}
