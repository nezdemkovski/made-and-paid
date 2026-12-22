package feature_test

import (
	"crypto/rand"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/jobs"
	"app/mcpscope"
	"app/models"
)

func mcpWrite(t *testing.T, api *laraveltest.Client, name mcpscope.Tool, args map[string]any) *webtest.Response {
	t.Helper()
	return mcpCall(t, api, string(name), map[string]any{"request_id": rand.Text(), "input": args})
}

func mcpResult(res *webtest.Response) actions.MCPResult {
	return res.JSON[struct {
		Result struct {
			Content actions.MCPResult `json:"structuredContent"`
		} `json:"result"`
	}]().Result.Content
}

func mcpConfirmed(t *testing.T, api, web *laraveltest.Client, name mcpscope.Tool, args map[string]any) *webtest.Response {
	t.Helper()
	request := map[string]any{"request_id": rand.Text(), "input": args}
	proposal := mcpCall(t, api, string(name), request)
	id := mcpResult(proposal).ApprovalID
	protected := name == mcpscope.SendDocumentEmail || name == mcpscope.SaveInvoiceTemplate && args["recurring"] == true || name == mcpscope.SetRecurringInvoiceSchedule && args["active"] == true
	if id == 0 {
		if protected && mcpResult(proposal).ID != 0 {
			t.Fatal("write skipped approval")
		}
		return proposal
	}
	if !protected {
		t.Fatalf("%s unexpectedly required approval", name)
	}
	path := "/mcp/approvals/" + itoa(id)
	submit(t, web, http.MethodPatch, path, map[string]any{"approve": true}).AssertRedirect(path)
	return mcpCall(t, api, string(name), request)
}

func TestMCPAdvancePaymentAndTaxDocument(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	becomeVatPayer(t, s.web)
	bank := newBankAccount(s.web, "CZK")
	p := s.create(t, map[string]any{"document_type": models.DocumentTypeProforma, "proforma_followup": models.FollowupNone, "lines": []any{line("Service", "1", "5000", "21")}})
	input := map[string]any{"invoice_id": p.ID, "bank_account_id": bank.ID, "amount": "1210", "paid_on": "2026-11-03"}
	res := mcpConfirmed(t, api, s.web, mcpscope.RecordInvoicePayment, input).AssertJSONMissingPath("result.isError")
	id := mcpResult(res).ID
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": p.ID, "remaining": "4840.00"})
	args := map[string]any{"invoice_id": p.ID, "payment_id": id}
	tax := mcpResult(mcpConfirmed(t, api, s.web, mcpscope.IssuePaymentTaxDocument, args).AssertJSONMissingPath("result.isError"))
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": tax.ID, "total": "1210.00", "vat_total": "210.00"})
	mcpCall(t, api, "get_invoice", map[string]any{"id": p.ID}).AssertJSONPath("result.structuredContent.payments.items.0.id", id).AssertJSONPath("result.structuredContent.payments.items.0.tax_document_id", tax.ID)
	mcpWrite(t, api, mcpscope.IssuePaymentTaxDocument, args).AssertJSONPath("result.isError", true).
		AssertJSONPath("result.content.0.text", "INVOICE_STATE_UNCHANGED")
	s.guest.AssertDatabaseCount("invoices", 2)
	auto := s.create(t, map[string]any{"document_type": models.DocumentTypeProforma, "proforma_followup": models.FollowupTaxDocument, "lines": []any{line("Service", "1", "5000", "21")}})
	input["invoice_id"] = auto.ID
	payment := workspaceResultID(t, mcpWrite(t, api, mcpscope.RecordInvoicePayment, input))
	mcpCall(t, api, "get_invoice", map[string]any{"id": auto.ID}).AssertJSONPath("result.structuredContent.payments.items.0.id", payment).AssertJSONCount("result.structuredContent.payments.items", 1)
	s.guest.AssertDatabaseHas("invoices", db.Values{"document_type": models.DocumentTypeTaxDocument, "proforma_id": auto.ID, "total": "1210.00"})
	s.guest.AssertDatabaseEmpty("email_messages")

	mixed := s.create(t, map[string]any{"document_type": models.DocumentTypeProforma, "proforma_followup": models.FollowupNone,
		"lines": []any{line("Service", "1", "5000", "21"), line("Deduction", "1", "-1210", "0")}})
	input["invoice_id"], input["amount"] = mixed.ID, "4840"
	args = map[string]any{"invoice_id": mixed.ID, "payment_id": workspaceResultID(t, mcpWrite(t, api, mcpscope.RecordInvoicePayment, input))}
	mcpWrite(t, api, mcpscope.IssuePaymentTaxDocument, args).AssertJSONPath("result.isError", true).
		AssertJSONPath("result.content.0.text", "TAX_DOCUMENT_MIXED_RATES")
	s.guest.AssertDatabaseMissing("invoices", db.Values{"proforma_id": mixed.ID})
}

