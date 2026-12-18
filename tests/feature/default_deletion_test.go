package feature_test

import (
	"net/http"
	"testing"

	"app/actions"
	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

func TestConcurrentDefaultPromotionAndDeletion(t *testing.T) {
	for _, kind := range []string{"number_series", "bank_accounts"} {
		for _, first := range []string{"promote", "remove"} {
			t.Run(kind+"/"+first, func(t *testing.T) {
				c, user := committedClient(t)
				a := memberOf(c, user, models.RoleOwner, "Defaults")
				removeCommittedRow(t, c, "accounts", a.ID)
				owner := c.ActingAs(&user)
				ctx := c.Context()
				var promote, remove func() error
				var id int64
				var defaults db.Values
				switch kind {
				case "number_series":
					submit(t, owner, http.MethodPost, "/settings/number-series", map[string]any{"type": "invoice", "format": "FA#yyyy#-#dddd#"}).AssertRedirect("/settings/number-series")
					id = seriesOf(owner, "invoice")[1].ID
					row, err := model.Find[models.NumberSeries](ctx, id)
					if err != nil {
						t.Fatal(err)
					}
					promote = func() error { return actions.ChangeNumberSeries(ctx, row, nil, true) }
					remove = func() error { return actions.DeleteNumberSeries(ctx, row) }
					defaults = db.Values{"account_id": a.ID, "type": "invoice", "is_default": true}
				case "bank_accounts":
					newBankAccount(owner, "CZK")
					id = newBankAccount(owner, "EUR").ID
					row, err := model.Find[models.BankAccount](ctx, id)
					if err != nil {
						t.Fatal(err)
					}
					promote = func() error {
						return actions.ChangeBankAccount(ctx, row, actions.BankAccountForm{Name: row.Name, Currency: row.Currency, IsDefault: true})
					}
					remove = func() error { return actions.DeleteBankAccount(ctx, row) }
					defaults = db.Values{"account_id": a.ID, "kind": models.BankAccountKindBank, "is_default": true}
				}
				c.AssertDatabaseHas(kind, defaults)
				c.AssertDatabaseHas(kind, db.Values{"id": id, "is_default": false})
				var one, two error
				if first == "remove" {
					promote, remove = remove, promote
				}
				contendForRow(t, c, kind, id, func() { one = promote() }, func() { two = remove() })
				if one != nil || two == nil {
					t.Fatalf("first: %v, second: %v", one, two)
				}

				c.AssertDatabaseHas(kind, defaults)
			})
		}
	}
}
