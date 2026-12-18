package ledgerexports

import (
	"strings"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	filters, err := r.Query[actions.LedgerFilters]()
	if err != nil {
		return web.Fail(err)
	}
	ledger, err := actions.FromRoute[models.BankAccount](r)
	if err != nil {
		return web.Fail(err)
	}
	name, content, err := actions.LedgerCsv(r, models.CurrentAccountID(r), ledger.ID, filters.From, filters.To)
	if err != nil {
		return web.Fail(err)
	}
	return web.Attachment(name, strings.NewReader(content)).WithHeader("Content-Type", "text/csv; charset=utf-8")
}
