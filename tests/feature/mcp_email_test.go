package feature_test

import (
	"bytes"
	"crypto/rand"
	"io/fs"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"

	"app/database/factories"
	"app/database/migrations"
	"app/jobs"
	"app/mcpoauth"
	"app/mcpoauth/clients"
	"app/mcpscope"
	"app/models"
	"app/services"
)

func TestMCPEmailDeliversOnlyTheApprovedInvoiceAndFiles(t *testing.T) {
	for _, change := range []string{"unchanged", "sender changed before execution", "reply address changed", "view before execution", "view after queueing", "revoke", "client removed", "client restricted", "remove scope", "disable MCP", "new file", "replaced file", "invoice changed", "contact changed after queueing", "file replaced before execution", "contact changed before execution"} {
		t.Run(change, func(t *testing.T) {
			c, a := ownerClient(t, laraveltest.FakeDisk())
			buyer := germanCompany(t, c, a)
			auth := startMCPAuthorizationFor(t, apiOwner{web: c, guest: c.NewBrowser(), account: a})
			auth.params.Set("scope", strings.Join(mcpscope.All(), " "))
			pair := auth.token(auth.exchange(t)).AssertOK().JSON[delegatedPair]()
			api := auth.guest.WithToken(pair.Access)
			emails := mailtest.New(c)
			i := issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "DE-111", "lines": []any{line("Design", "1", "180", "0")}}))
			page := "/invoices/" + itoa(i.ID)
			attach(c, page+"/attachments", "terms.pdf", pdf).AssertRedirect(page)
			if change == "contact changed before execution" || change == "contact changed after queueing" {
				if _, err := db.Exec(c.Context(), "update invoices set client = client - 'email' where id = ?", i.ID); err != nil {
					t.Fatal(err)
				}
			}
			req := map[string]any{"request_id": rand.Text(), "input": map[string]any{"invoice_id": i.ID, "to": "buyer@example.com", "subject": "Services", "body": "Your invoice", "attach_pdf": true, "attachment_format": "xrechnung"}}
			proposal := mcpResult(mcpCall(t, api, "send_document_email", req).AssertJSONMissingPath("result.isError"))
			path := "/mcp/approvals/" + itoa(proposal.ApprovalID)
			c.Get(path).AssertOK().AssertProp("approval.review.effect.attachments.0.name", "terms.pdf")
			submit(t, c, http.MethodPatch, path, map[string]any{"approve": true}).AssertRedirect(path)
			replace := func() {
				t.Helper()
				file, err := db.Table("files").WhereEq("invoice_id", i.ID).Value[string](c.Context(), "path")
				if err != nil {
					t.Fatal(err)
				}
				if err := storage.Put(c.Context(), file, bytes.Repeat([]byte("X"), len(pdf))); err != nil {
					t.Fatal(err)
				}
			}
			changeEmail := func() {
				t.Helper()
				if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(c.Context(), db.Values{"email": "new@example.com"}); err != nil {
					t.Fatal(err)
				}
			}
			switch change {
			case "sender changed before execution":
				saveEmailSettings(t, c, map[string]any{"sender_name": "Other sender"})
			case "view before execution":
				publicInvoice(stranger(c), tokenOf(t, c, i.ID))
			case "file replaced before execution":
				replace()
			case "contact changed before execution":
				changeEmail()
			}
			result := mcpCall(t, api, "send_document_email", req)
			if change == "sender changed before execution" || change == "file replaced before execution" || change == "contact changed before execution" {
				result.AssertJSONPath("result.content.0.text", "APPROVAL_EXPIRED")
				c.AssertDatabaseCount("email_messages", 0)
				emails.AssertNothingSent()
				return
			}
			id := mcpResult(result.AssertJSONMissingPath("result.isError")).ID
			c.AssertDatabaseHas("email_messages", db.Values{"id": id, "status": models.EmailScheduled})
			switch change {
			case "reply address changed":
				saveEmailSettings(t, c, map[string]any{"reply_to": "other@example.com"})
			case "view after queueing":
				publicInvoice(stranger(c), tokenOf(t, c, i.ID))
			case "revoke":
				revoke := url.Values{"client_id": {mcpoauth.ClientID}, "token": {pair.Access}}
				auth.guest.PostBody("/mcp/revoke", "application/x-www-form-urlencoded", []byte(revoke.Encode())).AssertOK()
				c.Get(path).AssertNotFound()
			case "client removed", "client restricted":
				id := mcpoauth.ClientID
				if change == "client removed" {
					id = "other"
				}
				registry, err := clients.Parse("[" + strings.Replace(readerClient, "reader", id, 1) + "]")
				if err != nil {
					t.Fatal(err)
				}
				svc := services.From(c.Context())
				original := svc.MCPClients
				svc.MCPClients = registry
				t.Cleanup(func() { svc.MCPClients = original })
			case "remove scope":
				if _, err := db.Exec(c.Context(), "update mcp_grant_companies set scopes = scopes - ?::text", mcpscope.Required(mcpscope.SendDocumentEmail)); err != nil {
					t.Fatal(err)
				}
			case "disable MCP":
				if _, err := db.Table("accounts").WhereEq("id", a.ID).Update(c.Context(), db.Values{"mcp_disabled": true}); err != nil {
					t.Fatal(err)
				}
			case "new file":
				attach(c, page+"/attachments", "internal.pdf", pdf).AssertRedirect(page)
			case "replaced file":
				replace()
			case "contact changed after queueing":
				changeEmail()
			case "invoice changed":
				if _, err := db.Table("invoices").WhereEq("id", i.ID).Update(c.Context(), db.Values{"order_number": "DE-222"}); err != nil {
					t.Fatal(err)
				}
			}
			c.Attempt(jobs.DeliverScheduledEmails{}).AssertSucceeded()
			if change != "unchanged" && change != "view after queueing" && change != "view before execution" {
				emails.AssertNothingSent()
				c.AssertDatabaseHas("email_messages", db.Values{"id": id, "status": models.EmailCancelled, "attempts": 0})
				return
			}
			sent := sentDocuments(emails)
			if len(sent) != 1 || len(sent[0].Attachments) != 2 {
				t.Fatal("expected one email containing the approved XML and terms")
			}
			xml, err := sent[0].Attachments[0].Read(c.Context())
			if err != nil || !bytes.Contains(xml, []byte("DE-111")) {
				t.Fatalf("missing approved order number: %v", err)
			}
			terms, err := sent[0].Attachments[1].Read(c.Context())
			if err != nil || !bytes.Equal(terms, pdf) {
				t.Fatalf("unexpected terms: %v", err)
			}
			c.AssertDatabaseHas("email_messages", db.Values{"id": id, "status": models.EmailSent, "attempts": 1})
		})
	}
}

