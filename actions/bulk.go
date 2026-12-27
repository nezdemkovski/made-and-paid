package actions

import (
	"context"
	"errors"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
)

const MaxBulkDocuments = 500

type BulkAction string

const (
	BulkSend   BulkAction = "send"
	BulkRemind BulkAction = "remind"
	BulkPay    BulkAction = "pay"
	BulkLock   BulkAction = "lock"
	BulkUnlock BulkAction = "unlock"
	BulkDelete BulkAction = "delete"
	BulkTags   BulkAction = "tags"
)

var (
	InvoiceBulkActions = []BulkAction{BulkSend, BulkRemind, BulkPay, BulkLock, BulkUnlock, BulkDelete, BulkTags}
	ExpenseBulkActions = []BulkAction{BulkPay, BulkLock, BulkUnlock, BulkDelete, BulkTags}

	errAlreadyPaid        = apierr.BadRequest("INVOICE_ALREADY_PAID", "The invoice is already paid")
	errCancelledNotSent   = apierr.BadRequest("INVOICE_CANCELLED", "The invoice is cancelled")
	errExpenseAlreadyPaid = apierr.BadRequest("EXPENSE_ALREADY_PAID", "The expense is already paid")
)

func (a BulkAction) Locking() bool { return a == BulkLock || a == BulkUnlock }

type BulkForm struct {
	Action       BulkAction `json:"action"`
	IDs          []int64    `json:"ids"`
	PaidOn       *date.Date `json:"paid_on,omitempty"`
	PayOnDueDate bool       `json:"pay_on_due_date,omitempty"`
	AddTags      []string   `json:"add_tags,omitempty"`
	RemoveTags   []string   `json:"remove_tags,omitempty"`
}

func (f *BulkForm) Rules() validation.Rules {
	return f.rules(rule.In(InvoiceBulkActions...))
}

type ExpenseBulkForm BulkForm

func (f *ExpenseBulkForm) Rules() validation.Rules {
	action := rule.In(ExpenseBulkActions...)
	if slices.Contains(InvoiceBulkActions, f.Action) {
		action = action.Message("validation.bulk_action")
	}
	return (*BulkForm)(f).rules(action)
}

func (f *BulkForm) rules(action validation.Rule) validation.Rules {
	return validation.For(f,
		rule.Field(&f.Action, rule.Required, action),
		rule.Field(&f.IDs, rule.Required, rule.Min(1), rule.Max(MaxBulkDocuments)),
		rule.Field(&f.AddTags, rule.Max(MaxDocumentTags), rule.Each(rule.Max(TagNameMaxLength))),
		rule.Field(&f.RemoveTags, rule.Max(MaxDocumentTags), rule.Each(rule.Max(TagNameMaxLength))),
	)
}

type BulkSkip struct {
	ID      int64   `json:"id"`
	Number  *string `json:"number"`
	Reason  string  `json:"reason"`
	Message string  `json:"message,omitempty"`
	refusal *apierr.Error
}

type BulkResult struct {
	Done    []int64    `json:"done"`
	Skipped []BulkSkip `json:"skipped"`
}

func (r *BulkResult) record(id int64, number *string, err error) error {
	if err == nil {
		r.Done = append(r.Done, id)
		return nil
	}
	refused, ok := errors.AsType[*apierr.Error](err)
	if !ok {
		return err
	}
	r.Skipped = append(r.Skipped, BulkSkip{ID: id, Number: number, Reason: refused.Code, refusal: refused})
	return nil
}

func (r BulkResult) Translated(ctx context.Context) BulkResult {
	for i, skip := range r.Skipped {
		r.Skipped[i].Message = skip.refusal.Problem(ctx).Message
	}
	return r
}

func mergeTags(current []string, f BulkForm) []string {
	remove := map[string]bool{}
	for _, n := range f.RemoveTags {
		remove[strings.ToLower(strings.TrimSpace(n))] = true
	}
	kept := []string{}
	for _, name := range current {
		if !remove[strings.ToLower(name)] {
			kept = append(kept, name)
		}
	}
	for _, n := range f.AddTags {
		n = strings.TrimSpace(n)
		known := n == ""
		for _, k := range kept {
			known = known || strings.EqualFold(k, n)
		}
		if !known {
			kept = append(kept, n)
		}
	}
	return kept
}

func bulkPaidOn(ctx context.Context, f BulkForm, dueOn *date.Date) date.Date {
	switch {
	case f.PayOnDueDate && dueOn != nil:
		return *dueOn
	case f.PaidOn != nil:
		return *f.PaidOn
	}
	return models.Today(ctx)
}

