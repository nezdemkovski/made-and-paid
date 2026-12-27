package feature_test

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/actions"
	"app/jobs"
	"app/lang"
	"app/listeners"
	"app/models"
	"app/support/smtp/smtptest"
)

func TestInvoiceEmailOmitsUncheckedAttachmentsUnlessReplacingALink(t *testing.T) {
	for _, tc := range []struct {
		name, address, subject, body string
		mode                         models.PdfAttachmentMode
		required                     bool
	}{
		{"public link", "https://billing.example", "Invoice", "#link#", models.PdfAttachmentsAttach, false},
		{"no link", "http://umbrel.local", "Invoice", "Thank you", models.PdfAttachmentsAttach, false},
		{"link in body", "http://umbrel.local", "Invoice", "#link#", models.PdfAttachmentsAttach, true},
		{"link in subject", "http://umbrel.local", "Invoice #link#", "Thank you", models.PdfAttachmentsAttach, true},
		{"link with default attachments disabled", "http://umbrel.local", "Invoice", "#link#", models.PdfAttachmentsDisabled, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, account := ownerClient(t, servedAt(tc.address))
			buyer := germanCompany(t, client, account)
			saveEmailSettings(t, client, map[string]any{"invoice_pdf_attachments": tc.mode})
			if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"invoice_email_format": "xrechnung"}); err != nil {
				t.Fatal(err)
			}
			inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "ABC-123", "lines": []any{line("Design", "1", "180", "0")}}))
			draft := client.Get("/invoices/" + itoa(inv.ID)).ReloadOnly("emailDraft")
			if tc.mode == models.PdfAttachmentsDisabled {
				draft.AssertProp("emailDraft.link_attachment_format", "xrechnung").AssertProp("emailDraft.attach_pdf", false)
				if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"invoice_email_format": "pdf"}); err != nil {
					t.Fatal(err)
				}
			} else {
				draft.AssertProp("emailDraft.attachment_format", "xrechnung").AssertProp("emailDraft.attach_pdf", true)
			}
			form := draft.Prop[map[string]any]("emailDraft")
			form["cc"] = nil
			form["subject"], form["body"] = tc.subject, tc.body
			form["attach_pdf"] = false
			emails := mailtest.New(client)
			emailInvoice(t, client, inv.ID, form, "EMAIL_SENT")
			sent := sentDocuments(emails)
			if len(sent) != 1 {
				t.Fatalf("sent %d messages", len(sent))
			}
			files := sent[0].Attachments
			if tc.required {
				if len(files) != 1 || !strings.HasSuffix(files[0].Name(), "-xrechnung.xml") {
					t.Fatal("expected XRechnung in place of the unavailable link")
				}
			} else if len(files) != 0 {
				t.Fatalf("unchecked attachment %q was sent", files[0].Name())
			}
		})
	}
}

func TestInvoiceEmailKeepsTheChosenFormatThroughScheduling(t *testing.T) {
	client, buyer := germanSeller(t)
	emails := mailtest.New(client)
	client.TravelTo(time.Date(2026, 12, 3, 22, 10, 0, 0, time.UTC))
	saveEmailSettings(t, client, map[string]any{"scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "18:00"})
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "991-12345-67", "lines": []any{line("Design", "1", "180", "0")}}))
	path := "/invoices/" + itoa(inv.ID)
	form := draftForm(emailDraftOf(client, path))
	form["attach_pdf"] = true
	form["attachment_format"] = "xrechnung"
	emailInvoice(t, client, inv.ID, form, "EMAIL_SCHEDULED")
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "attachment_format": "xrechnung"})
	scheduled := client.Get("/scheduled-emails").AssertOK().Prop[[]emailView]("emails")
	submit(t, client, http.MethodPost, "/scheduled-emails/"+itoa(scheduled[0].ID)+"/delivery", nil).AssertFlash("toast.code", "EMAIL_SENT")
	sent := sentDocuments(emails)
	if len(sent) != 1 || len(sent[0].Attachments) != 1 {
		t.Fatal("missing scheduled XRechnung")
	}
	file := sent[0].Attachments[0]
	data, err := file.Read(client.Context())
	if err != nil || !strings.HasSuffix(file.Name(), "-xrechnung.xml") || file.ContentType() != "application/xml; charset=utf-8" || !strings.Contains(string(data), "<cbc:BuyerReference>991-12345-67</cbc:BuyerReference>") {
		t.Fatalf("file %s %s %v", file.Name(), file.ContentType(), err)
	}
	client.AssertDatabaseHas("document_archive", db.Values{"invoice_id": inv.ID, "message_id": scheduled[0].ID, "kind": "prepared", "payload": data, "filename": file.Name(), "content_type": file.ContentType()})
	client.AssertDatabaseHas("document_archive", db.Values{"invoice_id": inv.ID, "message_id": scheduled[0].ID, "kind": "sent"})
	client.TravelTo(time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC))
	httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF-hybrid").WithHeader("Gotenberg-Remediation-Residual", "0")).PreventStrayRequests()
	form["attachment_format"] = "zugferd"
	emailInvoice(t, client, inv.ID, form, "EMAIL_SENT")
	file = sentDocuments(emails)[1].Attachments[0]
	data, err = file.Read(client.Context())
	if err != nil || !strings.HasSuffix(file.Name(), ".pdf") || file.ContentType() != "application/pdf" || string(data) != "%PDF-hybrid" {
		t.Fatalf("file %s %s %v", file.Name(), file.ContentType(), err)
	}
}

