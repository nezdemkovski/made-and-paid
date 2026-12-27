package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/mailtest"

	"app/support/tax/countries/de/xinvoice"
)

func TestContactPhoneEditKeepsInvoiceEmailFormatUntilExplicitlyCleared(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "DE")
	form := map[string]any{
		"type": "customer", "name": "Kunde AG", "country": "DE", "email": "buchhaltung@kunde.example",
		"street": "Leopoldstraße 50", "city": "München", "zip": "80802", "invoice_email_format": xinvoice.FormatXRechnung,
	}
	buyer := addContact(t, client, form)
	path := "/contacts/" + itoa(buyer.ID)

	delete(form, "invoice_email_format")
	form["phone"] = "+49 30 54321"
	submit(t, client, http.MethodPut, path, form).AssertRedirect(path)
	client.AssertDatabaseHas("contacts", db.Values{"id": buyer.ID, "phone": "+49 30 54321", "invoice_email_format": xinvoice.FormatXRechnung})

	form["invoice_email_format"] = nil
	submit(t, client, http.MethodPut, path, form).AssertRedirect(path)
	client.AssertDatabaseHas("contacts", db.Values{"id": buyer.ID, "phone": "+49 30 54321", "invoice_email_format": nil})
}

func TestContactEmailDraftsUseTheMatchingBodyAndAttachmentPreference(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := addContact(t, client, map[string]any{
		"name": "Contact mail", "email": "customer@example.com", "pdf_attachments": false, "estimate_pdf_attachments": true,
		"custom_email_text": "Invoice #no#", "proforma_email_text": "Advance #no#", "due_date_reminder_email_text": "Due #no#",
		"overdue_email_text": "Late #no#", "invoice_from_proforma_email_text": "Settled #no#", "thank_you_email_text": "Thanks #no#", "custom_estimate_email_text": "Offer #no#",
	})
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	estimate := offer(t, client, estimateForm(buyer.ID, nil))
	invoicePath := "/invoices/" + itoa(inv.ID)
	estimatePath := "/estimates/" + itoa(estimate.ID)
	if emailDraftOf(client, estimatePath).AttachPdf {
		t.Fatal("disabled attachments cannot be enabled by a contact")
	}
	saveEmailSettings(t, client, map[string]any{"invoice_pdf_attachments": "attach", "estimate_pdf_attachments": "dont_attach"})
	for kind, body := range map[string]string{
		"invoice":               "Invoice #no#",
		"proforma":              "Advance #no#",
		"due_date_reminder":     "Due #no#",
		"reminder":              "Late #no#",
		"invoice_from_proforma": "Settled #no#",
		"thank_you":             "Thanks #no#",
	} {
		d := emailDraftOf(client, invoicePath+"?email_kind="+kind)
		if d.Body != body || d.AttachPdf {
			t.Errorf("%s draft: %+v", kind, d)
		}
	}
	if d := emailDraftOf(client, estimatePath); d.Body != "Offer #no#" || !d.AttachPdf {
		t.Errorf("estimate draft: %+v", d)
	}
}

func TestContactReminderPreferencesRespectTheAccountMode(t *testing.T) {
	for _, tc := range []struct {
		mode      string
		due, late []string
	}{
		{"disabled", nil, nil},
		{"dont_send", []string{"due"}, []string{"late"}},
		{"send", []string{"due", "default"}, []string{"late", "default"}},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			client, _ := ownerClient(t)
			client.TravelTo(day(t, "2026-12-01"))
			emails := mailtest.New(client)
			saveEmailSettings(t, client, map[string]any{"due_date_reminders": tc.mode, "overdue_reminders": tc.mode})
			numbers := map[string]string{}
			for _, name := range []string{"due", "late", "default"} {
				fields := map[string]any{"name": name, "email": name + "@example.com", "due_date_reminder_email_text": "Due #no#", "overdue_email_text": "Late #no#"}
				if name != "default" {
					fields["due_reminders"] = name == "due"
					fields["overdue_reminders"] = name == "late"
				}
				buyer := addContact(t, client, fields)
				inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-01", "due": 4}))
				onInvoice(t, client, http.MethodPost, inv.ID, "/sent", nil)
				numbers[name] = *inv.Number
			}
			remind(t, client, "2026-12-02")
			remind(t, client, "2026-12-09")
			sent := sentDocuments(emails)
			if len(sent) != len(tc.due)+len(tc.late) {
				t.Fatalf("sent %v", subjectsSent(emails))
			}
			for j, name := range append(tc.due, tc.late...) {
				prefix := "Due "
				if j >= len(tc.due) {
					prefix = "Late "
				}
				if !sent[j].HasTo(name+"@example.com") || sent[j].Text != prefix+numbers[name] {
					t.Errorf("unexpected reminder for %s: %q", name, sent[j].Text)
				}
			}
		})
	}
}

func TestContactEmailDefaultsApplyUntilOverriddenOrCleared(t *testing.T) {
	s := newInvoicesAPI(t)
	emails := mailtest.New(s.guest)
	httpclienttest.New(s.guest).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 fake"))
	saveEmailSettings(t, s.web, map[string]any{"invoice_pdf_attachments": "dont_attach"})
	inv := s.create(t, nil)
	path := s.path("/contacts/" + itoa(s.buyer.ID))
	s.api.PatchJSON(path, map[string]any{"custom_email_text": "Invoice #no#", "pdf_attachments": true}).AssertOK()
	send := s.on(inv.ID, "/emails")
	s.api.PostJSON(send, map[string]any{}).AssertCreated()
	s.api.PostJSON(send, map[string]any{"body": "Once", "attach_pdf": false}).AssertCreated()
	s.api.PatchJSON(path, map[string]any{"custom_email_text": nil, "pdf_attachments": nil}).AssertOK()
	s.api.PostJSON(send, map[string]any{}).AssertCreated()
	sent := sentDocuments(emails)
	if len(sent) != 3 {
		t.Fatalf("sent %d messages", len(sent))
	}
	if sent[0].Text != "Invoice "+*inv.Number || len(sent[0].Attachments) != 1 || sent[0].Attachments[0].ContentType() != "application/pdf" {
		t.Fatal("missing contact text or invoice PDF")
	}
	if sent[1].Text != "Once" || len(sent[1].Attachments) != 0 {
		t.Fatal("explicit message options did not win")
	}
	if !strings.Contains(sent[2].Text, "/public/invoices/"+inv.Token) || len(sent[2].Attachments) != 0 {
		t.Fatal("clearing the contact did not restore account defaults")
	}
}