func (f BulkForm) distinctIDs() []int64 {
	ids := make([]int64, 0, len(f.IDs))
	seen := make(map[int64]bool, len(f.IDs))
	for _, id := range f.IDs {
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids
}

func BulkInvoices(ctx context.Context, accountID int64, f BulkForm) (BulkResult, error) {
	result := BulkResult{Done: []int64{}, Skipped: []BulkSkip{}}
	for _, id := range f.distinctIDs() {
		i, err := Find[models.Invoice](ctx, accountID, id)
		if err == nil && i.DeletedAt != nil {
			err = errInvoiceDeleted
		}
		if err == nil {
			err = bulkInvoice(ctx, accountID, i, f)
		}
		if err := result.record(id, i.Number, err); err != nil {
			return result, err
		}
	}
	return result, nil
}

func bulkInvoice(ctx context.Context, accountID int64, i models.Invoice, f BulkForm) error {
	switch f.Action {
	case BulkSend, BulkRemind:
		if err := sendBlocker(ctx, i); err != nil {
			return err
		}
		kind := models.DocumentEmailKind(i.DocumentType)
		if f.Action == BulkRemind {
			if i.DisplayStatus(models.Today(ctx)) != models.DisplayOverdue {
				return apierr.BadRequest("INVOICE_NOT_OVERDUE", "The invoice is not overdue")
			}
			kind = models.EmailReminder
		}
		draft, err := emailDraft(ctx, accountID, kind, i.Language, i.ContactID, i.Client.V.Email, germanInvoiceDelivery(i))
		if err != nil {
			return err
		}
		_, err = sendInvoiceEmail(ctx, i, MessageForm{}.over(draft), emailSource{})
		return err
	case BulkPay:
		if !i.Unpaid() || i.DocumentType == models.DocumentTypeTaxDocument {
			return errAlreadyPaid
		}
		no, dueOn := false, i.DueOn
		full := true
		return RecordInvoicePayment(ctx, accountID, i.ID, InvoicePaymentForm{
			PaidOn: sent(bulkPaidOn(ctx, f, &dueOn)), MarkAsPaid: &full,
			SendThankYou: &no, SendFinalEmail: &no, SendTaxDocEmail: &no,
		})
	case BulkLock:
		return LockInvoice(ctx, accountID, i.ID)
	case BulkUnlock:
		return UnlockInvoice(ctx, accountID, i.ID)
	case BulkDelete:
		return TrashInvoice(ctx, accountID, i.ID)
	case BulkTags:
		current, err := model.Related[models.Tag](&i, "tags").Pluck[string](ctx, "tags.name")
		if err != nil {
			return err
		}
		return SetInvoiceTags(ctx, accountID, i.ID, mergeTags(current, f))
	}
	return nil
}

func sendBlocker(ctx context.Context, i models.Invoice) error {
	switch {
	case i.DocumentType == models.DocumentTypeCorrection:
		return apierr.BadRequest("CORRECTION_NOT_SENT", "A correction cannot be sent in bulk")
	case i.Draft:
		return errDraftNotSent
	case i.Status == models.InvoicePaid:
		return errAlreadyPaid
	case i.Status == models.InvoiceCancelled:
		return errCancelledNotSent
	}
	corrected, err := model.Query[models.Invoice]().WhereEq("account_id", i.AccountID).WhereEq("corrected_invoice_id", i.ID).
		WhereNull("deleted_at").Exists(ctx)
	if err == nil && corrected {
		return errHasCorrection
	}
	return err
}

func BulkExpenses(ctx context.Context, accountID int64, f BulkForm) (BulkResult, error) {
	result := BulkResult{Done: []int64{}, Skipped: []BulkSkip{}}
	for _, id := range f.distinctIDs() {
		e, err := Find[models.Expense](ctx, accountID, id)
		if err == nil && e.DeletedAt != nil {
			err = errExpenseDeleted
		}
		if err == nil {
			err = bulkExpense(ctx, accountID, e, f)
		}
		if err := result.record(id, e.Number, err); err != nil {
			return result, err
		}
	}
	return result, nil
}

func bulkExpense(ctx context.Context, accountID int64, e models.Expense, f BulkForm) error {
	switch f.Action {
	case BulkPay:
		if e.PaidOn != nil {
			return errExpenseAlreadyPaid
		}
		return PayExpense(ctx, accountID, e.ID, bulkPaidOn(ctx, f, e.DueOn))
	case BulkLock:
		return LockExpense(ctx, accountID, e.ID)
	case BulkUnlock:
		return UnlockExpense(ctx, accountID, e.ID)
	case BulkDelete:
		return TrashExpense(ctx, accountID, e.ID)
	case BulkTags:
		current, err := model.Related[models.Tag](&e, "tags").Pluck[string](ctx, "tags.name")
		if err != nil {
			return err
		}
		return SetExpenseTags(ctx, accountID, e.ID, mergeTags(current, f))
	}
	return nil
}