func TestMCPDocumentDeliveryAndOutcome(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	i := s.create(t, nil)
	e := offer(t, s.web, estimateForm(s.buyer.ID, nil))
	mcpConfirmed(t, api, s.web, mcpscope.MarkDocumentSent, map[string]any{"invoice_id": i.ID}).AssertJSONPath("result.structuredContent.id", i.ID)
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": i.ID, "status": models.InvoiceSent})
	mcpConfirmed(t, api, s.web, mcpscope.SetEstimateOutcome, map[string]any{"estimate_id": e.ID, "outcome": "order"}).AssertJSONPath("result.structuredContent.id", e.ID)
	s.guest.AssertDatabaseHas("estimates", db.Values{"id": e.ID, "status": models.EstimateOrdered})
	s.guest.AssertDatabaseCount("email_messages", 0)
}

func TestMCPEmailApprovalIsPrivateAndOneShot(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	emails := mailtest.New(s.guest)
	i := s.create(t, nil)
	args := map[string]any{"invoice_id": i.ID, "to": "buyer@example.com", "subject": "Services", "body": "Your invoice", "attach_pdf": false}
	req := map[string]any{"request_id": rand.Text(), "input": args}
	call := func() *webtest.Response { return mcpCall(t, api, "send_document_email", req) }
	proposal := mcpResult(call().AssertJSONMissingPath("result.isError"))
	path := "/mcp/approvals/" + itoa(proposal.ApprovalID)
	other, _ := mcpMember(t, s.apiOwner, models.RoleWrite, models.SectionInvoices)
	other.Get(path).AssertNotFound()
	submit(t, other, http.MethodPatch, path, map[string]any{"approve": true}).AssertNotFound()
	s.guest.AssertDatabaseHas("mcp_requests", db.Values{"id": proposal.ApprovalID, "approved": nil})
	s.web.Get(path).AssertOK().AssertInertia("MCPApprovals/Show").AssertProp("approval.review.effect.to", "buyer@example.com")
	call().AssertJSONPath("result.structuredContent.approval_id", proposal.ApprovalID).
		AssertJSONPath("result.structuredContent.pending", true).AssertJSONPath("result.structuredContent.request_id", req["request_id"])
	s.guest.AssertDatabaseCount("email_messages", 0)
	submit(t, s.web, http.MethodPatch, path, map[string]any{}).AssertInvalid("approve")
	s.guest.AssertDatabaseHas("mcp_requests", db.Values{"id": proposal.ApprovalID, "approved": nil})
	submit(t, s.web, http.MethodPatch, path, map[string]any{"approve": true}).AssertRedirect(path)
	s.web.Get(path).AssertOK().AssertProp("approval.executed", false)
	args["to"] = "different@example.com"
	call().AssertJSONPath("result.content.0.text", "REQUEST_CONFLICT. Use a new request_id for a different operation.")
	args["to"] = "buyer@example.com"
	id := mcpResult(call().AssertJSONMissingPath("result.isError")).ID
	call().AssertJSONPath("result.structuredContent.id", id)
	s.web.Get(path).AssertOK().AssertProp("approval.executed", true)
	s.guest.AssertDatabaseCount("email_messages", 1)
	s.guest.AssertDatabaseHas("email_messages", db.Values{"id": id, "status": models.EmailScheduled})
	if len(sentDocuments(emails)) != 0 {
		t.Fatal("mail sent before scheduled delivery")
	}
	s.guest.Attempt(jobs.DeliverScheduledEmails{}).AssertSucceeded()
	if len(sentDocuments(emails)) != 1 {
		t.Fatal("expected one scheduled delivery")
	}
	call().AssertJSONPath("result.structuredContent.id", id)
	s.guest.AssertDatabaseCount("email_messages", 1)
}

