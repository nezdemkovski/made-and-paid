package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
)

const (
	dealReminderKey     = "'deal-step:' || s.id || ':' || s.due_on"
	expenseReminderDays = 3
	expenseReminderKey  = "'expense-due:' || e.id || ':' || e.due_on"
	todosShown          = 300
)

var ErrTodoNotFound = apierr.NotFound("TODO_NOT_FOUND", "Notification not found")

type TodoQuery struct {
	Category   models.TodoCategory     `json:"category,omitempty"`
	Direction  models.PaymentDirection `json:"direction,omitempty"`
	Completion models.TodoCompletion   `json:"completion,omitempty"`
	Since      *time.Time              `json:"since,omitempty"`
}

func (q *TodoQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Category, rule.In(models.TodoCategories...)),
		rule.Field(&q.Direction, rule.In(models.PaymentDirections...)),
		rule.Field(&q.Completion, rule.In(models.TodoCompletions...)),
	)
}

type ResolvedTodosForm struct {
	Category models.TodoCategory `json:"category,omitempty"`
}

func (f *ResolvedTodosForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Category, rule.In(models.TodoCategories...)))
}

type TodoView struct {
	CanResolve bool `json:"can_resolve"`
	models.TodoRow
	CreatedAs *models.RecurringExpenseResult `json:"created_as"`
	Movement  *Movement                      `json:"movement"`
}

type todoRefs struct {
	detail             *string
	bankMovementID     *int64
	invoiceID          *int64
	expenseID          *int64
	expenseGeneratorID *int64
}

func visibleTodoKinds(ctx context.Context, accountID int64) []models.TodoKind {
	m, ok := models.CurrentMembership(ctx)
	if !ok || m.AccountID != accountID {
		return []models.TodoKind{}
	}
	return m.VisibleTodoKinds(CurrentCapabilities(ctx).Fiscalization == FiscalizationEET)
}

func writableTodos(ctx context.Context, accountID int64) (*db.Query, error) {
	m, ok := models.CurrentMembership(ctx)
	if !ok || m.AccountID != accountID || !m.CanResolveTodos() {
		return nil, auth.Deny("You cannot change notifications in this account.")
	}
	return db.Table("todos").WhereEq("account_id", accountID).WhereIn("kind", m.VisibleTodoKinds(CurrentCapabilities(ctx).Fiscalization == FiscalizationEET)), nil
}

func setTodoResolution(ctx context.Context, accountID, id int64, resolvedAt *time.Time) (models.Todo, error) {
	q, err := writableTodos(ctx, accountID)
	if err != nil {
		return models.Todo{}, err
	}
	t, err := q.WhereEq("id", id).UpdateReturning[models.Todo](ctx, db.Values{"resolved_at": resolvedAt, "updated_at": date.Now(ctx)})
	return t, notFound[models.Todo](err)
}

func TodosOf(ctx context.Context, accountID int64, q TodoQuery) ([]TodoView, error) {
	return todoViews(ctx, accountID, filteredTodos(ctx, accountID, q))
}

func TodoPageOf(ctx context.Context, accountID int64, q TodoQuery, page pagination.Page) (*pagination.Paginator[TodoView], error) {
	list, err := filteredTodos(ctx, accountID, q).Paginate[TodoView](ctx, page)
	if err != nil {
		return nil, err
	}
	if err := loadTodoDetails(ctx, accountID, list.Items()); err != nil {
		return nil, err
	}
	return list, nil
}

func TodoOf(ctx context.Context, accountID, id int64) (TodoView, error) {
	views, err := todoViews(ctx, accountID, todoQuery(ctx, accountID).WhereEq("t.id", id))
	if err != nil {
		return TodoView{}, err
	}
	if len(views) == 0 {
		return TodoView{}, ErrTodoNotFound
	}
	return views[0], nil
}

func visibleTodos(ctx context.Context, accountID int64) *db.Query {
	return db.Table("todos as t").LeftJoin("bank_movements as m", "m.id", "=", "t.bank_movement_id").
		WhereEq("t.account_id", accountID).WhereIn("t.kind", visibleTodoKinds(ctx, accountID)).
		WhereRaw("(t.category <> ? or m.amount <> 0)", models.TodosUnpairedPayments)
}

