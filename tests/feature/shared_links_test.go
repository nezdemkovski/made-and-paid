package feature_test

import (
	"crypto/rand"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/mails"
	"app/models"
)

func servedAt(address string) laraveltest.Option {
	return laraveltest.Env(map[string]string{"APP_URL": address})
}

func assertPdfInsteadOfLink(t *testing.T, email mailtest.Email[mails.Document], phrase string) {
	t.Helper()
	if !strings.Contains(email.Text, phrase) || strings.Contains(email.Text, "://") || strings.Contains(email.Text, "#link#") {
		t.Errorf("text %q", email.Text)
	}
	if len(email.Attachments) != 1 || email.Attachments[0].ContentType() != "application/pdf" {
		t.Errorf("%d attachments", len(email.Attachments))
	}
}

func TestSharedLinksUseThePublicAddressWhereverTheAppIsOpened(t *testing.T) {
	client, _ := ownerClient(t, servedAt("https://billing.example"))
	emails := mailtest.New(client)
	client.TravelTo(day(t, "2026-11-05"))
	buyer := emailedCustomer(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	quote := offer(t, client, estimateForm(buyer.ID, nil))
	invoiceLink, quoteLink := "https://billing.example/public/invoices/"+inv.Token, "https://billing.example/public/estimates/"+quote.Token
	invoicePage(client, inv.ID).AssertProp("invoice.public_url", invoiceLink)
	estimatePage(client, quote.ID).AssertProp("estimate.public_url", quoteLink)

	draft := emailDraftOf(client, "/invoices/"+itoa(inv.ID))
	if !draft.LinksWork {
		t.Error("the draft reports that links do not work")
	}
	emailInvoice(t, client, inv.ID, draftForm(draft), "EMAIL_SENT")
	path := "/estimates/" + itoa(quote.ID)
	submit(t, client, http.MethodPost, path+"/emails", draftForm(emailDraftOf(client, path))).AssertFlash("toast.code", "EMAIL_SENT")
	sent := sentDocuments(emails)
	if len(sent) != 2 || !strings.Contains(sent[0].Text, invoiceLink) || !strings.Contains(sent[1].Text, quoteLink) || len(sent[0].Attachments) != 0 {
		t.Fatalf("sent %+v", sent)
	}

	if links := feedsOf(t, client); !strings.HasPrefix(links.Events, "https://billing.example/") || !strings.HasPrefix(links.Todos, "https://billing.example/") {
		t.Errorf("feeds %+v", links)
	}
	invited := submit(t, client, http.MethodPost, "/settings/members", map[string]any{"email": "petr@example.cz", "role": "read", "sections": []string{"invoices"}})
	invitation := "https://billing.example/invitations/" + invited.Flash[string]("invitation.token")
	invited.AssertFlash("invitation.url", invitation)
	requestTransfer(t, client, "novy@example.cz")
	transferPrefix := "https://billing.example/public/ownership-transfers/"
	emails.AssertSent(func(_ mails.OwnershipRequest, email *mail.Email) bool {
		return strings.Contains(email.Text, transferPrefix)
	})
	emails.AssertSent(func(_ mails.OwnershipOffer, email *mail.Email) bool {
		return strings.Contains(email.Text, transferPrefix)
	})
	emails.AssertSent(func(_ mails.Invitation, email *mail.Email) bool { return strings.Contains(email.Text, invitation) })
}

func TestDocumentsAreAttachedWhenCustomersCannotOpenLinks(t *testing.T) {
	for _, tc := range []struct{ country, currency, language, phrase string }{
		{"CZ", "CZK", "cs", "PDF v příloze"},
		{"DE", "EUR", "de", "PDF im Anhang"},
		{"US", "USD", "en", "PDF attached"},
		{"US", "USD", "sk", "PDF v prílohe"},
	} {
		t.Run(tc.country+"/"+tc.language, func(t *testing.T) {
			client, account := ownerClient(t, servedAt("http://umbrel.local:8424"))
			companyIn(t, client, account, tc.country)
			emails := mailtest.New(client)
			httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 fake"))
			client.TravelTo(day(t, "2026-11-05"))
			buyer := emailedCustomer(t, client)
			document := map[string]any{"currency": tc.currency, "language": tc.language, "lines": []any{line("Design", "1", "100", "0")}}
			inv := issue(t, client, invoiceForm(buyer.ID, document))
			quote := offer(t, client, estimateForm(buyer.ID, document))

			draft := emailDraftOf(client, "/invoices/"+itoa(inv.ID))
			if draft.LinksWork {
				t.Error("the draft promises a working link")
			}
			draft.AttachPdf = false
			client.Get("/settings/emails/edit").AssertOK().AssertProp("linksWork", false)
			form := draftForm(draft)
			if tc.country == "DE" {
				client.Get("/invoices/" + itoa(inv.ID)).AssertOK()
				assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/emails", form), "DE_PDF_CONSENT")
				client.AssertDatabaseCount("email_messages", 0)
				form["pdf_consent"] = true
			}
			emailInvoice(t, client, inv.ID, form, "EMAIL_SENT")
			client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "attach_pdf": true})
			path := "/estimates/" + itoa(quote.ID)
			submit(t, client, http.MethodPost, path+"/emails", draftForm(emailDraftOf(client, path))).AssertFlash("toast.code", "EMAIL_SENT")

			draft.Body = "Plain note"
			emailInvoice(t, client, inv.ID, draftForm(draft), "EMAIL_SENT")

			sent := sentDocuments(emails)
			if len(sent) != 3 {
				t.Fatalf("sent %d messages", len(sent))
			}
			assertPdfInsteadOfLink(t, sent[0], tc.phrase)
			assertPdfInsteadOfLink(t, sent[1], tc.phrase)
			if sent[2].Text != "Plain note" || len(sent[2].Attachments) != 0 {
				t.Errorf("a message without a link changed: %q, %d attachments", sent[2].Text, len(sent[2].Attachments))
			}
		})
	}
}

