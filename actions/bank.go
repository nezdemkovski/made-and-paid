package actions

import (
	"context"
	"regexp"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"golang.org/x/text/unicode/norm"

	"app/models"
	"app/support/apierr"
	"app/support/money"
	"app/support/spreadsheet"
)

var (
	ErrMovementNotFound   = apierr.NotFound("MOVEMENT_NOT_FOUND", "Movement not found")
	errBalancePrecision   = apierr.BadRequest("BALANCE_PRECISION_INVALID", "Use the number of decimal places supported by this currency.").On("initial_balance")
	errMovementPrecision  = apierr.BadRequest("MOVEMENT_PRECISION_INVALID", "Use the number of decimal places supported by this currency.").On("amount")
	errAmountZero         = apierr.BadRequest("AMOUNT_ZERO", "The amount must not be zero").On("amount")
	errMovementNotManual  = apierr.BadRequest("MOVEMENT_NOT_MANUAL", "Only a movement entered by hand can be changed")
	ErrAccountHasPayments = apierr.BadRequest("ACCOUNT_HAS_PAYMENTS", "The account has payments, so its currency cannot change").On("currency")
	errDefaultDeactivated = apierr.BadRequest("BANK_ACCOUNT_DEFAULT", "The default account cannot be deactivated").On("active")
	errAdjustmentAbsent   = apierr.BadRequest("PAYMENT_ADJUSTMENT_UNAVAILABLE", "Small payment differences are not available for this account’s currency in your company’s country").On("payment_adjustment")
	errNotCashRegister    = apierr.BadRequest("NOT_A_CASH_ACCOUNT", "This is not a cash register")
)

type LedgerAccount struct {
	models.BankAccount
	Balance        numeric.Decimal `json:"balance"`
	MovementCount  int             `json:"movement_count"`
	CurrencyLocked bool            `json:"currency_locked"`
	Deletable      bool            `json:"deletable"`
}

type MovementDocument struct {
	Type   models.PaymentDocumentType `json:"type"`
	ID     int64                      `json:"id"`
	Number string                     `json:"number"`
}

type Movement struct {
	ID                  int64                  `json:"id"`
	BankAccountID       int64                  `json:"bank_account_id"`
	BankAccountName     string                 `json:"bank_account_name"`
	Kind                models.BankAccountKind `json:"kind"`
	Currency            string                 `json:"currency"`
	Origin              models.MovementOrigin  `json:"origin"`
	PaidOn              date.Date              `json:"paid_on"`
	Amount              numeric.Decimal        `json:"amount"`
	PaymentReference    *string                `json:"payment_reference"`
	Note                *string                `json:"note"`
	Counterparty        *string                `json:"counterparty"`
	CounterpartyAccount *string                `json:"counterparty_account"`
	PairingState        models.PairingState    `json:"pairing_state"`
	Unpaired            bool                   `json:"unpaired"`
	ContactID           *int64                 `json:"contact_id"`
	ContactName         *string                `json:"contact_name"`
	Document            *MovementDocument      `json:"document"`
}

type MovementForm struct {
	PaidOn           date.Date       `json:"paid_on"`
	Amount           numeric.Decimal `json:"amount"`
	PaymentReference *string         `json:"payment_reference,omitempty"`
	Note             *string         `json:"note,omitempty"`
}

func (f *MovementForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PaidOn, rule.Required),
		rule.Field(&f.Amount, rule.Required),
		rule.Field(&f.PaymentReference, paymentReferenceLength),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

type movementRow struct {
	models.BankMovement
	BankAccountName string                 `db:"bank_account_name"`
	Kind            models.BankAccountKind `db:"kind"`
	Currency        string                 `db:"currency"`
	ContactName     *string                `db:"contact_name"`
	InvoiceID       *int64                 `db:"invoice_id"`
	InvoiceNumber   *string                `db:"invoice_number"`
	ExpenseID       *int64                 `db:"expense_id"`
	ExpenseNumber   *string                `db:"expense_number"`
}