func filteredTodos(ctx context.Context, accountID int64, q TodoQuery) *db.Query {
	query := todoQuery(ctx, accountID).WhereEqIf(q.Category != "", "t.category", q.Category)
	if q.Completion == models.TodosCompleted {
		query = query.WhereNotNull("t.resolved_at")
	} else {
		query = query.WhereNull("t.resolved_at")
	}
	if q.Since != nil {
		query = query.WhereGt("t.created_at", *q.Since)
	}
	direction := q.Direction
	if direction == "" && q.Category == models.TodosUnpairedPayments {
		direction = models.PaymentIncoming
	}
	switch direction {
	case models.PaymentIncoming:
		return query.WhereGt("m.amount", 0)
	case models.PaymentOutgoing:
		return query.WhereLt("m.amount", 0)
	}
	return query
}

func ContactTodosOf(ctx context.Context, c models.Contact) ([]TodoView, error) {
	query := todoQuery(ctx, c.AccountID).WhereNull("t.resolved_at").WhereGroup(func(q *db.Query) *db.Query {
		return q.WhereEq("i.contact_id", c.ID).OrWhereEq("e.contact_id", c.ID)
	})
	return todoViews(ctx, c.AccountID, query)
}

func TodoSummaryOf(ctx context.Context, accountID int64) (models.TodoSummary, error) {
	type countRow struct {
		Category models.TodoCategory `db:"category"`
		Count    int                 `db:"count"`
		Incoming int                 `db:"incoming"`
	}
	rows, err := visibleTodos(ctx, accountID).WhereNull("t.resolved_at").GroupBy("t.category").
		SelectRaw("t.category, count(*)::int as count, (count(*) filter (where m.amount > 0))::int as incoming").Get[countRow](ctx)
	var s models.TodoSummary
	for _, r := range rows {
		switch r.Category {
		case models.TodosUnpairedPayments:
			s.UnpairedPayments, s.UnpairedIncoming, s.UnpairedOutgoing = r.Count, r.Incoming, r.Count-r.Incoming
		case models.TodosReminders:
			s.Reminders = r.Count
		case models.TodosOthers:
			s.Others = r.Count
		}
		s.All += r.Count
	}
	return s, err
}

func TodoCountsOf(ctx context.Context, accountID int64) (models.TodoCounts, error) {
	s, err := TodoSummaryOf(ctx, accountID)
	return models.TodoCounts{UnpairedPayments: s.UnpairedPayments, Reminders: s.Reminders, Others: s.Others}, err
}

type TodoBadge struct {
	All int `json:"all"`
}

func CurrentTodoBadge(ctx context.Context) (*TodoBadge, error) {
	m, ok := models.CurrentMembership(ctx)
	if !ok {
		return nil, nil
	}
	n, err := visibleTodos(ctx, m.AccountID).WhereNull("t.resolved_at").Count(ctx)
	return &TodoBadge{All: n}, err
}

func ResolveTodo(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		t, err := setTodoResolution(ctx, accountID, id, new(date.Now(ctx)))
		if err != nil || t.BankMovementID == nil {
			return err
		}
		return dismissTodoMovements(ctx, accountID, []int64{*t.BankMovementID})
	})
}

func ReopenTodo(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		t, err := setTodoResolution(ctx, accountID, id, nil)
		if err != nil || t.BankMovementID == nil {
			return err
		}
		_, err = model.Query[models.BankMovement]().WhereEq("account_id", accountID).WhereEq("id", *t.BankMovementID).WhereEq("pairing_state", models.PairingDismissed).
			Update(ctx, db.Values{"pairing_state": models.PairingUnpaired})
		return err
	})
}

