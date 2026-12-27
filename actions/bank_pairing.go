package actions

import (
	"context"
	"io"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
	"app/support/apierr"
	registry "app/support/documents"
	"app/support/money"
	"app/support/statements"
	"app/support/tax/country"
	"app/support/tax/decimal"
	"app/support/tax/documents"

	"github.com/invopop/gobl/num"
)

const statementPreviewRows = 10

const candidateLimit = 30

var (
	errNotBankAccount     = apierr.BadRequest("NOT_A_BANK_ACCOUNT", "A statement can be imported only into a bank account")
	errStatementEmpty     = apierr.BadRequest("STATEMENT_EMPTY", "The statement has no movements").On("file")
	errStatementConflict  = apierr.BadRequest("STATEMENT_ID_CONFLICT", "The bank reused a transaction ID. Check the statement before importing.").On("file")
	errLegacyOverlap      = apierr.BadRequest("STATEMENT_LEGACY_OVERLAP", "Some rows may match an older import. Check the account and import only new rows with bank transaction IDs.").On("file")
	errStatementCSV       = apierr.BadRequest("STATEMENT_INVALID_CSV", "Check the quotation marks in the CSV file").On("file")
	errStatementMapping   = apierr.BadRequest("STATEMENT_MAPPING", "Choose the statement's date and amount columns")
	errMovementResolved   = apierr.BadRequest("MOVEMENT_RESOLVED", "The payment is already resolved")
	errPairTargetRequired = apierr.BadRequest("PAIR_TARGET_REQUIRED", "Choose the document to pair the payment with")
	errPairDirection      = apierr.BadRequest("PAIR_DIRECTION", "The payment direction does not match the outstanding balance")
	errPairCurrency       = apierr.BadRequest("PAIR_CURRENCY", "The document is in another currency")
)

type StatementPreview struct {
	Format    models.StatementFormat     `json:"format"`
	Headers   []string                   `json:"headers"`
	Rows      [][]string                 `json:"rows"`
	Columns   statements.CsvColumns      `json:"columns"`
	Lines     []statements.StatementLine `json:"lines"`
	LineCount int                        `json:"line_count"`
}

type StatementResult struct {
	ID         int64                  `json:"id"`
	Format     models.StatementFormat `json:"format"`
	Imported   int                    `json:"imported"`
	Duplicates int                    `json:"duplicates"`
	Paired     int                    `json:"paired"`
	Unpaired   int                    `json:"unpaired"`
}

type PairingCandidate struct {
	Type             models.PaymentDocumentType `json:"type"`
	ID               int64                      `json:"id"`
	Number           string                     `json:"number"`
	Counterparty     string                     `json:"counterparty"`
	PaymentReference *string                    `json:"payment_reference"`
	Total            numeric.Decimal            `json:"total"`
	Remaining        numeric.Decimal            `json:"remaining"`
	Currency         string                     `json:"currency"`
	DueOn            *date.Date                 `json:"due_on"`
	Exact            bool                       `json:"exact"`
}

type pairTarget struct {
	ID        int64
	Remaining numeric.Decimal
}

func paymentMatch(m models.BankMovement, limit num.Amount, remaining numeric.Decimal) documents.PaymentMatch {
	return documents.PaymentMatch{Amount: money.MustAmount(m.Amount), Remaining: money.MustAmount(remaining), AdjustmentLimit: limit}
}

func paymentAdjustmentLimit(ctx context.Context, account models.BankAccount) (num.Amount, error) {
	if !account.PaymentAdjustment {
		return decimal.Zero(), nil
	}
	company, err := CompanyOf(ctx, account.AccountID)
	if err != nil {
		return decimal.Zero(), err
	}
	return adjustmentLimitIn(company.Country, account.Currency), nil
}

func adjustmentLimitIn(country, currency string) num.Amount {
	if a := CapabilitiesFor(country).PaymentAdjustment; a != nil && a.Currency == currency {
		return decimal.MustParse(a.Limit)
	}
	return decimal.Zero()
}

