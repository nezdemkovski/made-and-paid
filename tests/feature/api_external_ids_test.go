package feature_test

import (
	"testing"

	"app/database/factories"
)

func TestExternalIDsAreScopedToTheAccountAndResource(t *testing.T) {
	s := newInvoicesAPI(t)
	other, account := strangerWithAccount(s.guest.NewBrowser())
	second := invoicesAPI{apiOwner: apiOwner{guest: s.guest, account: account}, api: s.guest.WithToken(accessToken(t, s.guest, issueCredential(t, other, "ERP")))}
	for _, client := range []invoicesAPI{s, second} {
		contact := client.guest.Create(factories.Contact.For(&client.account))
		for path, body := range map[string]map[string]any{
			"/contacts":  {"name": "ERP"},
			"/invoices":  invoiceForm(contact.ID, nil),
			"/estimates": estimateForm(contact.ID, nil),
			"/expenses":  expenseForm(contact.ID, nil),
		} {
			body["custom_id"] = "ERP-007"
			client.api.PostJSON(client.path(path), body).AssertCreated().AssertJSONPath("custom_id", "ERP-007")
		}
	}
	for _, client := range []invoicesAPI{s, second} {
		for _, path := range []string{"/contacts", "/invoices", "/estimates", "/expenses"} {
			base := client.path(path)
			res := client.api.Get(base+"?custom_id=ERP-007").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.custom_id", "ERP-007")
			items := res.JSON[struct {
				Data []struct {
					ID int64 `json:"id"`
				} `json:"data"`
			}]()
			if len(items.Data) != 1 {
				t.Fatal("expected one matching record")
			}
			url := base + "/" + itoa(items.Data[0].ID)
			client.api.Get(url).AssertOK().AssertJSONPath("custom_id", "ERP-007")
			client.api.PatchJSON(url, map[string]any{}).AssertOK().AssertJSONPath("custom_id", "ERP-007")
			client.api.PatchJSON(url, map[string]any{"custom_id": "ERP-009"}).AssertOK().AssertJSONPath("custom_id", "ERP-009")
			client.api.Get(base+"?custom_id=ERP-007").AssertOK().AssertJSONPath("total", float64(0))
			client.api.PatchJSON(url, map[string]any{"custom_id": nil}).AssertOK().AssertJSONPath("custom_id", nil)
		}
	}
}
