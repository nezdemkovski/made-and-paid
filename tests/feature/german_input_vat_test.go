package feature_test

import (
	"net/http"
	"testing"

	"app/models"
)

func TestGermanEUPurchaseRequiresASupplierFromAnotherEUCountry(t *testing.T) {
	c, a := ownerClient(t)
	domestic := germanCompany(t, c, a)
	austrian := addContact(t, c, map[string]any{"country": "AT", "name": "Wien"})
	american := addContact(t, c, map[string]any{"country": "US", "name": "Boston"})
	form := expenseForm(austrian.ID, map[string]any{"currency": "EUR", "transferred_tax_liability": true, "eu_purchase": models.EUService, "lines": []any{line("Software", "1", "100", "19")}})
	record(t, c, form)
	for _, id := range []int64{domestic.ID, american.ID} {
		form["contact_id"] = id
		assertFlashedError(submit(t, c.From("/expenses/create"), http.MethodPost, "/expenses", form).AssertInvalid("eu_purchase"), "EU_PURCHASE_INVALID")
		c.AssertDatabaseCount("expenses", 1)
	}
}
