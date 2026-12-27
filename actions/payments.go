package actions

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
	"app/support/tax/documents"
)

func zeroBalance(currency string) numeric.Decimal {
	return numeric.New(0, money.Precision(currency))
}

type paymentKind struct {
	payments, documents, documentID string
	party, sign                     string
	movementColumn, matched, other  string
}

var (
	invoicePaymentKind = paymentKind{
		payments: "invoice_payments", documents: "invoices", documentID: models.InvoicePaymentForeignKey, party: "client",
		movementColumn: "invoice_payment_id", matched: "matched_invoice_payment_id", other: "matched_expense_payment_id",
	}
	expensePaymentKind = paymentKind{
		payments: "expense_payments", documents: "expenses", documentID: models.ExpensePaymentForeignKey, party: "supplier", sign: "-",
		movementColumn: "expense_payment_id", matched: "matched_expense_payment_id", other: "matched_invoice_payment_id",
	}
)

type PaymentSnapshot struct {
	LocalAmount      *numeric.Decimal `json:"local_amount,omitempty"`
	RateProvider     *string          `json:"rate_provider,omitempty"`
	RatePublishedOn  *date.Date       `json:"rate_published_on,omitempty"`
	UnitsPerEuro     *numeric.Decimal `json:"units_per_euro,omitempty"`
	ID               int64            `json:"id"`
	PaidOn           date.Date        `json:"paid_on"`
	Amount           numeric.Decimal  `json:"amount"`
	PaymentReference *string          `json:"payment_reference"`
	BankAccountID    *int64           `json:"bank_account_id"`
}

type PaymentView struct {
	Cash bool `json:"cash,omitempty"`
	PaymentSnapshot
	BankAccountName *string `json:"bank_account_name"`
}

func paymentsOf(k paymentKind, documentID int64) *db.Query {
	p := k.payments
	return db.Table(p).
		LeftJoin("bank_accounts", "bank_accounts.id", "=", p+".bank_account_id").
		Select(p+".id", p+".paid_on", p+".amount", p+".local_amount", p+".rate_provider", p+".rate_published_on", p+".units_per_euro", p+".payment_reference", p+".bank_account_id").
		SelectRaw("bank_accounts.name as bank_account_name, coalesce(bank_accounts.kind = ?, false) as cash", models.BankAccountKindCash).
		WhereEq(p+"."+k.documentID, documentID).OrderBy(p + ".paid_on").OrderBy(p + ".id")
}

type bookedPayment struct {
	PaymentSnapshot
	Paid numeric.Decimal
}

func bookPayment(ctx context.Context, k paymentKind, accountID, documentID int64, contactID, movementID *int64, values db.Values) (bookedPayment, error) {
	now := date.Now(ctx)
	values[k.documentID], values["created_at"], values["updated_at"] = documentID, now, now
	payment, err := db.Table(k.payments).InsertReturning[PaymentSnapshot](ctx, values)
	if err != nil {
		return bookedPayment{}, err
	}
	if err := paymentMovement(ctx, k, accountID, payment.ID, contactID, movementID); err != nil {
		return bookedPayment{}, err
	}
	paid, err := syncPaidAmount(ctx, k, documentID)
	return bookedPayment{PaymentSnapshot: payment, Paid: paid}, err
}

func unpairPayments(ctx context.Context, k paymentKind, documentID int64, paymentID *int64) error {
	now := date.Now(ctx)
	kind := models.TodoUnpairedPayment
	_, err := db.Exec(ctx, fmt.Sprintf(`with released as (
 update bank_movements m set pairing_state = ?, %s = null, updated_at = ?
 from %s p where m.%s = p.id and p.%s = ? and (?::bigint is null or p.id = ?) and m.origin = ?
 returning m.id, m.account_id)
 insert into todos (account_id, kind, category, key, bank_movement_id, created_at, updated_at)
 select account_id, ?, ?, 'movement:' || id, id, ?, ? from released
 on conflict (account_id, key) do update set resolved_at = null, updated_at = excluded.updated_at`, k.matched, k.payments, k.matched, k.documentID),
		models.PairingUnpaired, now, documentID, paymentID, paymentID, models.MovementImport, kind, kind.Category(), now, now)
	return err
}