func pairableAccount(ctx context.Context, accountID, bankAccountID int64) (models.BankAccount, error) {
	a, err := Find[models.BankAccount](ctx, accountID, bankAccountID)
	if err != nil {
		return a, err
	}
	if a.Kind != models.BankAccountKindBank {
		return a, errNotBankAccount
	}
	return a, nil
}

func readStatement(upload *web.Upload) ([]byte, error) {
	file, err := upload.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}

func statementReference(ctx context.Context, raw string) (string, string) {
	rule := paymentReferenceOf(ctx)
	if rule.Pattern != "" {
		if !rule.Accepts(raw) {
			raw = ""
		}
		return strings.TrimLeft(raw, "0"), "ltrim(payment_reference, '0')"
	}
	return statements.FullReference(raw), `upper(regexp_replace(payment_reference,'[[:space:]]','','g'))`
}

func statementEntries(account models.BankAccount, text string) (models.StatementFormat, []statements.StatementLine, error) {
	destination := statements.Destination{Currency: account.Currency, IBAN: ValueOr(account.IBAN, "")}
	var format models.StatementFormat
	var lines []statements.StatementLine
	var err error
	switch {
	case statements.IsGPC(text):
		return models.StatementGpc, statements.ParseGPC(text), nil
	case strings.HasPrefix(strings.TrimSpace(text), "<"):
		format = models.StatementCAMT
		lines, err = statements.ParseCAMT(text, destination)
	case statements.IsMT940(text):
		format = models.StatementMT940
		lines, err = statements.ParseMT940(text, destination)
	default:
		return models.StatementCsv, nil, nil
	}
	if err != nil {
		return format, nil, apierr.BadRequest("STATEMENT_INVALID_BANK_FILE", "Check the statement format, account, currency and booked entries.").On("file")
	}
	return format, lines, nil
}

func checkStatementIDs(ctx context.Context, bankID int64, format models.StatementFormat, lines []statements.StatementLine) error {
	electronic := format == models.StatementCAMT || format == models.StatementMT940
	incoming := make(map[string]statements.StatementLine)
	var keys []string
	for _, line := range lines {
		if electronic || format == models.StatementCsv && strings.HasPrefix(line.ExternalID, "csv:") {
			if _, repeated := incoming[line.ExternalID]; repeated {
				return errStatementConflict
			}
			incoming[line.ExternalID] = line
			keys = append(keys, line.ExternalID)
		} else if line.LegacyFirstID != "" {
			keys = append(keys, line.LegacyFirstID)
		}
	}
	for chunk := range slices.Chunk(keys, 1000) {
		stored, err := db.Select[models.BankMovement](ctx, `select external_id, paid_on, amount, payment_reference, note, counterparty, counterparty_account
			from bank_movements where bank_account_id=? and external_id in (?)`, bankID, db.In(chunk))
		if err != nil {
			return err
		}
		for _, movement := range stored {
			line, found := incoming[*movement.ExternalID]
			if !found {
				return errLegacyOverlap
			}
			if movement.PaidOn != line.PaidOn || !movement.Amount.Equal(line.Amount) ||
				ValueOr(movement.PaymentReference, "") != ValueOr(line.PaymentReference, "") ||
				ValueOr(movement.Counterparty, "") != ValueOr(line.Counterparty, "") ||
				ValueOr(movement.CounterpartyAccount, "") != ValueOr(line.CounterpartyAccount, "") ||
				ValueOr(movement.Note, "") != ValueOr(line.Note, "") {
				return errStatementConflict
			}
		}
	}
	return nil
}

