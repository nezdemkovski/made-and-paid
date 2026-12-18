package bankoverview

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

const recentPerAccount = 10

func Show(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	changed := events.AccountChanged{AccountID: accountID}
	return inertia.Render("Bank/Overview", inertia.Props{
		"ledgerAccounts": inertia.Lazy(func(ctx context.Context) ([]actions.LedgerAccount, error) {
			return actions.LedgerAccountsOf(ctx, accountID)
		}).Live(changed),
		"recent": inertia.Lazy(func(ctx context.Context) ([]actions.Movement, error) {
			return actions.RecentLedgerMovements(ctx, accountID, recentPerAccount)
		}).Live(changed),
		"currencies": actions.CurrencyOptions(r),
		"eetConfigured": inertia.Lazy(func(ctx context.Context) (bool, error) {
			return actions.HasEetSettings(ctx, accountID)
		}).Live(changed),
	})
}
