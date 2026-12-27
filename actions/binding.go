package actions

import (
	"context"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/apierr"
)

var (
	ErrAccountNotFound = apierr.NotFound("ACCOUNT_NOT_FOUND", "Account not found")
	ErrYearNotFound    = apierr.NotFound("YEAR_NOT_FOUND", "There is no such year")
)

func FromRoute[T any](r model.Request, param ...string) (T, error) {
	found, err := model.Query[T]().Scope(models.InAccount[T](models.CurrentAccountID(r))).FromRoute(r, param...)
	return found, notFound[T](err)
}

func ChildFromRoute[T any](r model.Request, parentColumn string, parentID int64, param string) (T, error) {
	found, err := model.Query[T]().WhereEq(parentColumn, parentID).FromRoute(r, param)
	return found, notFound[T](err)
}

func APIWebhookFromRoute(r model.Request) (models.Webhook, error) {
	h, err := model.Query[models.Webhook]().Scope(models.InAccount[models.Webhook](models.CurrentAccountID(r))).
		WhereEq("personal_access_token_id", auth.CurrentToken(r).ID).FromRoute(r)
	return h, notFound[models.Webhook](err)
}

func MembershipFromRoute(r model.Request, userID int64, param string) (models.Membership, error) {
	found, err := model.Query[models.Membership]().Scope(models.AcceptedMemberships(userID)).FromRouteBy(r, param, "account_id")
	if db.IsNotFound(err) {
		return found, ErrAccountNotFound
	}
	return found, err
}

func YearFromRoute(r model.Request, param string) (int, error) {
	year, err := strconv.Atoi(r.PathValue(param))
	if err != nil || year < models.MinYear || year > models.MaxYear {
		return 0, ErrYearNotFound
	}
	return year, nil
}

func Find[T any](ctx context.Context, accountID, id int64) (T, error) {
	found, err := model.Query[T]().Scope(models.InAccount[T](accountID)).Find(ctx, id)
	return found, notFound[T](err)
}

func findForUpdate[T any](ctx context.Context, accountID, id int64) (T, error) {
	found, err := model.Query[T]().Scope(models.InAccount[T](accountID)).WhereEq("id", id).LockForUpdate().First(ctx)
	return found, notFound[T](err)
}

func notFound[T any](err error) error {
	if missing := notFoundOf[T](); db.IsNotFound(err) && missing != nil {
		return missing
	}
	return err
}

func notFoundOf[T any]() error {
	switch any(*new(T)).(type) {
	case models.Invoice:
		return ErrInvoiceNotFound
	case models.Estimate:
		return ErrEstimateNotFound
	case models.Expense:
		return ErrExpenseNotFound
	case models.Generator:
		return ErrGeneratorNotFound
	case models.ExpenseGenerator:
		return ErrExpenseGeneratorNotFound
	case models.File:
		return ErrFileNotFound
	case models.Tag:
		return ErrTagNotFound
	case models.EmailMessage:
		return ErrEmailNotFound
	case models.Export:
		return ErrExportNotFound
	case models.BankAccount:
		return ErrBankAccountNotFound
	case models.BankMovement:
		return ErrMovementNotFound
	case models.InventoryItem:
		return ErrInventoryItemNotFound
	case models.InventoryMove:
		return ErrInventoryMoveNotFound
	case models.Deal:
		return ErrDealNotFound
	case models.DealFlow:
		return ErrDealFlowNotFound
	case models.DealNextStep:
		return errDealStepNotFound
	case models.DealNote:
		return errDealNoteNotFound
	case models.NumberSeries:
		return ErrNumberSeriesNotFound
	case models.Webhook:
		return ErrWebhookNotFound
	case models.WebhookDelivery:
		return ErrWebhookDeliveryNotFound
	case models.ExchangeRate:
		return ErrExchangeRateNotFound
	case models.Membership:
		return ErrMemberNotFound
	case models.OwnershipTransfer:
		return ErrTransferNotFound
	case models.Contact:
		return ErrContactNotFound
	case models.Todo:
		return ErrTodoNotFound
	case models.InvoicePayment, models.ExpensePayment:
		return errPaymentNotFound
	}
	return nil
}