func TestAutomaticRemindersAttachThePdfWhenCustomersCannotOpenLinks(t *testing.T) {
	client, _ := ownerClient(t, servedAt("http://192.168.1.20:8424"))
	emails := mailtest.New(client)
	httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 fake"))
	client.TravelTo(day(t, "2026-11-02"))
	saveEmailSettings(t, client, map[string]any{"overdue_reminders": "send", "overdue_reminder_days": 3, "invoice_pdf_attachments": "dont_attach"})
	issue(t, client, invoiceForm(emailedCustomer(t, client).ID, map[string]any{"due": 7}))
	remind(t, client, "2026-11-12")

	sent := sentDocuments(emails)
	if len(sent) != 1 {
		t.Fatalf("sent %d messages", len(sent))
	}
	assertPdfInsteadOfLink(t, sent[0], "PDF v příloze")
}

func TestMCPApprovalShowsThePdfThatReplacesTheLink(t *testing.T) {
	s := newInvoicesAPI(t, servedAt("https://umbrel.local"))
	api := mcpClient(t, s.web, s.account)
	i := s.create(t, map[string]any{"language": models.LanguageEnglish})
	req := map[string]any{"request_id": rand.Text(), "input": map[string]any{
		"invoice_id": i.ID, "to": "buyer@example.com", "subject": "Services", "body": "Your invoice: #link#", "attach_pdf": false,
	}}
	path := "/mcp/approvals/" + itoa(mcpResult(mcpCall(t, api, "send_document_email", req).AssertJSONMissingPath("result.isError")).ApprovalID)
	s.web.Get(path).AssertOK().AssertProp("approval.review.effect.body", "Your invoice: PDF attached").AssertProp("approval.review.effect.attach_pdf", true)
	submit(t, s.web, http.MethodPatch, path, map[string]any{"approve": true}).AssertRedirect(path)
	id := mcpResult(mcpCall(t, api, "send_document_email", req).AssertJSONMissingPath("result.isError")).ID
	s.guest.AssertDatabaseHas("email_messages", db.Values{"id": id, "body": "Your invoice: PDF attached", "attach_pdf": true})
}