func PreviewStatement(ctx context.Context, accountID, bankAccountID int64, upload *web.Upload) (StatementPreview, error) {
	account, err := pairableAccount(ctx, accountID, bankAccountID)
	if err != nil {
		return StatementPreview{}, err
	}
	content, err := readStatement(upload)
	if err != nil {
		return StatementPreview{}, err
	}
	text := statements.Decode(content)
	format, lines, err := statementEntries(account, text)
	if err != nil {
		return StatementPreview{}, err
	}
	if format != models.StatementCsv {
		if err := checkStatementIDs(ctx, account.ID, format, lines); err != nil {
			return StatementPreview{}, err
		}
		return StatementPreview{
			Format: format, Headers: []string{}, Rows: [][]string{},
			Lines: append([]statements.StatementLine{}, lines[:min(len(lines), statementPreviewRows)]...), LineCount: len(lines),
		}, nil
	}
	headers, rows, err := statements.ParseCSV(text)
	if err != nil {
		return StatementPreview{}, errStatementCSV
	}
	if len(headers) == 0 {
		return StatementPreview{}, errStatementEmpty
	}
	return StatementPreview{
		Format: models.StatementCsv, Headers: headers, Rows: rows[:min(len(rows), statementPreviewRows)],
		Columns: statements.SuggestColumns(headers), Lines: []statements.StatementLine{}, LineCount: len(rows),
	}, nil
}

func missingColumns(columns statements.CsvColumns) map[string][]string {
	missing := map[string][]string{}
	if columns.Date == nil {
		missing["date_column"] = []string{"Choose the column with the date"}
	}
	if !columns.HasAmount() {
		missing["amount_column"] = []string{"Choose the column with the amount, or the credit and debit columns"}
	}
	return missing
}

func ImportStatement(ctx context.Context, accountID, bankAccountID int64, upload *web.Upload, columns statements.CsvColumns) (StatementResult, error) {
	content, err := readStatement(upload)
	if err != nil {
		return StatementResult{}, err
	}
	return ImportStatementData(ctx, accountID, bankAccountID, fileName(upload), content, columns)
}

func ImportStatementData(ctx context.Context, accountID, bankAccountID int64, name string, content []byte, columns statements.CsvColumns) (StatementResult, error) {
	account, err := pairableAccount(ctx, accountID, bankAccountID)
	if err != nil {
		return StatementResult{}, err
	}
	text := statements.Decode(content)
	format, lines, err := statementEntries(account, text)
	if err != nil {
		return StatementResult{}, err
	}
	result := StatementResult{Format: format}
	if format == models.StatementCsv {
		if missing := missingColumns(columns); len(missing) > 0 {
			return StatementResult{}, errStatementMapping.With("errors", missing)
		}
		_, rows, err := statements.ParseCSV(text)
		if err != nil {
			return StatementResult{}, errStatementCSV
		}
		if paymentReferenceOf(ctx).Pattern != "" {
			lines, err = statements.CsvLines(rows, columns)
		} else {
			lines, err = statements.CSVWithReferences(rows, columns, statements.FullReference)
		}
		if err != nil {
			return StatementResult{}, apierr.BadRequest("STATEMENT_INVALID_AMOUNT", err.Error()).On("file")
		}
	}
	if len(lines) == 0 {
		return StatementResult{}, errStatementEmpty
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		original := account
		account, err := findForUpdate[models.BankAccount](ctx, accountID, original.ID)
		if err != nil {
			return err
		}
		if account.Kind != models.BankAccountKindBank || original.Currency != account.Currency || ValueOr(original.IBAN, "") != ValueOr(account.IBAN, "") {
			return apierr.BadRequest("STATEMENT_INVALID_BANK_FILE", "Check the destination account and currency.").On("file")
		}
		if err := checkStatementIDs(ctx, account.ID, format, lines); err != nil {
			return err
		}
		now := date.Now(ctx)
		statement := models.BankStatement{AccountID: accountID, BankAccountID: account.ID, Format: result.Format, FileName: name}
		if err := model.Create(ctx, &statement); err != nil {
			return err
		}
		result.ID = statement.ID
		var inserted []models.BankMovement
		for _, l := range lines {
			if !money.FitsCurrency(l.Amount, account.Currency) {
				return apierr.BadRequest("STATEMENT_INVALID_AMOUNT", "The amount exceeds the precision of the bank account currency.").On("file")
			}
			l.Amount = money.WithPrecision(l.Amount, account.Currency)
			rows, err := db.Select[models.BankMovement](ctx, `insert into bank_movements (account_id, bank_account_id, origin, paid_on, amount,
				payment_reference, note, counterparty, counterparty_account, statement_id, external_id, pairing_state, created_at, updated_at)
				values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
 on conflict (bank_account_id, external_id) do nothing returning *`,
				accountID, account.ID, models.MovementImport, l.PaidOn, l.Amount, l.PaymentReference, l.Note, l.Counterparty,
				l.CounterpartyAccount, statement.ID, l.ExternalID, models.PairingNone, now, now)
			if err != nil {
				return err
			}
			inserted = append(inserted, rows...)
		}
		slices.SortStableFunc(inserted, func(a, b models.BankMovement) int {
			if c := strings.Compare(a.PaidOn.String(), b.PaidOn.String()); c != 0 {
				return c
			}
			return int(a.ID - b.ID)
		})
		for _, m := range inserted {
			state, err := autoPair(ctx, accountID, m, account)
			if err != nil {
				return err
			}
			switch state {
			case models.PairingPaired:
				result.Paired++
			case models.PairingUnpaired:
				result.Unpaired++
			}
		}
		result.Imported, result.Duplicates = len(inserted), len(lines)-len(inserted)
		err = model.Update(ctx, &statement, db.Values{
			"imported": result.Imported, "duplicates": result.Duplicates, "paired": result.Paired, "unpaired": result.Unpaired,
		})
		if err != nil {
			return err
		}
		return statementEvent(ctx, accountID, account, result)
	})
	return result, err
}