func TestGermanEmailRejectsMissingReferenceBeforeQueueingAndNeverFallsBackToPDF(t *testing.T) {
	client, buyer := germanSeller(t)
	emails := mailtest.New(client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Design", "1", "180", "0")}}))
	form := draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID)))
	form["attach_pdf"] = true
	form["attachment_format"] = "xrechnung"
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/emails", form), "DOCUMENT_BUYER_REFERENCE_REQUIRED")
	client.AssertDatabaseCount("email_messages", 0)
	form["attachment_format"] = "zugferd"
	httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF-bad").WithHeader("Gotenberg-Remediation-Residual", "1")).PreventStrayRequests()
	assertFlashedError(onInvoice(t, client, http.MethodPost, inv.ID, "/emails", form), "EMAIL_FAILED")
	emails.AssertNothingSent()
	client.AssertDatabaseMissing("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "attachment_format": "zugferd", "status": "failed"})
}

func TestGermanEmailRetriesThePreparedRecurringAttachmentWithoutRebuildingIt(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(retriesStart)
	germanCompany(t, client, account)
	saveEmailSettings(t, client, map[string]any{"invoice_pdf_attachments": "attach"})
	stub := smtptest.Start(t, "tajne-heslo")
	client.PasswordConfirmed()
	submit(t, client, http.MethodPut, "/settings/smtp", smtpForm(stub, nil)).AssertRedirect("/settings/emails")
	buyer := addContact(t, client, map[string]any{"name": "Kunde", "country": "DE", "street": "Ring 2", "city": "Berlin", "zip": "10119", "email": "kunde@example.org", "invoice_email_format": "zugferd"})
	queued := queuetest.New(client)
	g := saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-04", "currency": "EUR", "send_email": true, "order_number": "DE-2", "lines": []any{line("Design", "1", "180", "0")}}))
	start := retriesStart.Add(24 * time.Hour)
	client.TravelTo(start)
	client.Command("invoices:issue-recurring").AssertSuccessful()
	inv := issuedFrom(t, client, g.ID)[0]
	client.Get("/invoices/"+itoa(inv.ID)).ReloadOnly("emailDraft").AssertProp("emailDraft.attachment_format", "zugferd")
	stub.Refuse(1)
	httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.NewSequence(httpclienttest.Text("%PDF-original").WithHeader("Gotenberg-Remediation-Residual", "0"))).PreventStrayRequests()
	queued.AssertPushedTimes[listeners.EmailRecurringInvoice](1)
	client.Attempt(queued.Pushed[listeners.EmailRecurringInvoice]()[0].Job).AssertSucceeded()
	client.AssertDatabaseHas("document_archive", db.Values{"invoice_id": inv.ID, "kind": "prepared", "payload": []byte("%PDF-original")})
	client.AssertDatabaseMissing("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "attachment_format": "zugferd", "status": "scheduled"})
	deliverScheduled(client, start.Add(5*time.Minute)).AssertSucceeded()
	queued.AssertPushedTimes[jobs.DeliverScheduledEmail](1)
	retry := queued.Pushed[jobs.DeliverScheduledEmail]()[0].Job
	client.Attempt(retry).AssertSucceeded()
	client.Attempt(retry, queuetest.Number(2)).AssertSucceeded()
	if got := stub.Messages(); len(got) != 1 || !strings.Contains(got[0].Data, "JVBERi1vcmlnaW5hbA==") {
		t.Fatalf("expected one original hybrid PDF, got %d messages", len(got))
	}
	client.AssertDatabaseHas("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
}

func TestGermanEmailCannotUseAnotherIssuersFormat(t *testing.T) {
	for _, tc := range []struct{ country, currency string }{{"CZ", "CZK"}, {"US", "USD"}} {
		t.Run(tc.country, func(t *testing.T) {
			s := newInvoicesAPI(t)
			if tc.country == "US" {
				companyIn(t, s.web, s.account, tc.country)
			}
			emails := mailtest.New(s.guest)
			inv := s.create(t, map[string]any{"currency": tc.currency, "lines": []any{line("Design", "1", "180", "0")}})
			assertAPIError(s.api.PatchJSON(s.path("/contacts/"+itoa(s.buyer.ID)), map[string]any{"invoice_email_format": "xrechnung"}), http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED")
			s.guest.AssertDatabaseHas("contacts", db.Values{"id": s.buyer.ID, "invoice_email_format": nil})
			assertAPIError(s.api.PostJSON(s.on(inv.ID, "/emails"), map[string]any{"attachment_format": "xrechnung"}), http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED")
			emails.AssertNothingSent()
			s.guest.AssertDatabaseCount("email_messages", 0)
		})
	}
}

func TestScheduledEmailStopsWhenTheOriginalSenderLosesWriteAccess(t *testing.T) {
	client, account := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(time.Date(2026, 12, 3, 22, 10, 0, 0, time.UTC))
	saveEmailSettings(t, client, map[string]any{"scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "18:00"})
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	writer := joined(client.NewBrowser(), account, models.RoleWrite)
	emailInvoice(t, writer, inv.ID, draftForm(emailDraftOf(writer, "/invoices/"+itoa(inv.ID))), "EMAIL_SCHEDULED")
	if _, err := db.Table("memberships").WhereEq("account_id", account.ID).WhereEq("role", models.RoleWrite).Update(client.Context(), db.Values{"role": models.RoleRead}); err != nil {
		t.Fatal(err)
	}
	deliverScheduled(client, time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)).AssertSucceeded()
	emails.AssertNothingSent()
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "cancelled", "attempts": 0})
}

func TestGermanEmailHonoursDisabledAutomaticAttachments(t *testing.T) {
	client, buyer := germanSeller(t)
	if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"invoice_email_format": "pdf"}); err != nil {
		t.Fatal(err)
	}
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Design", "1", "180", "0")}}))
	if d := emailDraftOf(client, "/invoices/"+itoa(inv.ID)); !d.LinksWork || d.AttachPdf {
		t.Fatalf("expected link without attachment: %+v", d)
	}
	saveEmailSettings(t, client, map[string]any{"invoice_pdf_attachments": "attach"})
	if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"pdf_attachments": false}); err != nil {
		t.Fatal(err)
	}
	if d := emailDraftOf(client, "/invoices/"+itoa(inv.ID)); d.AttachPdf {
		t.Fatal("the contact declined attachments")
	}
}