func (r movementRow) view() Movement {
	m := Movement{
		ID: r.ID, BankAccountID: r.BankAccountID, BankAccountName: r.BankAccountName, Kind: r.Kind, Currency: r.Currency,
		Origin: r.Origin, PaidOn: r.PaidOn, Amount: r.Amount, PaymentReference: r.PaymentReference, Note: r.Note,
		Counterparty: r.Counterparty, CounterpartyAccount: r.CounterpartyAccount, PairingState: r.PairingState,
		Unpaired: r.Unpaired(), ContactID: r.ContactID, ContactName: r.ContactName,
	}
	switch {
	case r.InvoiceID != nil:
		m.Document = &MovementDocument{Type: models.PaymentDocumentInvoice, ID: *r.InvoiceID, Number: ValueOr(r.InvoiceNumber, "")}
	case r.ExpenseID != nil:
		m.Document = &MovementDocument{Type: models.PaymentDocumentExpense, ID: *r.ExpenseID, Number: ValueOr(r.ExpenseNumber, "")}
	}
	return m
}

func movements(ctx context.Context, accountID int64, scope func(*db.Query) *db.Query) ([]Movement, error) {
	rows, err := db.Table("bank_movements").
		Join("bank_accounts", "bank_accounts.id", "=", "bank_movements.bank_account_id").
		LeftJoin("contacts", "contacts.id", "=", "bank_movements.contact_id").
		LeftJoinOn("invoice_payments", func(q *db.Query) *db.Query {
			return q.WhereRaw("invoice_payments.id = coalesce(bank_movements.invoice_payment_id, bank_movements.matched_invoice_payment_id)")
		}).
		LeftJoin("invoices", "invoices.id", "=", "invoice_payments.invoice_id").
		LeftJoinOn("expense_payments", func(q *db.Query) *db.Query {
			return q.WhereRaw("expense_payments.id = coalesce(bank_movements.expense_payment_id, bank_movements.matched_expense_payment_id)")
		}).
		LeftJoin("expenses", "expenses.id", "=", "expense_payments.expense_id").
		Select("bank_movements.*", "bank_accounts.name as bank_account_name", "bank_accounts.kind", "bank_accounts.currency",
			"contacts.name as contact_name", "invoices.id as invoice_id", "invoices.number as invoice_number",
			"expenses.id as expense_id", "expenses.number as expense_number").
		WhereEq("bank_movements.account_id", accountID).Scope(scope).
		OrderByDesc("bank_movements.paid_on").OrderByDesc("bank_movements.id").
		Get[movementRow](ctx)
	if err != nil {
		return nil, err
	}
	list := make([]Movement, 0, len(rows))
	for _, r := range rows {
		list = append(list, r.view())
	}
	return list, nil
}

func MovementOf(ctx context.Context, accountID, id int64) (Movement, error) {
	list, err := movements(ctx, accountID, func(q *db.Query) *db.Query { return q.WhereEq("bank_movements.id", id) })
	if err != nil {
		return Movement{}, err
	}
	if len(list) == 0 {
		return Movement{}, ErrMovementNotFound
	}
	return list[0], nil
}

func RecentLedgerMovements(ctx context.Context, accountID int64, perAccount int) ([]Movement, error) {
	return movements(ctx, accountID, func(q *db.Query) *db.Query {
		return q.WhereRaw(`bank_movements.id in (
			select recent.id from bank_accounts a
			cross join lateral (
				select m.id from bank_movements m
				where m.bank_account_id = a.id and m.account_id = a.account_id
				order by m.paid_on desc, m.id desc limit ?
			) recent where a.account_id = ?
		)`, perAccount, accountID).
			OrderByDesc("bank_accounts.kind").OrderByDesc("bank_accounts.active").
			OrderByDesc("bank_accounts.is_default").OrderBy("bank_accounts.id")
	})
}

func LedgerMovements(ctx context.Context, accountID, bankAccountID int64, from, to *date.Date) ([]Movement, error) {
	return movements(ctx, accountID, func(q *db.Query) *db.Query {
		return q.WhereEq("bank_movements.bank_account_id", bankAccountID).
			When(from != nil, func(q *db.Query) *db.Query { return q.WhereGe("bank_movements.paid_on", *from) }).
			When(to != nil, func(q *db.Query) *db.Query { return q.WhereLe("bank_movements.paid_on", *to) })
	})
}

