package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
)

func TestTheAPIDownloadsOnlyAttachmentsOfTheRequestedDocument(t *testing.T) {
	o := newAPIInboxOwner(t)
	s := invAPISession{apiOwner: o, api: apiAs(t, o, &o.user), base: accountPath(o.account, "")}
	other := stranger(o.web.NewBrowser())
	paths := func(client *laraveltest.Client) []string {
		buyer := asseco(t, client)
		inv := issue(t, client, invoiceForm(buyer.ID, nil))
		est := offer(t, client, estimateForm(buyer.ID, nil))
		return []string{"/invoices/" + itoa(inv.ID), "/estimates/" + itoa(est.ID)}
	}
	mine, theirs := paths(o.web), paths(other)
	reader := s.memberAPI(t, models.RoleRead, models.SectionExpenses)
	unrelated := uploadFile(t, o.web, mine[0], "extra.pdf", pdf)
	for i, prop := range []string{"invoice", "estimate"} {
		path := mine[i]
		attach(o.web, path+"/attachments", "a.pdf", pdf).AssertRedirect(path)
		file := attachmentsOf(o.web, path, prop)[0]
		url := s.base + path + "/attachments/"
		resp := s.api.Get(url+itoa(file.ID)).AssertOK().AssertHeader("Content-Type", "application/pdf")
		if resp.Body != string(pdf) {
			t.Error("wrong attachment bytes")
		}
		s.api.Get(url + itoa(unrelated.ID)).AssertNotFound()
		s.api.Get(s.base + theirs[i] + "/attachments/" + itoa(file.ID)).AssertNotFound()
		reader.Get(url + itoa(file.ID)).AssertForbidden()
	}
}

func TestDocumentClientAddressPrintsWithoutChangingTheContact(t *testing.T) {
	o := newAPIOwner(t)
	api := apiAs(t, o, &o.user)
	buyer := apiContact(o, "Buyer", func(c *models.Contact) {
		c.Street = new("Original 42")
		c.City = new("Praha")
		c.Identities = db.NewJSON(models.Identities{{Type: "cz-ico", Code: "24680133"}})
	})
	next := apiContact(o, "Second", func(c *models.Contact) { c.Street = new("Second 99") })
	for _, kind := range []string{"invoices", "estimates"} {
		fields := map[string]any{"client": map[string]any{"street": "Alternate 17", "city": "Brno", "zip": "60000", "country": "cz"}}
		form := invoiceForm(buyer.ID, fields)
		if kind == "estimates" {
			form = estimateForm(buyer.ID, fields)
		}
		path := accountPath(o.account, "/"+kind)
		id := idOfJSON(api.PostJSON(path, form).AssertCreated().AssertJSONPath("client.street", "Alternate 17").AssertJSONPath("client.country", "CZ"))
		item := path + "/" + itoa(id)
		api.PatchJSON(item, map[string]any{"note": "Changed"}).AssertOK().AssertJSONPath("client.street", "Alternate 17")
		api.PatchJSON(item, map[string]any{"client": map[string]any{"city": "Ostrava", "zip": nil}}).AssertOK().AssertJSONPath("client.city", "Ostrava").AssertJSONPath("client.zip", nil)
		o.web.Get("/" + kind + "/" + itoa(id) + "/html").AssertOK().AssertSee("Alternate 17").AssertSee("Ostrava").AssertDontSee("Original 42")
		api.PatchJSON(item, map[string]any{"client": map[string]any{"country": "sk"}}).AssertOK().
			AssertJSONPath("client.identities", []any{map[string]any{"type": "sk-ico", "code": "24680133"}})
		o.web.Get("/" + kind + "/" + itoa(id) + "/html").AssertOK().AssertSee("24680133")
		api.PatchJSON(item, map[string]any{"client": map[string]any{"country": "INVALID"}}).AssertUnprocessable()
		api.Get(item).AssertOK().AssertJSONPath("client.country", "SK")
		api.PatchJSON(item, map[string]any{"contact_id": next.ID}).AssertOK().AssertJSONPath("client.name", "Second").AssertJSONPath("client.street", "Second 99")
	}
	api.Get(accountPath(o.account, "/contacts/"+itoa(buyer.ID))).AssertOK().AssertJSONPath("street", "Original 42").AssertJSONPath("city", "Praha")
}