func TestGermanEmailRecordsInvalidRecurringAttachment(t *testing.T) {
	client, _ := germanSeller(t)
	client.TravelTo(retriesStart)
	emails := mailtest.New(client)
	saveEmailSettings(t, client, map[string]any{"invoice_pdf_attachments": "attach"})
	buyer := addContact(t, client, map[string]any{"name": "Kunde", "country": "DE", "street": "Ring 2", "city": "Berlin", "zip": "10119", "email": "kunde@example.org", "invoice_email_format": "xrechnung"})
	queued := queuetest.New(client)
	g := saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-04", "currency": "EUR", "send_email": true, "lines": []any{line("Design", "1", "180", "0")}}))
	start := retriesStart.Add(24 * time.Hour)
	client.TravelTo(start)
	client.Command("invoices:issue-recurring").AssertSuccessful()
	inv := issuedFrom(t, client, g.ID)[0]
	client.Get("/invoices/"+itoa(inv.ID)).ReloadOnly("emailDraft").AssertProp("emailDraft.attachment_format", "xrechnung")
	job := queued.Pushed[listeners.EmailRecurringInvoice]()[0].Job
	client.Attempt(job).AssertSucceeded()
	client.Attempt(job, queuetest.Number(2)).AssertSucceeded()
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "failed", "attachment_format": "xrechnung"})
	client.AssertDatabaseCount("email_messages", 1)
	client.AssertDatabaseHas("events", db.Values{"invoice_id": inv.ID, "name": models.EventInvoiceEmailFailed})
	emails.AssertNothingSent()
}