func TestMCPApprovalCoversTheEstimateAttachmentsShownToTheUser(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	e := offer(t, s.web, estimateForm(s.buyer.ID, nil))
	files := "/estimates/" + itoa(e.ID) + "/attachments"
	attach(s.web, files, "terms.pdf", pdf).AssertRedirect("/estimates/" + itoa(e.ID))
	req := map[string]any{"request_id": rand.Text(), "input": map[string]any{
		"estimate_id": e.ID, "to": "buyer@example.com", "subject": "Estimate", "body": "Your estimate", "attach_pdf": true,
	}}
	call := func() *webtest.Response { return mcpCall(t, api, "send_document_email", req) }
	path := "/mcp/approvals/" + itoa(mcpResult(call().AssertJSONMissingPath("result.isError")).ApprovalID)
	s.web.Get(path).AssertOK().AssertProp("approval.review.effect.attachments.0.name", "terms.pdf")
	submit(t, s.web, http.MethodPatch, path, map[string]any{"approve": true}).AssertRedirect(path)

	attach(s.web, files, "internal.pdf", pdf).AssertRedirect("/estimates/" + itoa(e.ID))
	call().AssertJSONPath("result.content.0.text", "APPROVAL_EXPIRED")
	s.guest.AssertDatabaseCount("email_messages", 0)
}

func TestMCPApprovalRefusesDeniedExpiredOrChangedDocuments(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		approve, change, expire bool
		expected                string
	}{
		{name: "denied", expected: "APPROVAL_DENIED. Stop this operation and dependent steps."},
		{name: "changed", approve: true, change: true, expected: "APPROVAL_EXPIRED"},
		{name: "expired", approve: true, expire: true, expected: "APPROVAL_EXPIRED"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newInvoicesAPI(t)
			api := mcpClient(t, s.web, s.account)
			i := s.create(t, nil)
			req := map[string]any{"request_id": rand.Text(), "input": map[string]any{"invoice_id": i.ID, "to": "buyer@example.com", "subject": "Services", "body": "Your invoice", "attach_pdf": false}}
			call := func() *webtest.Response { return mcpCall(t, api, "send_document_email", req) }
			path := "/mcp/approvals/" + itoa(mcpResult(call()).ApprovalID)
			submit(t, s.web, http.MethodPatch, path, map[string]any{"approve": tc.approve}).AssertRedirect(path)
			if tc.change {
				s.api.PatchJSON(s.on(i.ID, ""), map[string]any{"note": "Changed"}).AssertOK()
			}
			if tc.expire {
				s.guest.Travel(11 * time.Minute)
			}
			call().AssertJSONPath("result.content.0.text", tc.expected)
			s.guest.AssertDatabaseCount("email_messages", 0)
			s.guest.AssertDatabaseHas("invoices", db.Values{"id": i.ID, "status": models.InvoiceOpen})
		})
	}
}

func TestMCPApprovalBecomesPrivateWhenAccessIsRevoked(t *testing.T) {
	s := newInvoicesAPI(t)
	i := s.create(t, nil)
	web, api := mcpMember(t, s.apiOwner, models.RoleWrite, models.SectionInvoices)
	req := map[string]any{"request_id": rand.Text(), "input": map[string]any{"invoice_id": i.ID, "to": "buyer@example.com", "subject": "Services", "body": "Your invoice", "attach_pdf": false}}
	call := func() *webtest.Response { return mcpCall(t, api, "send_document_email", req) }
	path := "/mcp/approvals/" + itoa(mcpResult(call()).ApprovalID)
	web.Get(path).AssertOK()
	if _, err := db.Table("memberships").WhereEq("account_id", s.account.ID).WhereEq("role", models.RoleWrite).Update(s.guest.Context(), db.Values{"sections": `["expenses"]`}); err != nil {
		t.Fatal(err)
	}
	web.Get(path).AssertNotFound()
	submit(t, web, http.MethodPatch, path, map[string]any{"approve": true}).AssertNotFound()
	call().AssertJSONPath("error.code", -32602)
	s.guest.AssertDatabaseEmpty("email_messages")
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": i.ID, "status": models.InvoiceOpen})
}
