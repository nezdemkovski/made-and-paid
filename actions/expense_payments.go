package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
)

var errPaymentBankAccount = apierr.BadRequest(ErrBankAccountNotFound.Code, ErrBankAccountNotFound.Message).On("bank_account_id")

type ExpensePaymentQuery struct {
	Date   *date.Date       `json:"payment_date,omitempty"`
	Amount *numeric.Decimal `json:"payment_amount,omitempty"`
}

type ExpensePaymentQuote struct {
	ExpenseID int64            `json:"expense_id"`
	Date      *date.Date       `json:"date"`
	Amount    *numeric.Decimal `json:"amount"`
	Local     *numeric.Decimal `json:"local"`
}

func ExpensePaymentQuoteOf(ctx context.Context, e models.Expense, q ExpensePaymentQuery) (ExpensePaymentQuote, error) {
	quote := ExpensePaymentQuote{ExpenseID: e.ID, Date: q.Date, Amount: q.Amount}
	if q.Date == nil || q.Amount == nil || q.Amount.Sign() == 0 {
		return quote, nil
	}
	local, err := LocalCurrency(ctx, e.AccountID)
	if err != nil || local == e.Currency {
		return quote, err
	}
	converted, err := localPaymentAmount(ctx, e.AccountID, local, paymentInput{
		Currency: e.Currency, Rate: e.ExchangeRate, PaidOn: *q.Date, Amount: *q.Amount,
	})
	quote.Local = converted.Local
	return quote, err
}

type ExpensePaymentForm struct {
	PaidOn           validation.Sometimes[date.Date]       `json:"paid_on"`
	Amount           validation.Sometimes[numeric.Decimal] `json:"amount"`
	LocalAmount      *numeric.Decimal                      `json:"local_amount,omitempty"`
	MarkAsPaid       *bool                                 `json:"mark_as_paid,omitempty"`
	PaymentReference *string                               `json:"payment_reference,omitempty"`
	BankAccountID    *int64                                `json:"bank_account_id,omitempty"`
	AccountAmount    *numeric.Decimal                      `json:"account_amount,omitempty"`
	BankMovementID   *int64                                `json:"-"`
}

func (f *ExpensePaymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PaidOn, rule.Required),
		rule.Field(&f.Amount, rule.Required),
		rule.Field(&f.PaymentReference, paymentReferenceLength),
	)
}

func RecordExpensePayment(ctx context.Context, accountID, id int64, f ExpensePaymentForm) (int64, error) {
	var paymentID int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		e, err := findForUpdate[models.Expense](ctx, accountID, id)
		if err != nil {
			return err
		}
		paymentID, err = addExpensePayment(ctx, e, f)
		return err
	})
	return paymentID, err
}

func ExpensePaymentOf(ctx context.Context, accountID, id, paymentID int64) (PaymentView, error) {
	if _, err := Find[models.Expense](ctx, accountID, id); err != nil {
		return PaymentView{}, err
	}
	payment, err := paymentsOf(expensePaymentKind, id).WhereEq("expense_payments.id", paymentID).First[PaymentView](ctx)
	if db.IsNotFound(err) {
		return PaymentView{}, errPaymentNotFound
	}
	return payment, err
}

func PayExpense(ctx context.Context, accountID, id int64, paidOn date.Date) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		e, err := findForUpdate[models.Expense](ctx, accountID, id)
		if err != nil {
			return err
		}
		if err := assertExpenseAllows(e, func(a models.ExpenseActions) bool { return a.Pay }); err != nil {
			return err
		}
		_, err = addExpensePayment(ctx, e, ExpensePaymentForm{PaidOn: sent(paidOn), Amount: sent(e.Remaining), MarkAsPaid: new(true)})
		return err
	})
}

func UnpayExpense(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		e, err := findForUpdate[models.Expense](ctx, accountID, id)
		if err != nil {
			return err
		}
		if err := assertExpenseAllows(e, func(a models.ExpenseActions) bool { return a.Unpay }); err != nil {
			return err
		}
		return clearPayments(ctx, expensePaymentKind, accountID, id, models.EventExpenseUnpaid, EventRefs{ExpenseID: &id, ContactID: e.ContactID}, db.Values{"status": models.ExpenseOpen})
	})
}

