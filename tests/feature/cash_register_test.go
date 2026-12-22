package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestASignedUpAccountHasItsCashRegisterBeforeAnyVisit(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ALLOW_SIGNUP": "true"}))

	submit(t, client.WithoutRedirects(), http.MethodPost, "/register", signUpForm("jana@example.cz"))

	account, err := model.Query[models.Account]().WhereEq("name", "Jana").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("bank_accounts", 1)
	client.AssertDatabaseHas("bank_accounts", db.Values{"account_id": account.ID, "name": "Pokladna", "kind": "cash", "currency": "CZK", "active": true})
}

func TestAnotherOwnAccountOpensItsCashRegisterInTheCountrysCurrency(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	account, err := actions.CreateOwnAccount(client.Context(), user, actions.AccountProfile{Name: "Slovenská firma", Country: "SK", VatMode: models.VatModeNonPayer})
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("bank_accounts", db.Values{"account_id": account.ID, "name": "Cash register", "kind": "cash", "currency": "EUR"})
}

func TestOpeningTheBankCreatesNothing(t *testing.T) {
	client, account := ownerClient(t)
	submit(t, client, http.MethodDelete, "/bank/cash-registers/"+itoa(cashRegister(t, client).ID), nil).
		AssertRedirect("/bank").AssertFlash("toast.code", "CASH_REGISTER_DELETED")

	bankOverview(client).AssertProp("ledgerAccounts", []any{})
	client.Get("/bank/accounts").AssertOK()
	addCashRegister(t, client, map[string]any{"name": "Příruční", "currency": "CZK"})

	client.AssertDatabaseCount("bank_accounts", 1)
	client.AssertDatabaseHas("bank_accounts", db.Values{"account_id": account.ID, "name": "Příruční"})
}