func fileName(upload *web.Upload) string {
	if upload.Name == "" {
		return "statement"
	}
	return upload.Name
}

func autoPair(ctx context.Context, accountID int64, m models.BankMovement, account models.BankAccount) (models.PairingState, error) {
	enabled := account.ExpensePairing
	if m.Incoming() {
		enabled = account.Pairing
	}
	if !enabled {
		return models.PairingNone, nil
	}
	target, err := matchTarget(ctx, accountID, m, account)
	if err != nil {
		return "", err
	}
	if _, usesPaymentQuotes := country.Capability[country.PaymentExchangeRates](registry.Registry(), currentCountry(ctx)); target != nil && usesPaymentQuotes && account.Currency != CountryCurrency(currentCountry(ctx)) {
		_, err := model.Query[models.ExchangeRate]().WhereEq("account_id", accountID).WhereEq("currency", account.Currency).WhereRaw("valid_from is null or ? between valid_from and valid_until", m.PaidOn).SharedLock().First(ctx)
		if db.IsNotFound(err) {
			target = nil
		} else if err != nil {
			return "", err
		}
	}
	if target != nil {
		return models.PairingPaired, applyPairing(ctx, accountID, m, account, target.ID, nil)
	}
	if err = model.Update(ctx, &m, db.Values{"pairing_state": models.PairingUnpaired}); err != nil {
		return "", err
	}
	return models.PairingUnpaired, raiseTodo(ctx, accountID, models.TodoUnpairedPayment, "movement:"+strconv.FormatInt(m.ID, 10), todoRefs{bankMovementID: &m.ID})
}

func matchTarget(ctx context.Context, accountID int64, m models.BankMovement, account models.BankAccount) (*pairTarget, error) {
	reference, column := statementReference(ctx, ValueOr(m.PaymentReference, ""))
	if reference == "" {
		return nil, nil
	}
	open := openSideOf(m)
	args := []any{accountID, account.Currency}
	args = append(args, open.args...)
	rows, err := db.Select[pairTarget](ctx, "select id, remaining from "+open.table+
		" where account_id = ? and currency = ? and "+open.where+" and "+column+" = ? order by id for update", append(args, reference)...)
	if err != nil {
		return nil, err
	}
	limit, err := paymentAdjustmentLimit(ctx, account)
	if err != nil {
		return nil, err
	}
	var hit *pairTarget
	for _, r := range rows {
		if !paymentMatch(m, limit, r.Remaining).Matches() {
			continue
		}
		if hit != nil {
			return nil, nil
		}
		hit = &r
	}
	return hit, nil
}