func TestApprovedEmailRetryChecksTheOriginalCompanyAfterAnAccountSwitch(t *testing.T) {
	for _, tc := range []struct {
		name   string
		active models.Role
		revoke db.Values
	}{
		{"read only in the active company", models.RoleRead, nil},
		{"lost write access in the original company", models.RoleOwner, db.Values{"role": models.RoleRead}},
		{"lost invoice access in the original company", models.RoleOwner, db.Values{"sections": db.NewJSON([]models.Section{models.SectionExpenses})}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := newAPIOwner(t, laraveltest.FakeDisk())
			c := o.web
			buyer := germanCompany(t, c, o.account)
			emails := mailtest.New(c)
			httpclienttest.New(c).PreventStrayRequests()
			inv := issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "DE-111", "lines": []any{line("Design", "1", "180", "0")}}))
			page := "/invoices/" + itoa(inv.ID)
			attach(c, page+"/attachments", "terms.pdf", pdf).AssertRedirect(page)
			user := c.Create(factories.User)
			member := c.Create(factories.Invitation.For(&o.account).State(factories.Member(user, models.RoleWrite)))
			writer := c.NewBrowser().ActingAs(&user)
			api := mcpClient(t, writer, o.account)
			id := mcpResult(mcpConfirmed(t, api, writer, mcpscope.SendDocumentEmail, map[string]any{
				"invoice_id": inv.ID, "to": "buyer@example.org", "subject": "Services", "body": "Attached", "attach_pdf": true, "attachment_format": "xrechnung",
			}).AssertJSONMissingPath("result.isError")).ID
			ctx := c.Context()
			path, err := db.Table("files").WhereEq("invoice_id", inv.ID).Value[string](ctx, "path")
			if err != nil {
				t.Fatal(err)
			}
			if err := storage.Delete(ctx, path); err != nil {
				t.Fatal(err)
			}
			job := jobs.DeliverScheduledEmail{AccountID: o.account.ID, MessageID: id}
			c.Attempt(job).AssertFailedWith(fs.ErrNotExist)
			c.AssertDatabaseHas("email_messages", db.Values{"id": id, "status": models.EmailScheduled, "attempts": 0})
			emails.AssertNothingSent()
			if err := storage.Put(ctx, path, pdf); err != nil {
				t.Fatal(err)
			}

			other := memberOf(c, user, tc.active, "Other company")
			submit(t, writer.From("/settings/accounts"), http.MethodPut, "/settings/current-account", map[string]any{"account_id": other.ID}).AssertProp("account.id", other.ID)
			if tc.revoke != nil {
				if _, err := db.Table("memberships").WhereEq("id", member.ID).Update(ctx, tc.revoke); err != nil {
					t.Fatal(err)
				}
			}
			c.Attempt(job, queuetest.Number(2)).AssertSucceeded()
			c.Attempt(jobs.DeliverScheduledEmails{}).AssertSucceeded()
			c.AssertDatabaseCount("email_messages", 1)
			if tc.revoke != nil {
				c.AssertDatabaseHas("email_messages", db.Values{"id": id, "account_id": o.account.ID, "status": models.EmailCancelled, "attempts": 0})
				emails.AssertNothingSent()
				return
			}
			c.AssertDatabaseHas("email_messages", db.Values{"id": id, "account_id": o.account.ID, "status": models.EmailSent, "attempts": 1})
			if sent := sentDocuments(emails); len(sent) != 1 || !sent[0].HasTo("buyer@example.org") || len(sent[0].Attachments) != 2 {
				t.Fatal("expected one approved delivery with the invoice and terms")
			}
		})
	}
}