func RemoveExpensePayment(ctx context.Context, accountID, id, paymentID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		e, err := findForUpdate[models.Expense](ctx, accountID, id)
		if err != nil {
			return err
		}
		removed, err := removePayment(ctx, expensePaymentKind, id, paymentID)
		if err != nil {
			return err
		}
		if e.Status == models.ExpensePaid {
			values := db.Values{}
			if removed.Paid.IsZero() || removed.Paid.Cmp(e.Total) < 0 {
				values["status"], values["paid_on"] = models.ExpenseOpen, nil
			} else {
				completed, err := paymentCompletionDate(ctx, expensePaymentKind, id, e.Total)
				if err != nil {
					return err
				}
				values["paid_on"] = completed
			}
			if _, err = model.Query[models.Expense]().WhereEq("id", id).Update(ctx, values); err != nil {
				return err
			}
		}
		return LogEvent(ctx, accountID, models.EventExpensePaymentRemoved, EventRefs{ExpenseID: &id, ContactID: e.ContactID, RemovedPayments: []PaymentSnapshot{removed.PaymentSnapshot}})
	})
}

func expensePaymentAmounts(ctx context.Context, e models.Expense, f ExpensePaymentForm, paidOn date.Date, value numeric.Decimal) (paymentAmounts, error) {
	if err := assertExpenseAllows(e, func(a models.ExpenseActions) bool { return a.RecordPayment }); err != nil {
		return paymentAmounts{}, err
	}
	if value.Sign() < 0 {
		return paymentAmounts{}, errNegativePayment
	}
	var own *int64
	if f.BankAccountID != nil {
		var err error
		own, err = expenseOwnBankAccount(ctx, e.AccountID)
		if err != nil {
			return paymentAmounts{}, err
		}
	}
	return paymentAmountsOf(ctx, e.AccountID, paymentInput{
		Expense: true, Currency: e.Currency, Rate: e.ExchangeRate, PaidOn: paidOn, Amount: value, Own: own, Bank: f.BankAccountID, AccountAmount: f.AccountAmount, LocalAmount: f.LocalAmount,
	})
}

func addExpensePayment(ctx context.Context, e models.Expense, f ExpensePaymentForm) (int64, error) {
	accountID, id := e.AccountID, e.ID
	paidOn := orStored(f.PaidOn, models.Today(ctx))
	value := orStored(f.Amount, e.Remaining)
	reference := e.PaymentReference
	if f.PaymentReference != nil {
		reference = f.PaymentReference
	}
	amounts, err := expensePaymentAmounts(ctx, e, f, paidOn, value)
	if err != nil {
		return 0, err
	}
	payment, err := bookPayment(ctx, expensePaymentKind, accountID, id, e.ContactID, f.BankMovementID, db.Values{
		"paid_on": paidOn, "amount": amounts.Document, "payment_reference": reference, "bank_account_id": f.BankAccountID, "account_amount": amounts.Bank, "local_amount": amounts.Local,
		"rate_provider": amounts.RateProvider, "rate_published_on": amounts.RatePublishedOn, "units_per_euro": amounts.UnitsPerEuro,
	})
	if err != nil {
		return 0, err
	}
	paymentID, paid := payment.ID, payment.Paid
	full := paid.Cmp(e.Total) >= 0
	if f.MarkAsPaid != nil {
		full = *f.MarkAsPaid
	}
	amount := value.String()
	if !full {
		return paymentID, LogEvent(ctx, accountID, models.EventExpensePaymentAdded, EventRefs{ExpenseID: &id, ContactID: e.ContactID, Detail: &amount, Payment: &payment.PaymentSnapshot})
	}
	completed, err := paymentCompletionDate(ctx, expensePaymentKind, id, e.Total)
	if err != nil {
		return 0, err
	}
	if _, err = model.Query[models.Expense]().WhereEq("id", id).Update(ctx, db.Values{"status": models.ExpensePaid, "paid_on": completed}); err != nil {
		return 0, err
	}
	return paymentID, LogEvent(ctx, accountID, models.EventExpensePaid, EventRefs{ExpenseID: &id, ContactID: e.ContactID, Detail: &amount, Payment: &payment.PaymentSnapshot})
}
