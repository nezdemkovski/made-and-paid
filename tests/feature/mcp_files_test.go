package feature_test

import (
	"encoding/base64"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	"app/models"
)

func TestMCPDocumentFilesOnlyRenderIssuedInvoicesAndEstimates(t *testing.T) {
	o := newAPIInboxOwner(t)
	buyer := asseco(t, o.web)
	inv := issue(t, o.web, invoiceForm(buyer.ID, nil))
	est := offer(t, o.web, estimateForm(buyer.ID, nil))
	draft := issue(t, o.web, map[string]any{"draft": true, "issued_on": "2026-11-02", "lines": []any{}})
	trashed := issue(t, o.web, invoiceForm(buyer.ID, nil))
	submit(t, o.web, http.MethodDelete, "/invoices/"+itoa(trashed.ID), nil).AssertRedirect("/invoices")
	other, _ := strangerWithAccount(o.guest.NewBrowser())
	foreign := issue(t, other, invoiceForm(asseco(t, other).ID, nil))
	_, reader := mcpMember(t, o, models.RoleRead, models.SectionInvoices)
	_, expenses := mcpMember(t, o, models.RoleRead, models.SectionExpenses)
	pdfs := httpclienttest.New(o.guest).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 fake")).PreventStrayRequests()
	for kind, id := range map[string]int64{"invoice": inv.ID, "estimate": est.ID} {
		args := map[string]any{"document_type": kind, "document_id": id}
		mcpCall(t, reader, "get_document_pdf", args).AssertJSONPath("result.structuredContent.mime_type", "application/pdf").AssertJSONPath("result.structuredContent.base64", base64.StdEncoding.EncodeToString([]byte("%PDF-1.7 fake")))
		mcpCall(t, expenses, "get_document_pdf", args).AssertJSONPath("error.code", -32602)
	}
	for _, id := range []int64{draft.ID, trashed.ID, foreign.ID} {
		args := map[string]any{"document_type": "invoice", "document_id": id}
		for _, tool := range []string{"get_document_pdf", "get_document_attachment"} {
			mcpCall(t, reader, tool, args).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "FILE_NOT_FOUND")
		}
	}
	pdfs.AssertSentCount(2)
}

func TestMCPDocumentFilesStayUnderTheirParentAndSection(t *testing.T) {
	o := newAPIInboxOwner(t)
	buyer := asseco(t, o.web)
	inv := issue(t, o.web, invoiceForm(buyer.ID, nil))
	est := offer(t, o.web, estimateForm(buyer.ID, nil))
	exp := record(t, o.web, expenseForm(buyer.ID, nil))
	_, invoices := mcpMember(t, o, models.RoleRead, models.SectionInvoices)
	_, expenses := mcpMember(t, o, models.RoleRead, models.SectionExpenses)
	loose := uploadFile(t, o.web, "/invoices/create", "loose.pdf", pdf)
	for kind, id := range map[string]int64{"invoice": inv.ID, "estimate": est.ID, "expense": exp.ID} {
		reader, denied := invoices, expenses
		if kind == "expense" {
			reader, denied = expenses, invoices
		}
		path := "/" + kind + "s/" + itoa(id)
		attach(o.web, path+"/attachments", "attached.pdf", pdf).AssertRedirect(path)
		ref := attachmentsOf(o.web, path, kind)[0]
		args := map[string]any{"document_type": kind, "document_id": id}
		mcpCall(t, reader, "get_document_attachment", args).AssertJSONCount("result.structuredContent.attachments", 1).AssertJSONPath("result.structuredContent.attachments.0.id", ref.ID).AssertJSONMissingPath("result.structuredContent.file").AssertDontSee("files/")
		args["attachment_id"] = ref.ID
		mcpCall(t, reader, "get_document_attachment", args).AssertJSONPath("result.structuredContent.file.base64", base64.StdEncoding.EncodeToString(pdf)).AssertDontSee("files/")
		mcpCall(t, denied, "get_document_attachment", args).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "FILE_NOT_FOUND").AssertDontSee("attached.pdf")
		args["attachment_id"] = loose.ID
		mcpCall(t, reader, "get_document_attachment", args).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "FILE_NOT_FOUND").AssertDontSee("loose.pdf")
	}
}

func TestMCPDocumentFilesRejectOversizedDownloads(t *testing.T) {
	o := newAPIInboxOwner(t)
	inv := issue(t, o.web, invoiceForm(asseco(t, o.web).ID, nil))
	path := "/invoices/" + itoa(inv.ID)
	large := "%PDF-" + strings.Repeat("X", 2<<20)
	attach(o.web, path+"/attachments", "large.pdf", []byte(large)).AssertRedirect(path)
	ref := attachmentsOf(o.web, path, "invoice")[0]
	api := mcpClient(t, o.web, o.account)
	httpclienttest.New(o.guest).Respond(gotenbergConvert, httpclienttest.Text(large)).PreventStrayRequests()
	args := map[string]any{"document_type": "invoice", "document_id": inv.ID}
	mcpCall(t, api, "get_document_pdf", args).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "FILE_TOO_LARGE")
	args["attachment_id"] = ref.ID
	mcpCall(t, api, "get_document_attachment", args).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "FILE_TOO_LARGE")
}