func TestMCPApprovedPDFsRenderOnceAtDelivery(t *testing.T) {
	for _, kind := range []string{"estimate", "invoice", "zugferd"} {
		t.Run(kind, func(t *testing.T) {
			c, a := ownerClient(t)
			args := map[string]any{"to": "buyer@example.com", "subject": "Services", "body": "Attached", "attach_pdf": true}
			switch kind {
			case "estimate":
				args["estimate_id"] = offer(t, c, estimateForm(emailedCustomer(t, c).ID, nil)).ID
			case "invoice":
				args["invoice_id"] = issue(t, c, invoiceForm(emailedCustomer(t, c).ID, nil)).ID
			case "zugferd":
				buyer := germanCompany(t, c, a)
				args["invoice_id"] = issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "DE-111", "lines": []any{line("Design", "1", "180", "0")}})).ID
				args["attachment_format"] = "zugferd"
			}
			api := mcpClient(t, c, a)
			emails := mailtest.New(c)
			httpclienttest.New(c).Respond(gotenbergConvert, httpclienttest.NewSequence(httpclienttest.Text("%PDF-approved").WithHeader("Gotenberg-Remediation-Residual", "0"))).PreventStrayRequests()
			id := mcpResult(mcpConfirmed(t, api, c, mcpscope.SendDocumentEmail, args).AssertJSONMissingPath("result.isError")).ID
			c.Attempt(jobs.DeliverScheduledEmails{}).AssertSucceeded()
			c.AssertDatabaseHas("email_messages", db.Values{"id": id, "status": models.EmailSent, "attempts": 1})
			sent := sentDocuments(emails)
			if len(sent) != 1 || len(sent[0].Attachments) != 1 {
				t.Fatal("expected one approved PDF")
			}
			pdf, err := sent[0].Attachments[0].Read(c.Context())
			if err != nil || string(pdf) != "%PDF-approved" {
				t.Fatalf("unexpected PDF %q: %v", pdf, err)
			}
		})
	}
}

func TestAScheduledManualEmailWithoutASenderMembershipIsCancelled(t *testing.T) {
	client, account := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(time.Date(2026, 12, 3, 22, 10, 0, 0, time.UTC))
	saveEmailSettings(t, client, map[string]any{"scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "18:00"})
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	writer := joined(client.NewBrowser(), account, models.RoleWrite)
	emailInvoice(t, writer, inv.ID, draftForm(emailDraftOf(writer, "/invoices/"+itoa(inv.ID))), "EMAIL_SCHEDULED")
	if _, err := db.Table("email_messages").WhereEq("invoice_id", inv.ID).Update(client.Context(), db.Values{"sender_membership_id": nil}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("memberships").WhereEq("account_id", account.ID).WhereEq("role", models.RoleWrite).Update(client.Context(), db.Values{"role": models.RoleRead}); err != nil {
		t.Fatal(err)
	}
	deliverScheduled(client, time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)).AssertSucceeded()
	emails.AssertNothingSent()
	client.AssertDatabaseHas("email_messages", db.Values{"invoice_id": inv.ID, "status": "cancelled", "attempts": 0})
}

func TestEmailMigrationIdentifiesOnlyLegacyPDFs(t *testing.T) {
	client, _ := ownerClient(t)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "create temporary table email_messages(id int, attach_pdf boolean, attachment_format text) on commit drop"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "insert into email_messages values(1,true,''),(2,false,''),(3,true,'xrechnung')"); err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(migrations.All, func(m db.Migration) bool { return m.Name == "2026_12_24_000031_approved_email_content" })
	if err := migrations.All[i].Run(ctx); err != nil {
		t.Fatal(err)
	}
	for id, format := range map[int]string{1: "pdf", 2: "", 3: "xrechnung"} {
		client.AssertDatabaseHas("email_messages", db.Values{"id": id, "attachment_format": format, "approved_content_hash": ""})
	}
}
