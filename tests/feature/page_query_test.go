package feature_test

import (
	"testing"
)

func TestTheDocumentPageSaysWhichDialogItsUrlOpens(t *testing.T) {
	client, _ := ownerClient(t)
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	path := "/invoices/" + itoa(inv.ID)

	client.Get(path+"?dialog=email&email_kind=reminder").AssertOK().AssertProp("dialog", "email").AssertProp("emailKind", "reminder")
	client.Get(path+"?dialog=fax&email_kind=postcard").AssertOK().AssertProp("dialog", nil).AssertProp("emailKind", nil)
	client.Get(path).AssertOK().AssertProp("dialog", nil)
}

func TestTheTabAndTheEditModeComeFromTheQuery(t *testing.T) {
	client, _ := ownerClient(t)
	client.Get("/settings/taxes?tab=deductions").AssertOK().AssertProp("tab", "deductions")
	client.Get("/settings/taxes?tab=other").AssertOK().AssertProp("tab", "advances")
	client.Get("/settings/appearance?tab=options").AssertOK().AssertProp("tab", "options")
	client.Get("/settings/appearance?tab=colors").AssertOK().AssertProp("tab", "look")
	client.Get("/reports/goals?tab=losses").AssertOK().AssertProp("tab", "invoices").AssertProp("editing", false)
	client.Get("/reports/goals?tab=profits&edit=1").AssertOK().AssertProp("tab", "profits").AssertProp("editing", true)
	client.Get("/settings/company").AssertOK().AssertProp("editing", false)
	client.Get("/invoices?focus").AssertOK().AssertProp("focus", true)
	client.Get("/settings/company?edit").AssertOK().AssertProp("editing", true)
	client.Get("/invoices/create?contact_id=7&proforma=true").AssertOK().
		AssertProp("kindLinks.invoice", "http://example.com/invoices/create?contact_id=7").
		AssertProp("kindLinks.settlement", "http://example.com/invoices/create?contact_id=7&settlement=true")
}
