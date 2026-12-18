package statementpreviews

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const maxStatementKilobytes = 10 * 1024

type StatementFile struct {
	File *web.Upload `json:"file"`
}

func (f *StatementFile) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.File, rule.Max(maxStatementKilobytes)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StatementFile]()
	if err != nil {
		return web.Fail(err)
	}
	ledger, err := actions.FromRoute[models.BankAccount](r)
	if err != nil {
		return web.Fail(err)
	}
	preview, err := actions.PreviewStatement(r, models.CurrentAccountID(r), ledger.ID, form.File)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "statementPreview", preview)
	return web.RedirectRoute("ledger-accounts.show", &ledger)
}