func ResolveTodos(ctx context.Context, accountID int64, category models.TodoCategory) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		query, err := writableTodos(ctx, accountID)
		if err != nil {
			return err
		}
		query = query.WhereEqIf(category != "", "category", category)
		type resolved struct {
			BankMovementID *int64 `db:"bank_movement_id"`
		}
		now := date.Now(ctx)
		rows, err := query.WhereNull("resolved_at").UpdateReturning[[]resolved](ctx, db.Values{"resolved_at": now, "updated_at": now})
		if err != nil {
			return err
		}
		var ids []int64
		for _, t := range rows {
			if t.BankMovementID != nil {
				ids = append(ids, *t.BankMovementID)
			}
		}
		return dismissTodoMovements(ctx, accountID, ids)
	})
}

const eetUnsentWarning = 24 * time.Hour

func updateTodos(ctx context.Context, query string, args ...any) (int64, error) {
	result, err := db.Exec(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func ScanTodos(ctx context.Context, accountID int64, today date.Date) error {
	now := date.Now(ctx)
	expenses, err := updateTodos(ctx, `insert into todos (account_id, kind, category, key, expense_id, created_at, updated_at)
		select e.account_id, ?, ?, `+expenseReminderKey+`, e.id, ?, ? from expenses e
		where e.account_id = ? and e.status = ? and e.remind_due_date and `+liveExpense+` and e.due_on = ?
		on conflict (account_id, key) do nothing`,
		models.TodoExpenseDue, models.TodoExpenseDue.Category(), now, now, accountID, models.ExpenseOpen, today.AddDays(expenseReminderDays))
	if err != nil {
		return fmt.Errorf("raise expense reminders: %w", err)
	}
	steps, err := updateTodos(ctx, `insert into todos (account_id, kind, category, key, deal_next_step_id, created_at, updated_at)
		select d.account_id, ?, ?, `+dealReminderKey+`, s.id, ?, ? from deal_next_steps s join deals d on d.id = s.deal_id
		where d.account_id = ? and d.status = ? and s.completed_on is null and s.due_on < ?
		on conflict (account_id, key) do nothing`,
		models.TodoDealNextStep, models.TodoDealNextStep.Category(), now, now, accountID, models.DealOpen, today)
	if err != nil {
		return fmt.Errorf("raise overdue deal steps: %w", err)
	}
	var sales int64
	if CurrentCapabilities(ctx).Fiscalization == FiscalizationEET {
		sales, err = updateTodos(ctx, `insert into todos (account_id, kind, category, key, invoice_id, created_at, updated_at)
		select s.account_id, ?, ?, 'eet-unsent:' || s.id, s.invoice_id, ?, ? from eet_sales s
		where s.account_id = ? and s.status in (?, ?) and s.sold_at < ?
		on conflict (account_id, key) do nothing`,
			models.TodoEetSaleUnsent, models.TodoEetSaleUnsent.Category(), now, now, accountID,
			models.EetPending, models.EetWaitingCertificate, now.Add(-eetUnsentWarning))
		if err != nil {
			return fmt.Errorf("raise unsent EET sales: %w", err)
		}
	}
	moved, err := settleDealReminders(ctx, accountID)
	if err != nil {
		return err
	}
	resolved, err := settleTodos(ctx, accountID)
	if err != nil {
		return err
	}
	if expenses+steps+sales+moved+resolved == 0 {
		return nil
	}
	return announceChange(ctx, accountID)
}

func settleDealReminders(ctx context.Context, accountID int64) (int64, error) {
	now := date.Now(ctx)
	return db.Table("todos as t").WhereEq("t.account_id", accountID).WhereEq("t.kind", models.TodoDealNextStep).
		WhereLike("t.key", "deal-step:%", true).WhereRaw("t.key is distinct from "+dealReminderKey).
		UpdateFrom(ctx, "deal_next_steps as s", func(q *db.Query) *db.Query {
			return q.WhereColumn("s.id", "=", "t.deal_next_step_id")
		}, db.Values{
			"resolved_at": db.Raw("coalesce(t.resolved_at, ?)", now),
			"updated_at":  now,
			"key":         db.Raw("'superseded-deal-step:' || t.id || ':' || split_part(t.key, ':', 3)"),
		})
}

func settleTodos(ctx context.Context, accountID int64) (int64, error) {
	now := date.Now(ctx)
	superseded, err := db.Table("todos as t").WhereEq("t.account_id", accountID).WhereEq("t.kind", models.TodoExpenseDue).
		WhereNull("t.resolved_at").WhereRaw("(not e.remind_due_date or t.key is distinct from "+expenseReminderKey+")").
		UpdateFrom(ctx, "expenses as e", func(q *db.Query) *db.Query {
			return q.WhereColumn("e.id", "=", "t.expense_id")
		}, db.Values{
			"resolved_at": now,
			"updated_at":  now,
			"key":         db.Raw("'superseded-expense-due:' || t.id || ':' || split_part(t.key, ':', 3)"),
		})
	if err != nil {
		return 0, fmt.Errorf("resolve superseded expense reminders: %w", err)
	}
	resolved, err := updateTodos(ctx, `update todos t set resolved_at = ?, updated_at = ?,
		key = case when t.deal_next_step_id is not null then 'superseded-deal-step:' || t.id || ':' || split_part(t.key, ':', 3) else t.key end
		where t.account_id = ? and t.resolved_at is null and (
		exists (select 1 from deal_next_steps s join deals d on d.id = s.deal_id where s.id = t.deal_next_step_id and (s.completed_on is not null or d.status <> ?))
		or exists (select 1 from expenses e where e.id = t.expense_id and (e.deleted_at is not null or (e.status = ? and t.kind <> ?)))
		or (t.kind = ? and exists (select 1 from invoices i where i.id = t.invoice_id and (i.status not in (?, ?) or i.deleted_at is not null)))
		or (t.kind = ? and exists (select 1 from invoices i where i.id = t.invoice_id and (i.status <> ? or i.deleted_at is not null)))
		or (t.kind = ? and not exists (select 1 from eet_sales s join invoices i on i.id = s.invoice_id where s.invoice_id = t.invoice_id
			and s.status = ? and i.deleted_at is null))
		or (t.kind = ? and not exists (select 1 from eet_settings s where s.account_id = t.account_id and s.renewal_warned_at is not null))
		or (t.kind = ? and not exists (select 1 from eet_sales s where 'eet-unsent:' || s.id = t.key and s.status in (?, ?)))
		or exists (select 1 from bank_movements m where m.id = t.bank_movement_id and (m.pairing_state = ? or
			(m.pairing_state = ? and (m.matched_invoice_payment_id is not null or m.matched_expense_payment_id is not null)))))`,
		now, now, accountID, models.DealOpen, models.ExpensePaid, models.TodoExpenseDue,
		models.TodoInvoiceOverdue, models.InvoiceOpen, models.InvoiceSent,
		models.TodoProformaPaid, models.InvoicePaid, models.TodoEetSaleRejected, models.EetRejected, models.TodoEetCertificate,
		models.TodoEetSaleUnsent, models.EetPending, models.EetWaitingCertificate,
		models.PairingDismissed, models.PairingPaired)
	if err != nil {
		return 0, fmt.Errorf("resolve settled todos: %w", err)
	}
	return superseded + resolved, nil
}

func ScanAllTodos(ctx context.Context, on *date.Date) (int, error) {
	ids, err := model.Query[models.Account]().OrderBy("id").Pluck[int64](ctx, "id")
	if err != nil {
		return 0, err
	}
	return eachAccount(ctx, ids, func(id int64) (int64, string) { return id, fmt.Sprintf("todos of account %d", id) },
		func(ctx context.Context, id int64) (int, error) {
			today := dayOf(ctx, on)
			if err := ScanTodos(ctx, id, today); err != nil {
				return 0, err
			}
			return 1, scanOverdueWebhooks(ctx, id, today)
		})
}

func raiseTodo(ctx context.Context, accountID int64, kind models.TodoKind, key string, refs todoRefs) error {
	now := date.Now(ctx)
	_, err := db.Table("todos").Upsert(ctx, []db.Values{{
		"account_id":           accountID,
		"kind":                 kind,
		"category":             kind.Category(),
		"key":                  key,
		"detail":               refs.detail,
		"bank_movement_id":     refs.bankMovementID,
		"invoice_id":           refs.invoiceID,
		"expense_id":           refs.expenseID,
		"expense_generator_id": refs.expenseGeneratorID,
		"created_at":           now,
		"updated_at":           now,
	}}, []string{"account_id", "key"}, []string{})
	return err
}

func resolveMovementTodos(ctx context.Context, movementID int64) error {
	now := date.Now(ctx)
	_, err := model.Query[models.Todo]().WhereEq("bank_movement_id", movementID).WhereNull("resolved_at").Update(ctx, db.Values{"resolved_at": now})
	return err
}

func dismissTodoMovements(ctx context.Context, accountID int64, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := model.Query[models.BankMovement]().WhereEq("account_id", accountID).WhereIn("id", ids).WhereEq("origin", models.MovementImport).
		WhereNull("matched_invoice_payment_id").WhereNull("matched_expense_payment_id").
		Update(ctx, db.Values{"pairing_state": models.PairingDismissed})
	return err
}

func todoQuery(ctx context.Context, accountID int64) *db.Query {
	return visibleTodos(ctx, accountID).
		LeftJoin("invoices as i", "i.id", "=", "t.invoice_id").
		LeftJoin("expenses as e", "e.id", "=", "t.expense_id").
		LeftJoin("expense_generators as g", "g.id", "=", "t.expense_generator_id").
		LeftJoin("deal_next_steps as s", "s.id", "=", "t.deal_next_step_id").
		LeftJoin("deals as d", "d.id", "=", "s.deal_id").
		OrderByDesc("t.created_at").OrderByDesc("t.id").
		SelectRaw(`t.id, t.kind, t.category, t.detail, t.bank_movement_id, t.invoice_id, t.expense_id,
		t.expense_generator_id, t.resolved_at, t.created_at, i.number as invoice_number, e.number as expense_number,
		coalesce(i.client->>'name', e.supplier->>'name') as counterparty,
		case when t.kind = ? or t.key like 'superseded-deal-step:%' then split_part(t.key, ':', 3)::date else coalesce(i.due_on, e.due_on, s.due_on) end as due_on,
		case when t.kind = ? then e.subtotal else coalesce(i.remaining, e.remaining) end as amount, coalesce(i.currency, e.currency) as currency, g.name as expense_generator_name,
		d.id as deal_id, d.name as deal_name, s.name as step_name`, models.TodoExpenseDue, models.TodoExpenseDue)
}

func todoViews(ctx context.Context, accountID int64, query *db.Query) ([]TodoView, error) {
	rows, err := query.Limit(todosShown).Get[TodoView](ctx)
	if err != nil {
		return nil, err
	}
	if err := loadTodoDetails(ctx, accountID, rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func loadTodoDetails(ctx context.Context, accountID int64, rows []TodoView) error {
	movementIDs := []int64{}
	for _, r := range rows {
		if r.BankMovementID != nil {
			movementIDs = append(movementIDs, *r.BankMovementID)
		}
	}
	byMovement := map[int64]Movement{}
	if len(movementIDs) > 0 {
		list, err := movements(ctx, accountID, func(q *db.Query) *db.Query { return q.WhereIn("bank_movements.id", movementIDs) })
		if err != nil {
			return err
		}
		for _, m := range list {
			byMovement[m.ID] = m
		}
	}
	m, _ := models.CurrentMembership(ctx)
	for i := range rows {
		r := &rows[i]
		r.CanResolve = m.CanResolveTodos()
		if r.Kind == models.TodoRecurringExpense {
			created := models.RecurringExpenseCreated
			if r.Detail != nil && *r.Detail == string(models.RecurringExpenseDraft) {
				created = models.RecurringExpenseDraft
			}
			r.CreatedAs = &created
		}
		if r.BankMovementID != nil {
			if m, ok := byMovement[*r.BankMovementID]; ok {
				r.Movement = &m
			}
		}
	}
	return nil
}