func TestEditedInvoiceCancelsPreparedRetry(t *testing.T) {
	for _, change := range []string{"edit", "payment", "added", "removed", "replaced", "unchanged", "storage restored", "added during outage", "edit during outage"} {
		t.Run(change, func(t *testing.T) {
			c, a := ownerClient(t, laraveltest.FakeDisk())
			c.TravelTo(retriesStart)
			germanCompany(t, c, a)
			stub := smtptest.Start(t, "tajne-heslo")
			c.PasswordConfirmed()
			submit(t, c, http.MethodPut, "/settings/smtp", smtpForm(stub, nil)).AssertRedirect("/settings/emails")
			saveEmailSettings(t, c, map[string]any{"invoice_pdf_attachments": "attach"})
			buyer := addContact(t, c, map[string]any{"name": "Kunde", "country": "DE", "street": "Ring 2", "city": "Berlin", "zip": "10119", "email": "kunde@example.org", "invoice_email_format": "xrechnung"})
			body := invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "DE-111", "lines": []any{line("Design", "1", "180", "0")}})
			inv := issue(t, c, body)
			path := "/invoices/" + itoa(inv.ID)
			outage := change == "storage restored" || change == "added during outage" || change == "edit during outage"
			if change == "removed" || change == "replaced" || change == "unchanged" || outage {
				attach(c, path+"/attachments", "terms.pdf", pdf).AssertRedirect(path)
			}
			var missing string
			if outage {
				missing = c.Find[models.File](attachmentsOf(c, path, "invoice")[0].ID).Path
				if err := storage.Delete(c.Context(), missing); err != nil {
					t.Fatal(err)
				}
			} else {
				stub.Refuse(1)
			}
			if err := actions.EmailIssuedInvoice(c.Context(), a.ID, inv.ID); err != nil {
				t.Fatal(err)
			}
			c.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "attempts": 1, "status": "scheduled"})
			if outage {
				c.AssertDatabaseMissing("document_archive", db.Values{"invoice_id": inv.ID, "kind": "prepared"})
				if err := storage.Put(c.Context(), missing, pdf); err != nil {
					t.Fatal(err)
				}
			} else {
				c.AssertDatabaseHas("document_archive", db.Values{"invoice_id": inv.ID, "kind": "prepared"})
			}
			switch change {
			case "added", "added during outage":
				attach(c, path+"/attachments", "internal.pdf", pdf).AssertRedirect(path)
			case "removed", "replaced":
				file, err := db.Table("files").WhereEq("invoice_id", inv.ID).First[models.File](c.Context())
				if err != nil {
					t.Fatal(err)
				}
				if change == "removed" {
					submit(t, c, http.MethodDelete, path+"/attachments/"+itoa(file.ID), nil).AssertRedirect(path)
				} else if err := storage.Put(c.Context(), file.Path, []byte(strings.Repeat("X", len(pdf)))); err != nil {
					t.Fatal(err)
				}
			case "payment":
				onInvoice(t, c, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-12-03", "amount": "30", "mark_as_paid": false}).AssertValid()
				c.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "paid_amount": 30})
			case "edit", "edit during outage":
				body["order_number"] = "DE-222"
				body["lines"] = []any{line("Design", "1", "360", "0")}
				onInvoice(t, c, http.MethodPut, inv.ID, "", body).AssertValid()
				c.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "order_number": "DE-222", "total": 360})
			}
			deliverScheduled(c, retriesStart.Add(6*time.Minute)).AssertSucceeded()
			if change == "unchanged" || change == "storage restored" {
				if got := stub.Messages(); len(got) != 1 || !strings.Contains(got[0].Data, "terms.pdf") {
					t.Fatal("missing original attachment on retry")
				}
				c.AssertDatabaseHas("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
				return
			}
			if len(stub.Messages()) != 0 {
				t.Fatal("sent a superseded invoice or attachment")
			}
			c.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": models.EmailCancelled, "attempts": 1})
			c.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "sent_at": nil})
			c.AssertDatabaseMissing("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
		})
	}
}