func OpenCashRegister(ctx context.Context, company models.Company) error {
	has, err := model.Query[models.BankAccount]().WhereEq("account_id", company.AccountID).WhereEq("kind", models.BankAccountKindCash).Exists(ctx)
	if err != nil || has {
		return err
	}
	name := defaultsFor(company.Country).CashRegisterName

	currency := CountryCurrency(company.Country)
	return model.Create(ctx, &models.BankAccount{
		AccountID: company.AccountID, Name: name, Currency: currency,
		InitialBalance: zeroBalance(currency),
		Kind:           models.BankAccountKindCash, BalanceVisibility: models.BalanceDoNotRecord, Pairing: true, Active: true,
	})
}

type ledgerUsage struct {
	BankAccountID int64           `db:"bank_account_id"`
	Balance       numeric.Decimal `db:"balance"`
	Movements     int             `db:"movements"`
	Invoices      int             `db:"invoices"`
}

func LedgerAccountsOf(ctx context.Context, accountID int64) ([]LedgerAccount, error) {
	accounts, err := model.Query[models.BankAccount]().WhereEq("account_id", accountID).
		OrderByDesc("kind").OrderByDesc("active").OrderByDesc("is_default").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	return withLedgerUsage(ctx, accountID, accounts)
}

type BankAccountListItem struct {
	models.BankAccount
	CurrencyLocked bool `json:"currency_locked"`
	Deletable      bool `json:"deletable"`
}

func BankAccountListOf(ctx context.Context, accountID int64) ([]BankAccountListItem, error) {
	accounts, err := ActiveBankAccounts(ctx, accountID)
	if err != nil {
		return nil, err
	}
	ledger, err := withLedgerUsage(ctx, accountID, accounts)
	if err != nil {
		return nil, err
	}
	out := make([]BankAccountListItem, 0, len(ledger))
	for _, a := range ledger {
		out = append(out, BankAccountListItem{BankAccount: a.BankAccount, CurrencyLocked: a.CurrencyLocked, Deletable: a.Deletable})
	}
	return out, nil
}

func withLedgerUsage(ctx context.Context, accountID int64, accounts []models.BankAccount) ([]LedgerAccount, error) {
	if len(accounts) == 0 {
		return []LedgerAccount{}, nil
	}
	usage, err := db.Select[ledgerUsage](ctx, `select b.id as bank_account_id, b.initial_balance + coalesce(sum(m.amount), 0) as balance,
		count(m.id) as movements, (select count(*) from invoices i where i.bank_account_id = b.id) as invoices
		from bank_accounts b left join bank_movements m on m.bank_account_id = b.id where b.account_id = ? and b.id in (?) group by b.id`,
		accountID, db.In(idsOf(accounts, func(a models.BankAccount) int64 { return a.ID })))
	if err != nil {
		return nil, err
	}
	byID := map[int64]ledgerUsage{}
	for _, u := range usage {
		byID[u.BankAccountID] = u
	}
	list := make([]LedgerAccount, 0, len(accounts))
	for _, a := range accounts {
		u := byID[a.ID]
		list = append(list, LedgerAccount{
			BankAccount: a, Balance: u.Balance, MovementCount: u.Movements, CurrencyLocked: u.Movements > 0,
			Deletable: !a.IsDefault && u.Movements == 0 && u.Invoices == 0,
		})
	}
	return list, nil
}

func LedgerAccountOf(ctx context.Context, account models.BankAccount) (LedgerAccount, error) {
	list, err := withLedgerUsage(ctx, account.AccountID, []models.BankAccount{account})
	if err != nil {
		return LedgerAccount{}, err
	}
	return list[0], nil
}

func BankAccountUsage(ctx context.Context, bankAccountID int64) (movements, invoices int, err error) {
	usage, err := db.Select[ledgerUsage](ctx, `select (select count(*) from bank_movements where bank_account_id = ?) as movements,
		(select count(*) from invoices where bank_account_id = ?) as invoices`, bankAccountID, bankAccountID)
	if err != nil {
		return 0, 0, err
	}
	return usage[0].Movements, usage[0].Invoices, nil
}

func openingBalance(amount numeric.Decimal, currency string) (numeric.Decimal, error) {
	if !money.FitsCurrency(amount, currency) {
		return numeric.Decimal{}, errBalancePrecision
	}
	return money.WithPrecision(amount, currency), nil
}

func RefuseCurrencyChange(ctx context.Context, a models.BankAccount, currency string) error {
	if currency == "" || currency == a.Currency {
		return nil
	}
	moves, _, err := BankAccountUsage(ctx, a.ID)
	if err != nil {
		return err
	}
	if moves > 0 {
		return ErrAccountHasPayments
	}
	return nil
}

