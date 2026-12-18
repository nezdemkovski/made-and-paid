package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/mailtest"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/listeners"
	"app/mails"
	"app/models"
)

func TestReplayRecurringMailAfterCancellation(t *testing.T) {
	for _, window := range []string{"immediate", "scheduled"} {
		t.Run(window, func(t *testing.T) {
			c, _ := ownerClient(t)
			queued := queuetest.New(c)
			emails := mailtest.New(c)
			c.TravelTo(day(t, "2026-12-03"))
			saveEmailSettings(t, c, map[string]any{"scheduled_emails_enabled": window == "scheduled", "send_emails_since": "08:00", "send_emails_until": "18:00"})
			buyer := emailedCustomer(t, c)
			saveGenerator(t, c, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-04", "send_email": true}))
			c.TravelTo(moment(t, "2026-12-04T22:10:00Z"))
			c.Command("invoices:issue-recurring").AssertSuccessful()
			queued.AssertPushedTimes[listeners.EmailRecurringInvoice](1)
			job := queued.Pushed[listeners.EmailRecurringInvoice]()[0].Job
			onInvoice(t, c, "POST", job.InvoiceID, "/cancellation", nil).AssertFlash("toast.code", "INVOICE_CANCELLED")
			for n := 1; n <= 2; n++ {
				c.Attempt(job, queuetest.Number(n)).AssertSucceeded()
			}
			deliverScheduled(c, moment(t, "2026-12-05T07:05:00Z")).AssertSucceeded()
			emails.AssertNothingSent()
			c.AssertDatabaseMissing("email_messages", db.Values{"invoice_id": job.InvoiceID, "status": "sent"})
			invoicePage(c, job.InvoiceID).AssertProp("invoice.status", "cancelled")
		})
	}
}

func TestReplayReminderSweepReportsPreparationFailure(t *testing.T) {
	for _, kind := range []string{"due_date_reminders", "overdue_reminders"} {
		t.Run(kind, func(t *testing.T) {
			c, _ := ownerClient(t)
			emails := mailtest.New(c)
			c.TravelTo(day(t, "2026-12-03"))
			saveEmailSettings(t, c, map[string]any{kind: "send"})
			buyer := emailedCustomer(t, c)
			form := invoiceForm(buyer.ID, map[string]any{"due": 7})
			if kind == "due_date_reminders" {
				form["issued_on"] = "2026-11-29"
			}
			inv := issue(t, c, form)
			onInvoice(t, c, "POST", inv.ID, "/sent", nil)
			change := func(address string) {
				t.Helper()
				if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(c.Context(), db.Values{"email": address}); err != nil {
					t.Fatal(err)
				}
			}
			change("invalid")
			c.Command("emails:send-reminders").AssertFailed()
			emails.AssertNothingSent()
			c.AssertDatabaseMissing("email_messages", db.Values{"invoice_id": inv.ID})
			change("repaired@example.com")
			for range 2 {
				c.Command("emails:send-reminders").AssertSuccessful()
			}
			emails.AssertSentTimes[mails.Document](1)
			c.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "sent", "to": "repaired@example.com"})
		})
	}
}