func TestPendingDeliverySurvivesManualAndScheduledInvoicePurge(t *testing.T) {
	c, buyer := germanSeller(t)
	emails := mailtest.New(c)
	inv := issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "DE-221", "lines": []any{line("Design", "1", "180", "0")}}))
	path := "/invoices/" + itoa(inv.ID)
	form := draftForm(emailDraftOf(c, path))
	form["attach_pdf"], form["attachment_format"] = true, "xrechnung"
	restore := rejectDeliveryUpdate(t, c, "email_messages", "status")
	emailInvoice(t, c, inv.ID, form, "EMAIL_SENT")
	restore()
	c.AssertDatabaseHas("document_archive", db.Values{"invoice_id": inv.ID, "kind": "prepared"})
	submit(t, c, http.MethodDelete, path, nil).AssertRedirect("/invoices")
	trash := "/trashed-invoices/" + itoa(inv.ID)
	assertFlashedError(submit(t, c.From("/trashed-invoices"), http.MethodDelete, trash, nil), "EMAIL_IN_PROGRESS")
	c.Travel(121 * 24 * time.Hour)
	c.Attempt(jobs.PurgeTrash{}).AssertSucceeded()
	c.AssertDatabaseHas("invoices", db.Values{"id": inv.ID})
	c.Attempt(jobs.DeliverScheduledEmails{}).AssertSucceeded()
	c.Attempt(jobs.PurgeTrash{}).AssertSucceeded()
	c.AssertDatabaseMissing("invoices", db.Values{"id": inv.ID})
	c.AssertDatabaseHas("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
	if len(sentDocuments(emails)) != 1 {
		t.Fatal("expected one accepted message")
	}
}