type LedgerAccountForm struct {
	Name              validation.Sometimes[string]                   `json:"name,omitzero"`
	Currency          validation.Sometimes[string]                   `json:"currency,omitzero" transform:"uppercase"`
	InitialBalance    validation.Sometimes[numeric.Decimal]          `json:"initial_balance,omitzero"`
	BalanceVisibility validation.Sometimes[models.BalanceVisibility] `json:"balance_visibility,omitzero"`
	Pairing           validation.Sometimes[bool]                     `json:"pairing,omitzero"`
	ExpensePairing    validation.Sometimes[bool]                     `json:"expense_pairing,omitzero"`
	PaymentAdjustment validation.Sometimes[bool]                     `json:"payment_adjustment,omitzero"`
	Active            validation.Sometimes[bool]                     `json:"active,omitzero"`
}

func (f *LedgerAccountForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Currency, rule.Required, rule.Func(ValidCurrency)),
		rule.Field(&f.InitialBalance, rule.Required),
		rule.Field(&f.BalanceVisibility, rule.Required, rule.In(models.BalanceVisibilities...)),
	)
}

func UpdateLedgerAccount(ctx context.Context, accountID, id int64, f LedgerAccountForm) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		a, err := findForUpdate[models.BankAccount](ctx, accountID, id)
		if err != nil {
			return err
		}
		if active, ok := f.Active.Get(); ok && !active && a.IsDefault {
			return errDefaultDeactivated
		}
		currency := orStored(f.Currency, a.Currency)
		if err := RefuseCurrencyChange(ctx, a, currency); err != nil {
			return err
		}
		balance, err := openingBalance(orStored(f.InitialBalance, a.InitialBalance), currency)
		if err != nil {
			return err
		}
		if adjust, ok := f.PaymentAdjustment.Get(); ok && adjust {
			company, err := CompanyOf(ctx, accountID)
			if err != nil {
				return err
			}
			if adjustmentLimitIn(company.Country, currency).IsZero() {
				return errAdjustmentAbsent
			}
		}
		return model.Update(ctx, &a, db.Values{
			"name": f.Name, "currency": f.Currency, "initial_balance": balance, "balance_visibility": f.BalanceVisibility,
			"pairing": f.Pairing, "expense_pairing": f.ExpensePairing, "payment_adjustment": f.PaymentAdjustment, "active": f.Active,
		})
	})
}

type CashRegisterForm struct {
	Name           string           `json:"name"`
	Currency       string           `json:"currency" transform:"uppercase"`
	InitialBalance *numeric.Decimal `json:"initial_balance,omitempty"`
}

func (f *CashRegisterForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Currency, rule.Required, rule.Func(ValidCurrency)),
	)
}

func StoreCashRegister(ctx context.Context, accountID int64, f CashRegisterForm) (int64, error) {
	a := models.BankAccount{
		AccountID: accountID, Name: f.Name, Currency: f.Currency, Kind: models.BankAccountKindCash,
		BalanceVisibility: models.BalanceDoNotRecord, Pairing: true, Active: true,
	}
	balance, err := openingBalance(ValueOr(f.InitialBalance, numeric.Decimal{}), f.Currency)
	if err != nil {
		return 0, err
	}
	a.InitialBalance = balance
	err = model.Create(ctx, &a)
	return a.ID, err
}

func DeleteCashRegister(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		a, err := Find[models.BankAccount](ctx, accountID, id)
		if err != nil {
			return err
		}
		if a.Kind != models.BankAccountKindCash {
			return errNotCashRegister
		}
		moves, _, err := BankAccountUsage(ctx, a.ID)
		if err != nil {
			return err
		}
		if moves > 0 {
			return ErrAccountHasPayments
		}
		err = model.Delete(ctx, &a)
		return err
	})
}

func movementValues(a models.BankAccount, f MovementForm) (db.Values, error) {
	if f.Amount.IsZero() {
		return nil, errAmountZero
	}
	if !money.FitsCurrency(f.Amount, a.Currency) {
		return nil, errMovementPrecision
	}
	values := db.Values{"paid_on": f.PaidOn, "amount": money.WithPrecision(f.Amount, a.Currency), "note": f.Note, "payment_reference": nil}
	if a.Kind == models.BankAccountKindBank {
		values["payment_reference"] = f.PaymentReference
	}
	return values, nil
}