func TestReplayOverlappingReminderSweeps(t *testing.T) {
	for _, kind := range []string{"due_date_reminders", "overdue_reminders"} {
		t.Run(kind, func(t *testing.T) {
			c, u := committedClient(t)
			a := memberOf(c, u, models.RoleOwner, "Reminders")
			removeCommittedRow(t, c, "accounts", a.ID)
			o := c.ActingAs(&u)
			emails := mailtest.New(c)
			c.TravelTo(day(t, "2026-12-03"))
			saveEmailSettings(t, o, map[string]any{kind: "send"})
			buyer := emailedCustomer(t, o)
			form := invoiceForm(buyer.ID, map[string]any{"due": 7})
			if kind == "due_date_reminders" {
				form["issued_on"] = "2026-11-29"
			}
			inv := issue(t, o, form)
			onInvoice(t, o, "POST", inv.ID, "/sent", nil)
			sweep := func(want int) {
				t.Helper()
				ctx := c.Context()
				today := models.Today(ctx)
				var first, second error
				var n, m int
				contendForRow(t, c, "invoices", inv.ID, func() { n, first = actions.SendReminders(ctx, a.ID, today) }, func() { m, second = actions.SendReminders(ctx, a.ID, today) })
				if first != nil || second != nil {
					t.Fatalf("sweeps failed: %v, %v", first, second)
				}
				if n+m != 1 {
					t.Fatalf("sweeps counted %d + %d reminders, want 1", n, m)
				}
				emails.AssertSentTimes[mails.Document](want)
				c.AssertDatabaseCount("email_messages", want)
			}
			sweep(1)
			if kind == "overdue_reminders" {
				saveEmailSettings(t, o, map[string]any{kind: "send", "repeated_reminders": true})
				c.TravelTo(day(t, "2026-12-10"))
				sweep(2)
			}
		})
	}
}

func TestReplayExportAfterRendererFault(t *testing.T) {
	for _, format := range []string{"pdf", "zip"} {
		for _, reason := range []string{"offline", "overloaded"} {
			for _, stage := range []string{"first", "second", "merge"} {
				if stage == "merge" && format == "zip" {
					continue
				}
				t.Run(format+"/"+reason+"/"+stage, func(t *testing.T) {
					checkRendererRecovery(t, format, reason, stage)
				})
			}
		}
	}
}

func checkRendererRecovery(t *testing.T, format, reason, stage string) {
	t.Helper()
	c, _ := exportsOwner(t)
	_, invoices := twoExportedInvoices(t, c)
	queued := queuetest.New(c)
	page := httpclienttest.Text("%PDF-1.7 one")
	merged := httpclienttest.Text("%PDF-1.7 both")
	fail := httpclienttest.FailedConnection()
	if reason == "overloaded" {
		fail = httpclienttest.Status(503)
	}
	pages := []httpclienttest.Answer{page, page}
	merges := []httpclienttest.Answer{merged}
	switch stage {
	case "first":
		pages = append([]httpclienttest.Answer{fail}, pages...)
	case "second":
		pages = append([]httpclienttest.Answer{page, fail}, pages...)
	case "merge":
		pages = append(pages, page, page)
		merges = append([]httpclienttest.Answer{fail}, merges...)
	}
	renderer := httpclienttest.New(c).Respond(gotenbergConvert, httpclienttest.NewSequence(pages...)).Respond(gotenbergMerge, httpclienttest.NewSequence(merges...)).PreventStrayRequests()
	e := requestedExport(t, c, map[string]any{"kind": "invoices", "format": format, "ids": idsOf(invoices), "lock_exported": true})
	job := queuedExportJob(t, queued, e.ID)
	failure := c.Attempt(job).AssertFailed()
	c.AssertDatabaseHas("exports", db.Values{"id": e.ID, "file_id": nil, "status": "pending"})
	for _, i := range invoices {
		c.AssertDatabaseHas("invoices", db.Values{"id": i.ID, "locked_at": nil})
	}
	c.Attempt(job, queuetest.Number(2)).AssertSucceeded()
	id := exportFileID(t, c, e.ID)
	c.Attempt(job, queuetest.Number(3)).AssertSucceeded()
	if err := job.Failed(c.Context(), failure.Err); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("exports", db.Values{"id": e.ID, "file_id": id, "status": "ready", "locked": true})
	c.AssertDatabaseCount("files", 1)
	requests := len(pages)
	if format == "pdf" {
		requests += len(merges)
	}
	renderer.AssertSentCount(requests)
	body := downloaded(c, e)
	if format == "pdf" {
		if body != "%PDF-1.7 both" {
			t.Fatal("missing merged PDF")
		}
	} else {
		archive := zipped(t, body)
		for _, inv := range invoices {
			if archive[*inv.Number+".pdf"] != "%PDF-1.7 one" {
				t.Errorf("missing invoice %s", *inv.Number)
			}
		}
	}
}