func TestAutomaticInvoiceRetryAfterLogoStorageRecovery(t *testing.T) {
	for _, change := range []string{"unchanged", "edited", "registration note", "language", "label"} {
		t.Run(change, func(t *testing.T) {
			base := t.TempDir()
			catalogs := filepath.Join(base, "lang")
			if err := os.CopyFS(catalogs, lang.Files); err != nil {
				t.Fatal(err)
			}
			c, a := ownerClient(t, laraveltest.FakeDisk(), laraveltest.Env(map[string]string{"APP_BASE_PATH": base}))
			buyer := germanCompany(t, c, a)
			if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(c.Context(), db.Values{"pdf_consent": true}); err != nil {
				t.Fatal(err)
			}
			c.TravelTo(retriesStart)
			saveEmailSettings(t, c, map[string]any{"invoice_pdf_attachments": "attach"})
			emails := mailtest.New(c)
			httpclienttest.New(c).Respond(gotenbergConvert, httpclienttest.Text("%PDF-recovered"))
			image := webtest.FakeImage("file", "logo.png", 2, 2).Content
			c.From("/settings/appearance").Upload("/settings/appearance/logo", nil, webtest.File{Field: "file", Name: "logo.png", Content: image}).AssertRedirect("/settings/appearance")
			logo := c.Get("/settings/appearance").Prop[fileRef]("logo")
			path := c.Find[models.File](logo.ID).Path
			body := invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "theme": models.ThemeFlux, "lines": []any{line("Design", "1", "180", "0")}})
			inv := issue(t, c, body)
			ctx := c.Context()
			if err := storage.Put(ctx, path, make([]byte, (actions.AppearanceImageKilobytes<<10)+1)); err != nil {
				t.Fatal(err)
			}
			if err := actions.EmailIssuedInvoice(ctx, a.ID, inv.ID); err != nil {
				t.Fatal(err)
			}
			c.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "attempts": 1, "status": models.EmailScheduled})
			emails.AssertNothingSent()
			if err := storage.Put(ctx, path, image); err != nil {
				t.Fatal(err)
			}
			if change == "edited" {
				body["lines"] = []any{line("Design", "1", "360", "0")}
				onInvoice(t, c, http.MethodPut, inv.ID, "", body).AssertValid()
			}
			if change == "registration note" {
				if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(ctx, db.Values{"registration_note": "New registration note"}); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(htmlOf(c, inv.ID), "New registration note") {
					t.Fatal("missing updated registration note")
				}
			}
			if change == "language" {
				if _, err := db.Table("invoices").WhereEq("id", inv.ID).Update(ctx, db.Values{"language": models.LanguageEnglish}); err != nil {
					t.Fatal(err)
				}
				assertContains(t, htmlOf(c, inv.ID), `<html lang="en">`)
			}
			if change == "label" {
				path := filepath.Join(catalogs, "de.json")
				words, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, bytes.Replace(words, []byte("Zu zahlender Betrag"), []byte("Noch zu zahlen"), 1), 0o644); err != nil {
					t.Fatal(err)
				}
				assertContains(t, htmlOf(c, inv.ID), "Noch zu zahlen")
			}
			deliverScheduled(c, retriesStart.Add(6*time.Minute)).AssertSucceeded()
			if change != "unchanged" {
				emails.AssertNothingSent()
				c.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "attempts": 1, "status": models.EmailCancelled})
				return
			}
			if got := sentDocuments(emails); len(got) != 1 || len(got[0].Attachments) != 1 {
				t.Fatal("expected one recovered invoice PDF")
			}
			c.AssertDatabaseHas("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
		})
	}
}

func TestGermanPDFRetryRechecksContactAfterSMTPRefusal(t *testing.T) {
	for _, tc := range []struct {
		name   string
		update db.Values
	}{
		{"consent revoked", db.Values{"pdf_consent": false}},
		{"federal buyer", db.Values{"federal_recipient": true}},
		{"unrelated update", db.Values{"private_note": "Customer called"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, a := ownerClient(t)
			c.TravelTo(retriesStart)
			buyer := germanCompany(t, c, a)
			stub := smtptest.Start(t, "tajne-heslo")
			c.PasswordConfirmed()
			submit(t, c, http.MethodPut, "/settings/smtp", smtpForm(stub, nil)).AssertRedirect("/settings/emails")
			saveEmailSettings(t, c, map[string]any{"invoice_pdf_attachments": "attach"})
			httpclienttest.New(c).Respond(gotenbergConvert, httpclienttest.Text("%PDF-approved"))
			update := func(values db.Values) {
				t.Helper()
				if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(c.Context(), values); err != nil {
					t.Fatal(err)
				}
			}
			update(db.Values{"pdf_consent": true})
			inv := issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Design", "1", "180", "0")}}))
			stub.Refuse(1)
			if err := actions.EmailIssuedInvoice(c.Context(), a.ID, inv.ID); err != nil {
				t.Fatal(err)
			}
			c.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "attempts": 1, "status": models.EmailScheduled})
			c.AssertDatabaseHas("document_archive", db.Values{"invoice_id": inv.ID, "kind": "prepared"})
			update(tc.update)
			deliverScheduled(c, retriesStart.Add(6*time.Minute)).AssertSucceeded()
			if tc.name == "unrelated update" {
				if len(stub.Messages()) != 1 {
					t.Fatal("expected one accepted retry")
				}
				c.AssertDatabaseHas("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
				return
			}
			if len(stub.Messages()) != 0 {
				t.Fatal("sent a prepared PDF after the delivery basis changed")
			}
			c.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": models.EmailFailed, "attempts": 2})
			c.AssertDatabaseMissing("document_archive", db.Values{"invoice_id": inv.ID, "kind": "sent"})
			c.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "sent_at": nil})
		})
	}
}