func StoreMovement(ctx context.Context, accountID, bankAccountID int64, f MovementForm) (int64, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		a, err := findForUpdate[models.BankAccount](ctx, accountID, bankAccountID)
		if err != nil {
			return 0, err
		}
		values, err := movementValues(a, f)
		if err != nil {
			return 0, err
		}
		now := date.Now(ctx)
		values["account_id"], values["bank_account_id"], values["origin"], values["pairing_state"] = accountID, a.ID, models.MovementManual, models.PairingNone
		values["created_at"], values["updated_at"] = now, now
		return db.Table("bank_movements").InsertGetID(ctx, values)
	})
}

func manualMovement(ctx context.Context, accountID, id int64) (models.BankMovement, error) {
	m, err := Find[models.BankMovement](ctx, accountID, id)
	if err != nil {
		return m, err
	}
	if m.Origin != models.MovementManual {
		return m, errMovementNotManual
	}
	return m, nil
}

func UpdateMovement(ctx context.Context, accountID, id int64, f MovementForm) error {
	m, err := manualMovement(ctx, accountID, id)
	if err != nil {
		return err
	}
	a, err := Find[models.BankAccount](ctx, accountID, m.BankAccountID)
	if err != nil {
		return err
	}
	values, err := movementValues(a, f)
	if err != nil {
		return err
	}
	values["updated_at"] = date.Now(ctx)
	_, err = db.Table("bank_movements").WhereEq("id", m.ID).Update(ctx, values)
	return err
}

func DeleteMovement(ctx context.Context, accountID, id int64) error {
	m, err := manualMovement(ctx, accountID, id)
	if err != nil {
		return err
	}
	err = model.Delete(ctx, &m)
	return err
}

func matchMovement(ctx context.Context, accountID, movementID int64, contactID *int64, matched db.Values) error {
	matched["pairing_state"], matched["contact_id"] = models.PairingPaired, contactID
	_, err := model.Query[models.BankMovement]().WhereEq("account_id", accountID).WhereEq("id", movementID).Update(ctx, matched)
	return err
}

var fileNameJunk = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)

func LedgerCsv(ctx context.Context, accountID, id int64, from, to *date.Date) (string, string, error) {
	account, err := Find[models.BankAccount](ctx, accountID, id)
	if err != nil {
		return "", "", err
	}
	list, err := LedgerMovements(ctx, accountID, id, from, to)
	if err != nil {
		return "", "", err
	}
	ctx, err = withPersonalLanguage(ctx)
	if err != nil {
		return "", "", err
	}
	language := noticeLanguage(ctx)
	rows := [][]spreadsheet.Cell{columnHeader(language, "",
		"paymentDate", "amount", "currency", "source", paymentReferenceColumn(ctx), "counterparty", "counterpartyAccount", "note",
	)}
	for _, m := range slices.Backward(list) {
		source := language.T("exports.bank.transaction")
		if m.Document != nil {
			source = m.Document.Number
		}
		counterparty := m.ContactName
		if counterparty == nil {
			counterparty = m.Counterparty
		}
		rows = append(rows, []spreadsheet.Cell{
			spreadsheet.Text(m.PaidOn.String()), spreadsheet.Number(m.Amount.String()), spreadsheet.Text(m.Currency), spreadsheet.Text(source),
			spreadsheet.OptionalText(m.PaymentReference), spreadsheet.OptionalText(counterparty), spreadsheet.OptionalText(m.CounterpartyAccount),
			spreadsheet.OptionalText(m.Note),
		})
	}
	name := account.Name + "-" + dayOr(from, language.T("exports.bank.start")) + "-" + dayOr(to, language.T("exports.bank.today")) + ".csv"
	return fileNameJunk.ReplaceAllString(norm.NFD.String(name), "-"), string(spreadsheet.CSV(rows, csvFormat(ctx))), nil
}

func dayOr(d *date.Date, fallback string) string {
	if d == nil {
		return fallback
	}
	return d.String()
}

type LedgerFilters struct {
	From *date.Date `json:"from,omitempty"`
	To   *date.Date `json:"to,omitempty"`
}