func removePayment(ctx context.Context, k paymentKind, documentID, paymentID int64) (bookedPayment, error) {
	if err := unpairPayments(ctx, k, documentID, &paymentID); err != nil {
		return bookedPayment{}, err
	}
	payment, err := db.Table(k.payments).WhereEq(k.documentID, documentID).WhereEq("id", paymentID).DeleteReturning[PaymentSnapshot](ctx)
	if db.IsNotFound(err) {
		return bookedPayment{}, errPaymentNotFound
	}
	if err != nil {
		return bookedPayment{}, err
	}
	paid, err := syncPaidAmount(ctx, k, documentID)
	return bookedPayment{PaymentSnapshot: payment, Paid: paid}, err
}

func clearPayments(ctx context.Context, k paymentKind, accountID, id int64, event models.EventName, refs EventRefs, values db.Values) error {
	if err := unpairPayments(ctx, k, id, nil); err != nil {
		return err
	}
	removed, err := db.Table(k.payments).WhereEq(k.documentID, id).DeleteReturning[[]PaymentSnapshot](ctx)
	if err != nil {
		return err
	}
	slices.SortFunc(removed, func(a, b PaymentSnapshot) int { return cmp.Compare(a.ID, b.ID) })
	refs.RemovedPayments = removed
	values["paid_on"], values["paid_amount"], values["updated_at"] = nil, db.Raw("round(0, scale(total))"), date.Now(ctx)
	if _, err := db.Table(k.documents).WhereEq("account_id", accountID).WhereEq("id", id).Update(ctx, values); err != nil {
		return err
	}
	return LogEvent(ctx, accountID, event, refs)
}

func paymentCompletionDate(ctx context.Context, k paymentKind, id int64, payable numeric.Decimal) (*date.Date, error) {
	type installment struct {
		PaidOn date.Date       `db:"paid_on"`
		Amount numeric.Decimal `db:"amount"`
	}
	rows, err := db.Table(k.payments).WhereEq(k.documentID, id).OrderBy("paid_on").OrderBy("id").Select("paid_on", "amount").Get[installment](ctx)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errPaymentNotFound
	}
	amounts := make([]num.Amount, len(rows))
	for j, r := range rows {
		amounts[j], err = money.ToAmount(r.Amount)
		if err != nil {
			return nil, err
		}
	}
	total, err := money.ToAmount(payable)
	if err != nil {
		return nil, err
	}
	index := documents.CoveringPayment(total, amounts)
	if index < 0 {
		return nil, nil
	}
	return &rows[index].PaidOn, nil
}

func syncPaidAmount(ctx context.Context, k paymentKind, id int64) (numeric.Decimal, error) {
	type paidRow struct {
		PaidAmount numeric.Decimal `db:"paid_amount"`
	}
	sums, err := db.Table(k.documents).WhereEq("id", id).Select("paid_amount").
		UpdateReturning[[]paidRow](ctx, db.Values{
		"paid_amount": db.Raw(fmt.Sprintf("coalesce((select sum(amount) from %s where %s = ?), round(0, scale(total)))", k.payments, k.documentID), id),
		"updated_at":  date.Now(ctx),
	})
	if err != nil || len(sums) == 0 {
		return numeric.Decimal{}, err
	}
	return sums[0].PaidAmount, nil
}

func paymentMovement(ctx context.Context, k paymentKind, accountID, paymentID int64, contactID, movementID *int64) error {
	if movementID != nil {
		return matchMovement(ctx, accountID, *movementID, contactID, db.Values{k.matched: paymentID, k.other: nil})
	}
	_, err := db.Exec(ctx, fmt.Sprintf(`insert into bank_movements (account_id, bank_account_id, origin, paid_on, amount, payment_reference, counterparty,
		contact_id, %[1]s, pairing_state, created_at, updated_at)
		select d.account_id, b.id, ?, p.paid_on, %[2]scoalesce(p.account_amount, p.amount), case when b.kind = ? then p.payment_reference end, d.%[3]s->>'name',
		d.contact_id, p.id, ?, ?, ?
		from %[4]s p join %[5]s d on d.id = p.%[6]s
		join bank_accounts b on b.id = p.bank_account_id and b.account_id = d.account_id and (b.currency = d.currency or p.account_amount is not null)
		where p.id = ? and d.account_id = ?`, k.movementColumn, k.sign, k.party, k.payments, k.documents, k.documentID),
		models.MovementPayment, models.BankAccountKindBank, models.PairingNone, date.Now(ctx), date.Now(ctx), paymentID, accountID)
	return err
}
