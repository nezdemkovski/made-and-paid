package actions

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func QueueableExport(format models.ExportFormat) bool {
	return format == models.ExportPdf || format == models.ExportZip
}

func RequestExport(ctx context.Context, accountID int64, createdBy *int64, f ExportForm, today date.Date) (models.Export, error) {
	if !QueueableExport(f.Format) || !slices.Contains(models.ExportFormatsOf[f.Kind], f.Format) {
		return models.Export{}, errExportFormat
	}
	exists, err := exportedExists(ctx, accountID, f, today)
	if err != nil {
		return models.Export{}, err
	}
	if !exists {
		if f.InvoiceBundle {
			return models.Export{}, ErrInvoiceNotFound
		}
		return models.Export{}, errExportEmpty
	}
	e := newExport(ctx, accountID, createdBy, f)
	e.Status, e.FileName = models.ExportPending, exportFileName(ctx, f, today)
	err = model.Create(ctx, &e)
	return e, err
}

func GeneratePendingExport(ctx context.Context, id int64, today date.Date) error {
	e, err := model.Find[models.Export](ctx, id)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil || e.Status != models.ExportPending {
		return err
	}
	membership, allowed, err := exportAccess(ctx, e, false)
	if err != nil {
		return err
	}
	if !allowed {
		return FailPendingExport(ctx, id)
	}
	ctx, err = EnterAccount(ctx, membership)
	if err != nil {
		return err
	}
	f := exportFormOf(e)
	out, err := generateExport(ctx, e.AccountID, f, today)
	if err != nil {
		return err
	}
	_, err = saveExport(ctx, e, out, f.LockExported)
	return err
}

func exportAccess(ctx context.Context, e models.Export, publishing bool) (models.Membership, bool, error) {
	if e.CreatedByID == nil {
		return models.Membership{}, false, nil
	}
	query := model.Query[models.Membership]().Scope(models.AcceptedMemberships(*e.CreatedByID)).WhereEq("account_id", e.AccountID)
	if publishing {
		query = query.SharedLock()
	}
	m, err := query.First(ctx)
	if db.IsNotFound(err) {
		return m, false, nil
	}
	if err != nil {
		return m, false, err
	}
	ability := models.ChangeSectionAsAccountant(e.Section())
	if e.Filters.V.InvoiceBundle {
		ability = models.ViewSection(e.Section())
	}
	return m, ability(models.WithMembership(ctx, m), &models.User{ID: *e.CreatedByID}) == nil, nil
}

func exportedExists(ctx context.Context, accountID int64, f ExportForm, today date.Date) (bool, error) {
	switch f.Kind {
	case models.ExportInvoices:
		query, err := exportedInvoices(accountID, f, today)
		if err != nil {
			return false, err
		}
		return query.Exists(ctx)
	case models.ExportExpenses:
		query, err := exportedExpenses(accountID, f, today)
		if err != nil {
			return false, err
		}
		if f.Format == models.ExportZip {
			query = query.WhereExists(db.Table("files").WhereColumn("files.expense_id", "=", "expenses.id"))
		}
		return query.Exists(ctx)
	}
	return false, nil
}

func exportFormOf(e models.Export) ExportForm {
	return ExportForm{Kind: e.Kind, Format: e.Format, ExportFilters: e.Filters.V}
}

func FailPendingExport(ctx context.Context, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		e, err := model.Query[models.Export]().WhereEq("id", id).WhereEq("status", models.ExportPending).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		return failExport(ctx, &e)
	})
}

func failExport(ctx context.Context, e *models.Export) error {
	if err := model.Update(ctx, e, db.Values{"status": models.ExportFailed}); err != nil {
		return err
	}
	return announceChange(ctx, e.AccountID)
}