type openDocuments struct {
	typ    models.PaymentDocumentType
	table  string
	party  string
	search []string
	where  string
	args   []any
}

var (
	openInvoices = openDocuments{
		typ: models.PaymentDocumentInvoice, table: "invoices", party: "client",
		search: []string{"number", "payment_reference", "client->>'name'"},
		where:  "status in (?) and draft = false and deleted_at is null and remaining > 0",
		args:   []any{db.In(models.UnpaidInvoiceStatuses)},
	}
	openExpenses = openDocuments{
		typ: models.PaymentDocumentExpense, table: "expenses", party: "supplier",
		search: []string{"number", "payment_reference", "original_number", "supplier->>'name'"},
		where:  "status = ? and draft = false and deleted_at is null and remaining > 0",
		args:   []any{models.ExpenseOpen},
	}
)

func openSideOf(m models.BankMovement) openDocuments {
	if m.Incoming() {
		return openInvoices
	}
	return openExpenses
}

func applyPairing(ctx context.Context, accountID int64, m models.BankMovement, account models.BankAccount, id int64, localAmount *numeric.Decimal) error {
	limit, err := paymentAdjustmentLimit(ctx, account)
	if err != nil {
		return err
	}
	if m.Incoming() {
		i, err := findForUpdate[models.Invoice](ctx, accountID, id)
		if err != nil {
			return err
		}
		if i.Currency != account.Currency {
			return errPairCurrency
		}
		if i.Remaining.Sign() <= 0 {
			return errPairDirection
		}
		payment := paymentMatch(m, limit, i.Remaining)
		full := payment.Covers()
		return recordPayment(ctx, i, InvoicePaymentForm{
			PaidOn: sent(m.PaidOn), Amount: sent(money.FromAmount(payment.Amount.Abs())), MarkAsPaid: &full, PaymentReference: m.PaymentReference,
			BankAccountID: &m.BankAccountID, BankMovementID: &m.ID, LocalAmount: localAmount,
		})
	}
	e, err := findForUpdate[models.Expense](ctx, accountID, id)
	if err != nil {
		return err
	}
	if e.Currency != account.Currency {
		return errPairCurrency
	}
	if e.Remaining.Sign() <= 0 {
		return errPairDirection
	}
	payment := paymentMatch(m, limit, e.Remaining)
	full := payment.Covers()
	_, err = addExpensePayment(ctx, e, ExpensePaymentForm{
		PaidOn: sent(m.PaidOn), Amount: sent(money.FromAmount(payment.Amount.Abs())), MarkAsPaid: &full, PaymentReference: m.PaymentReference,
		BankAccountID: &m.BankAccountID, BankMovementID: &m.ID, LocalAmount: localAmount,
	})
	return err
}

type UnpairedFilters struct {
	Direction models.PaymentDirection `json:"direction,omitempty"`
}

func onlyUnpairedMovements(q *db.Query) *db.Query {
	return q.WhereEq("bank_movements.origin", models.MovementImport).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereEq("bank_movements.pairing_state", models.PairingUnpaired).OrWhereGroup(func(q *db.Query) *db.Query {
				return q.WhereEq("bank_movements.pairing_state", models.PairingPaired).
					WhereNull("bank_movements.matched_invoice_payment_id").WhereNull("bank_movements.matched_expense_payment_id")
			})
		})
}

func UnpairedMovements(ctx context.Context, accountID int64, direction models.PaymentDirection) ([]Movement, error) {
	return movements(ctx, accountID, func(q *db.Query) *db.Query {
		return onlyUnpairedMovements(q).
			When(direction == models.PaymentIncoming, func(q *db.Query) *db.Query { return q.WhereGt("bank_movements.amount", 0) }).
			When(direction == models.PaymentOutgoing, func(q *db.Query) *db.Query { return q.WhereLt("bank_movements.amount", 0) })
	})
}

