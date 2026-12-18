package actions

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

func trashedOf[T any](ctx context.Context, accountID int64, page pagination.Page) (*pagination.Paginator[T], error) {
	return model.Query[T]().Scope(models.InAccount[T](accountID)).Scope(models.Trashed[T]).Paginate(ctx, page)
}

func TrashedInvoicesOf(ctx context.Context, accountID int64, page pagination.Page) (*pagination.Paginator[models.InvoiceListItem], error) {
	p, err := trashedOf[models.Invoice](ctx, accountID, page)
	if err != nil {
		return nil, err
	}
	followups, err := InvoiceFollowupsOf(ctx, accountID, p.Items())
	if err != nil {
		return nil, err
	}
	today := models.Today(ctx)
	return p.Map(func(i models.Invoice) models.InvoiceListItem { return i.ListItem(today, followups[i.ID]) }), nil
}

func TrashedEstimatesOf(ctx context.Context, accountID int64, page pagination.Page) (*pagination.Paginator[models.EstimateListItem], error) {
	p, err := trashedOf[models.Estimate](ctx, accountID, page)
	if err != nil {
		return nil, err
	}
	today, location := models.Today(ctx), models.AccountLocation(ctx)
	return p.Map(func(e models.Estimate) models.EstimateListItem { return e.ListItem(today, location) }), nil
}

func TrashedExpensesOf(ctx context.Context, accountID int64, page pagination.Page) (*pagination.Paginator[models.ExpenseView], error) {
	p, err := trashedOf[models.Expense](ctx, accountID, page)
	if err != nil {
		return nil, err
	}
	today := models.Today(ctx)
	return p.Map(func(e models.Expense) models.ExpenseView { return e.View(today) }), nil
}
