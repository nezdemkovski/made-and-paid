package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
	"app/support/apierr"
)

var ErrBankAccountNotFound = apierr.NotFound("BANK_ACCOUNT_NOT_FOUND", "Bank account not found")

func PickBankAccount(ctx context.Context, accountID int64, currency string) (*models.BankAccount, error) {
	list, err := ActiveBankAccounts(ctx, accountID)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	defaults, err := DocumentSettingsOf(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if defaults.AutosetBankAccountByCurrency {
		for _, want := range []bool{true, false} {
			for i, a := range list {
				if a.Currency == currency && (a.IsDefault || !want) {
					return &list[i], nil
				}
			}
		}
	}
	return &list[0], nil
}

func ActiveBankAccounts(ctx context.Context, accountID int64) ([]models.BankAccount, error) {
	return model.Query[models.BankAccount]().
		WhereEq("account_id", accountID).
		WhereEq("kind", models.BankAccountKindBank).
		WhereEq("active", true).
		OrderByDesc("is_default").
		OrderBy("id").
		Get(ctx)
}

func BankAccountFromRoute(r model.Request) (models.BankAccount, error) {
	a, err := bankAccounts().Scope(models.InAccount[models.BankAccount](models.CurrentAccountID(r))).FromRoute(r)
	return a, notFound[models.BankAccount](err)
}

func findBankAccount(ctx context.Context, accountID, id int64) (models.BankAccount, error) {
	a, err := bankAccounts().Scope(models.InAccount[models.BankAccount](accountID)).Find(ctx, id)
	return a, notFound[models.BankAccount](err)
}

func bankAccounts() *model.Builder[models.BankAccount] {
	return model.Query[models.BankAccount]().WhereEq("kind", models.BankAccountKindBank)
}
