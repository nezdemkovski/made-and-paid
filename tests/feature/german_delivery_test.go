package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/mailtest"

	"app/actions"
	"app/models"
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

func TestRemindersUseTheSupplierSnapshotDocumentTypeAndCurrentFederalStatus(t *testing.T) {
	for _, tc := range []struct {
		name, issuer, currency string
		document               models.DocumentType
		federal                *bool
		want                   int
	}{
		{"ordinary customer", "DE", "EUR", models.DocumentTypeInvoice, new(false), 1},
		{"federal customer", "DE", "EUR", models.DocumentTypeInvoice, new(true), 0},
		{"federal proforma", "DE", "EUR", models.DocumentTypeProforma, new(true), 1},
		{"Czech issuer", "CZ", "CZK", models.DocumentTypeInvoice, new(true), 1},
		{"US issuer", "US", "USD", models.DocumentTypeInvoice, new(true), 1},
		{"snapshot email without a contact", "DE", "EUR", models.DocumentTypeInvoice, nil, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, account := ownerClient(t)
			companyIn(t, client, account, tc.issuer)
			client.TravelTo(day(t, "2026-11-02"))
			emails := mailtest.New(client)
			httpclienttest.New(client).PreventStrayRequests()
			saveEmailSettings(t, client, map[string]any{"due_date_reminders": "send", "overdue_reminders": "send", "repeated_reminders": true})
			buyer := addContact(t, client, map[string]any{"name": "Kunde AG", "country": "DE", "email": "buyer@example.org"})
			inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{
				"document_type": tc.document, "currency": tc.currency, "due": 7, "order_number": "991-12345-73",
				"lines": []any{line("Design", "1", "1800", "0")},
			}))
			onInvoice(t, client, http.MethodPost, inv.ID, "/sent", nil)
			ctx := client.Context()
			if tc.federal == nil {
				if _, err := db.Table("invoices").WhereEq("id", inv.ID).Update(ctx, db.Values{"contact_id": nil}); err != nil {
					t.Fatal(err)
				}
			} else if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(ctx, db.Values{"federal_recipient": *tc.federal}); err != nil {
				t.Fatal(err)
			}

			for _, sweep := range []struct {
				date string
				want int
			}{{"2026-11-07", tc.want}, {"2026-11-08", 0}, {"2026-11-12", tc.want}, {"2026-11-13", 0}} {
				client.TravelTo(day(t, sweep.date))
				if n, err := actions.SendAllReminders(ctx, nil); err != nil || n != sweep.want {
					t.Fatalf("sent %d reminders on %s, want %d: %v", n, sweep.date, sweep.want, err)
				}
			}
			if tc.want == 0 {
				form := draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID)))
				form["kind"] = models.EmailReminder
				assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/emails", form), "DE_FEDERAL_PORTAL")
				remind(t, client, "2026-11-19")
				client.AssertDatabaseEmpty("email_messages")
				emails.AssertNothingSent()
				return
			}
			client.AssertDatabaseCount("email_messages", 2)
			sent := sentDocuments(emails)
			if len(sent) != 2 {
				t.Fatalf("sent %d reminders, want one due and one overdue", len(sent))
			}
			for i, kind := range []models.EmailKind{models.EmailDueDateReminder, models.EmailReminder} {
				client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "kind": kind, "automatic": true, "status": models.EmailSent, "attempts": 1})
				if sent[i].Mailable.Kind != kind || !sent[i].HasTo("buyer@example.org") {
					t.Fatalf("expected %s at the buyer's address", kind)
				}
			}
			client.AssertDatabaseHas("events", db.Values{"invoice_id": inv.ID, "name": models.EventInvoiceDueReminderSent})
			client.AssertDatabaseHas("events", db.Values{"invoice_id": inv.ID, "name": models.EventInvoiceReminderSent})
		})
	}
}

func TestScheduledRemindersRecheckFederalStatusAndPDFConsent(t *testing.T) {
	for _, tc := range []struct {
		name     string
		update   db.Values
		fault    string
		status   models.EmailStatus
		attempts int
	}{
		{"unrelated edit", db.Values{"private_note": "Called"}, "", models.EmailSent, 1},
		{"federal recipient", db.Values{"federal_recipient": true}, "DE_FEDERAL_PORTAL", models.EmailCancelled, 0},
		{"revoked consent", db.Values{"pdf_consent": false}, "DE_PDF_CONSENT", models.EmailFailed, 1},
		{"different consenting address", db.Values{"email": "new@example.org"}, "DE_PDF_CONSENT", models.EmailFailed, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, buyer := germanSeller(t)
			emails := mailtest.New(client)
			httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF-approved")).PreventStrayRequests()
			saveEmailSettings(t, client, map[string]any{"overdue_reminders": "send", "scheduled_emails_enabled": true, "invoice_pdf_attachments": "attach"})
			contact := db.Table("contacts").WhereEq("id", buyer.ID)
			if _, err := contact.Update(client.Context(), db.Values{"pdf_consent": true}); err != nil {
				t.Fatal(err)
			}
			inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "due": 7, "lines": []any{line("Design", "1", "1800", "0")}}))
			form := draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID)))
			form["kind"] = models.EmailReminder
			client.TravelTo(moment(t, "2026-12-03T22:30:00Z"))
			client.Command("emails:send-reminders").AssertSuccessful()
			client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "kind": models.EmailReminder, "status": models.EmailScheduled, "attach_pdf": true, "attempts": 0})
			emails.AssertNothingSent()

			if _, err := contact.Update(client.Context(), tc.update); err != nil {
				t.Fatal(err)
			}
			deliverScheduled(client, day(t, "2026-12-04")).AssertSucceeded()
			deliverScheduled(client, day(t, "2026-12-05")).AssertSucceeded()
			client.Command("emails:send-reminders").AssertSuccessful()
			if tc.fault != "" {
				assertFlashedError(onInvoice(t, client.From("/invoices/"+itoa(inv.ID)), http.MethodPost, inv.ID, "/emails", form), tc.fault)
				emails.AssertNothingSent()
				client.AssertDatabaseMissing("events", db.Values{"invoice_id": inv.ID, "name": models.EventInvoiceReminderSent})
			} else if sent := sentDocuments(emails); len(sent) != 1 || !sent[0].HasTo("buchhaltung@kunde.example") || len(sent[0].Attachments) != 1 {
				t.Fatal("expected one reminder with its PDF at the consenting address")
			}
			client.AssertDatabaseCount("email_messages", 1)
			client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": tc.status, "attempts": tc.attempts})
		})
	}
}