func unpairedMovement(ctx context.Context, accountID, id int64, lock bool) (models.BankMovement, models.BankAccount, error) {
	query := model.Query[models.BankMovement]().Scope(models.InAccount[models.BankMovement](accountID))
	if lock {
		query = query.LockForUpdate()
	}
	m, err := query.Find(ctx, id)
	if err != nil {
		return m, models.BankAccount{}, notFound[models.BankMovement](err)
	}
	if !m.Unpaired() {
		return m, models.BankAccount{}, errMovementResolved
	}
	a, err := Find[models.BankAccount](ctx, accountID, m.BankAccountID)
	return m, a, err
}

type candidateRow struct {
	PairingCandidate
	SameVs bool `db:"same_vs"`
}

func PairingCandidates(ctx context.Context, accountID, id int64, q string) ([]PairingCandidate, error) {
	m, account, err := unpairedMovement(ctx, accountID, id, false)
	if err != nil {
		return nil, err
	}
	reference, column := statementReference(ctx, ValueOr(m.PaymentReference, ""))
	sameVs := `(? <> '' and coalesce(` + column + `, '') = ?)`
	diff := `abs(remaining - abs(?::numeric))`

	open := openSideOf(m)
	args := []any{open.typ, reference, reference, accountID, account.Currency}
	args = append(args, open.args...)
	query := `select ?::text as type, id, coalesce(number, '') as number, coalesce(` + open.party + `->>'name', '') as counterparty, payment_reference,
		total, remaining, currency, due_on, ` + sameVs + ` as same_vs from ` + open.table + `
		where account_id = ? and currency = ? and ` + open.where
	if q != "" {
		matches := make([]string, len(open.search))
		for i, column := range open.search {
			matches[i] = column + " ilike ?"
			args = append(args, models.Containing(q))
		}
		query += " and (" + strings.Join(matches, " or ") + ")"
	}
	query += ` order by same_vs desc, ` + diff + `, due_on nulls last, id limit ?`
	rows, err := db.Select[candidateRow](ctx, query, append(args, m.Amount, candidateLimit)...)
	if err != nil {
		return nil, err
	}
	limit, err := paymentAdjustmentLimit(ctx, account)
	if err != nil {
		return nil, err
	}
	list := make([]PairingCandidate, 0, len(rows))
	for _, r := range rows {
		r.Exact = r.SameVs && paymentMatch(m, limit, r.Remaining).Matches()
		list = append(list, r.PairingCandidate)
	}
	return list, nil
}

type PairingForm struct {
	LocalAmount *numeric.Decimal `json:"local_amount,omitempty"`
	InvoiceID   *int64           `json:"invoice_id,omitempty"`
	ExpenseID   *int64           `json:"expense_id,omitempty"`
}

func PairMovement(ctx context.Context, accountID, id int64, f PairingForm) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		m, account, err := unpairedMovement(ctx, accountID, id, true)
		if err != nil {
			return err
		}
		target, field := f.InvoiceID, "invoice_id"
		if !m.Incoming() {
			target, field = f.ExpenseID, "expense_id"
		}
		if target == nil {
			return errPairTargetRequired.On(field)
		}
		if err := applyPairing(ctx, accountID, m, account, *target, f.LocalAmount); err != nil {
			return err
		}
		return resolveMovementTodos(ctx, m.ID)
	})
}

func DismissMovement(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		m, _, err := unpairedMovement(ctx, accountID, id, true)
		if err != nil {
			return err
		}
		err = model.Update(ctx, &m, db.Values{
			"pairing_state": models.PairingDismissed, "matched_invoice_payment_id": nil, "matched_expense_payment_id": nil,
		})
		if err != nil {
			return err
		}
		return resolveMovementTodos(ctx, m.ID)
	})
}
