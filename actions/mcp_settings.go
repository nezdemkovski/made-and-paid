package actions

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

type MCPPaymentAccount struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Currency string `json:"currency"`
}

func MCPPaymentAccounts(ctx context.Context, accountID int64, input MCPPageQuery) (MCPPage[MCPPaymentAccount], error) {
	q := db.Table("bank_accounts").WhereEq("account_id", accountID).WhereEq("kind", models.BankAccountKindBank).WhereEq("active", true).
		Select("id", "name", "currency").OrderByDesc("is_default").OrderBy("id")
	return mcpRows[MCPPaymentAccount](ctx, q, input.Page)
}

type MCPNumberSeries struct {
	ID        int64                   `json:"id"`
	Type      models.NumberSeriesType `json:"type"`
	Format    string                  `json:"format"`
	IsDefault bool                    `json:"is_default"`
}

func MCPNumberSeriesList(ctx context.Context, accountID int64, input MCPPageQuery) (MCPPage[MCPNumberSeries], error) {
	q := db.Table("number_series").WhereEq("account_id", accountID).Select("id", "type", "format", "is_default").OrderBy("type").OrderBy("id")
	return mcpRows[MCPNumberSeries](ctx, q, input.Page)
}

func MCPTags(ctx context.Context, accountID int64, input MCPPageQuery) (MCPPage[models.TagRef], error) {
	return mcpRows[models.TagRef](ctx, accountTags(accountID), input.Page)
}

type MCPExchangeRate struct {
	Currency      string `json:"currency"`
	LocalCurrency string `json:"local_currency"`
	Rate          string `json:"rate"`
}

func MCPExchangeRates(ctx context.Context, accountID int64, input MCPPageQuery) (MCPPage[MCPExchangeRate], error) {
	q := db.Table("exchange_rates").WhereEq("account_id", accountID).Select("currency").
		SelectRaw("rate::text as rate, ?::text as local_currency", CountryCurrency(currentCountry(ctx))).OrderBy("currency").OrderBy("id")
	return mcpRows[MCPExchangeRate](ctx, q, input.Page)
}
