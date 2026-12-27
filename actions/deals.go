package actions

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/invopop/gobl/currency"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
	"app/support/money"
	"app/support/tax/decimal"
	"app/support/tax/reports"
)

var (
	ErrDealNotFound        = apierr.NotFound("DEAL_NOT_FOUND", "Deal not found")
	errDealStepNotFound    = apierr.NotFound("DEAL_STEP_NOT_FOUND", "Next step not found")
	errDealNoteNotFound    = apierr.NotFound("DEAL_NOTE_NOT_FOUND", "Note not found")
	errDealStageInvalid    = apierr.BadRequest("DEAL_STAGE_INVALID", "The stage belongs to another deal type").On("deal_stage_id")
	errDealStepActive      = apierr.BadRequest("DEAL_STEP_ACTIVE", "The deal already has a next step")
	errDealAssigneeInvalid = apierr.BadRequest("DEAL_ASSIGNEE_INVALID", "The user has no access to the account").On("assignee_id")
	errDealClosed          = apierr.BadRequest("DEAL_CLOSED", "The deal is already closed")
)

type DealStepView struct {
	models.DealNextStep
	AssigneeName *string `json:"assignee_name"`
	Overdue      bool    `json:"overdue"`
	DueToday     bool    `json:"due_today"`
}

type DealListItem struct {
	models.Deal
	ContactName string        `json:"contact_name"`
	StageName   string        `json:"stage_name"`
	NextStep    *DealStepView `json:"next_step"`
}

type DealUser struct {
	ID   int64  `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}

type DealActions struct {
	NewEstimate bool `json:"new_estimate"`
	Close       bool `json:"close"`
	Reopen      bool `json:"reopen"`
	Edit        bool `json:"edit"`
}

type DealHistoryItem struct {
	ID        int64                  `json:"id"`
	Type      models.DealHistoryType `json:"type"`
	Kind      *models.DealEventKind  `json:"kind"`
	Text      *string                `json:"text"`
	CreatedAt time.Time              `json:"created_at"`
}

type DealEstimate struct {
	ID       int64           `json:"id" db:"id"`
	Number   *string         `json:"number" db:"number"`
	IssuedOn date.Date       `json:"issued_on" db:"issued_on"`
	Status   string          `json:"status" db:"status"`
	Subtotal numeric.Decimal `json:"subtotal" db:"subtotal"`
	Currency string          `json:"currency" db:"currency"`
}

type DealDetail struct {
	DealListItem
	LocalCurrency     string            `json:"local_currency"`
	OwnerName         *string           `json:"owner_name"`
	Assignees         []DealUser        `json:"assignees"`
	DefaultAssigneeID int64             `json:"default_assignee_id"`
	Actions           DealActions       `json:"actions"`
	Flow              models.DealFlow   `json:"flow"`
	NextSteps         []DealStepView    `json:"next_steps"`
	History           []DealHistoryItem `json:"history"`
	Estimates         []DealEstimate    `json:"estimates"`
}

type DealBoardColumn struct {
	StageID int64           `json:"stage_id"`
	Name    string          `json:"name"`
	Deals   []DealListItem  `json:"deals"`
	Total   numeric.Decimal `json:"total"`
}

type DealBoard struct {
	Flows   []models.DealFlow `json:"flows"`
	FlowID  *int64            `json:"flow_id"`
	Columns []DealBoardColumn `json:"columns"`
}

type DealNextStepItem struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	DueOn       date.Date `json:"due_on" db:"due_on"`
	Overdue     bool      `json:"overdue" db:"-"`
	DueToday    bool      `json:"due_today" db:"-"`
	DealID      int64     `json:"deal_id" db:"deal_id"`
	DealName    string    `json:"deal_name" db:"deal_name"`
	ContactName string    `json:"contact_name" db:"contact_name"`
}

type DealFilters struct {
	Status    models.DealStatus `json:"status,omitempty"`
	ContactID int64             `json:"contact_id,omitempty"`
}

func (f *DealFilters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.In(models.DealStatuses...)))
}

type DealForm struct {
	ContactID    int64            `json:"contact_id"`
	Name         string           `json:"name"`
	DealFlowID   int64            `json:"deal_flow_id"`
	Amount       *numeric.Decimal `json:"amount,omitempty"`
	Currency     string           `json:"currency,omitempty" transform:"uppercase"`
	ExchangeRate *numeric.Decimal `json:"exchange_rate,omitempty"`
	StartDate    *date.Date       `json:"start_date,omitempty"`
	Note         *string          `json:"note,omitempty"`
}

func (f *DealForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ContactID, rule.Required),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.DealFlowID, rule.Required),
		rule.Field(&f.Currency, rule.Func(ValidCurrency)),
		rule.Field(&f.ExchangeRate, rule.Min(0.000001)),
		rule.Field(&f.Note, rule.Max(5000)),
	)
}

type DealChanges struct {
	ContactID    validation.Sometimes[int64]            `json:"contact_id,omitzero"`
	Name         validation.Sometimes[string]           `json:"name,omitzero"`
	DealFlowID   validation.Sometimes[int64]            `json:"deal_flow_id,omitzero"`
	Amount       validation.Sometimes[*numeric.Decimal] `json:"amount,omitzero"`
	Currency     validation.Sometimes[string]           `json:"currency,omitzero" transform:"uppercase"`
	ExchangeRate validation.Sometimes[numeric.Decimal]  `json:"exchange_rate,omitzero"`
	StartDate    validation.Sometimes[date.Date]        `json:"start_date,omitzero"`
}

func (f *DealChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ContactID, rule.Required),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.DealFlowID, rule.Required),
		rule.Field(&f.Currency, rule.Required, rule.Func(ValidCurrency)),
		rule.Field(&f.ExchangeRate, rule.Required, rule.Min(0.000001)),
		rule.Field(&f.StartDate, rule.Required),
	)
}

type DealPrefill struct {
	ContactID     *int64           `json:"contact_id"`
	Name          string           `json:"name"`
	DealFlowID    *int64           `json:"deal_flow_id"`
	Amount        *numeric.Decimal `json:"amount"`
	Currency      string           `json:"currency"`
	ExchangeRate  numeric.Decimal  `json:"exchange_rate"`
	StartDate     date.Date        `json:"start_date"`
	LocalCurrency string           `json:"local_currency"`
}

type DealPrefillQuery struct {
	From       int64 `json:"from,omitempty"`
	ContactID  int64 `json:"contact_id,omitempty"`
	DealFlowID int64 `json:"deal_flow_id,omitempty"`
}

type DealStepForm struct {
	Name       string    `json:"name"`
	DueOn      date.Date `json:"due_on"`
	AssigneeID *int64    `json:"assignee_id,omitempty"`
}

func (f *DealStepForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)), rule.Field(&f.DueOn, rule.Required))
}

type DealNoteForm struct {
	Text string `json:"text"`
}

func (f *DealNoteForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Text, rule.Required, rule.Max(10000)))
}

type DealStageChange struct {
	DealStageID int64 `json:"deal_stage_id"`
}

func (f *DealStageChange) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.DealStageID, rule.Required))
}

type DealClosure struct {
	Status models.DealStatus `json:"status"`
}

func (f *DealClosure) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.In(models.DealOutcomes...)))
}

func stepView(ctx context.Context, s models.DealNextStep) DealStepView {
	today := models.Today(ctx)
	v := DealStepView{DealNextStep: s, Overdue: s.CompletedOn == nil && s.DueOn.Before(today), DueToday: s.DueOn == today}
	if s.Assignee != nil {
		v.AssigneeName = &s.Assignee.Name
	}
	return v
}

func accountDeals(accountID int64) *model.Builder[models.Deal] {
	return model.Query[models.Deal]().Scope(models.InAccount[models.Deal](accountID)).
		WithRequiredWhere("contact", models.InAccount[models.Contact](accountID)).
		WithRequiredWhere("deal_stage", func(q *model.Builder[models.DealStage]) *model.Builder[models.DealStage] {
			return q.WhereRelationEq("deal_flow", "account_id", accountID)
		}).
		With("next_step.assignee")
}

func newestDeals(q *model.Builder[models.Deal]) *model.Builder[models.Deal] {
	return q.OrderByDesc("start_date").OrderByDesc("id")
}

func dealItem(ctx context.Context, d models.Deal) DealListItem {
	item := DealListItem{Deal: d, ContactName: d.Contact.Name, StageName: d.DealStage.Name}
	if d.NextStep != nil {
		item.NextStep = new(stepView(ctx, *d.NextStep))
	}
	return item
}

func dealList(ctx context.Context, q *model.Builder[models.Deal]) ([]DealListItem, error) {
	deals, err := q.Get(ctx)
	if err != nil {
		return nil, err
	}
	list := make([]DealListItem, len(deals))
	for i, d := range deals {
		list[i] = dealItem(ctx, d)
	}
	return list, nil
}

func DealsOf(ctx context.Context, accountID int64, f DealFilters) ([]DealListItem, error) {
	status := cmp.Or(f.Status, models.DealOpen)
	q := accountDeals(accountID).WhereEq("status", status).WhereEqIf(f.ContactID != 0, "contact_id", f.ContactID)
	if status == models.DealOpen {
		return dealList(ctx, newestDeals(q))
	}
	return dealList(ctx, q.OrderByDesc("closed_on").OrderByDesc("id"))
}

func DealBoardOf(ctx context.Context, accountID, flowID int64) (DealBoard, error) {
	flows, err := DealFlowsOf(ctx, accountID)
	if err != nil {
		return DealBoard{}, err
	}
	board := DealBoard{Flows: flows, Columns: []DealBoardColumn{}}
	if len(flows) == 0 {
		return board, nil
	}
	flow := flows[0]
	for _, f := range flows {
		if f.ID == flowID {
			flow = f
		}
	}
	board.FlowID = &flow.ID
	deals, err := dealList(ctx, newestDeals(accountDeals(accountID).WhereEq("deal_flow_id", flow.ID).WhereEq("status", models.DealOpen)))
	if err != nil {
		return board, err
	}
	for _, s := range flow.Stages {
		col := DealBoardColumn{StageID: s.ID, Name: s.Name, Deals: []DealListItem{}}
		var total *numeric.Decimal
		for _, d := range deals {
			if d.DealStageID != s.ID {
				continue
			}
			col.Deals = append(col.Deals, d)
			if d.AmountLocal != nil {
				total = new(ValueOr(total, numeric.Decimal{}).Add(*d.AmountLocal))
			}
		}
		col.Total = ValueOr(total, numeric.MustParse("0.00"))
		board.Columns = append(board.Columns, col)
	}
	return board, nil
}

func DealNextStepsOf(ctx context.Context, accountID int64) ([]DealNextStepItem, error) {
	rows, err := db.Select[DealNextStepItem](ctx, `select s.id, s.name, s.due_on, s.deal_id, d.name as deal_name, c.name as contact_name
		from deal_next_steps s join deals d on d.id = s.deal_id join contacts c on c.id = d.contact_id
		where d.account_id = ? and d.status = ? and s.completed_on is null order by s.due_on, s.id`, accountID, models.DealOpen)
	today := models.Today(ctx)
	for i := range rows {
		rows[i].Overdue, rows[i].DueToday = rows[i].DueOn.Before(today), rows[i].DueOn == today
	}
	return rows, err
}

func dealAssignees(ctx context.Context, accountID int64) ([]DealUser, error) {
	return db.Table("memberships").Join("users", "users.id", "=", "memberships.user_id").
		Select("users.id", "users.name").
		WhereEq("memberships.account_id", accountID).WhereNotNull("memberships.accepted_at").
		InOrderOf("memberships.role", models.RoleOwner).OrderBy("users.name").OrderBy("users.id").
		Get[DealUser](ctx)
}

func DealDetailOf(ctx context.Context, accountID, id, actorID int64) (DealDetail, error) {
	deal, err := accountDeals(accountID).With("owner").
		WithWhere("next_steps", func(q *model.Builder[models.DealNextStep]) *model.Builder[models.DealNextStep] {
			return q.With("assignee").OrderByDesc("id")
		}).Find(ctx, id)
	if err != nil {
		return DealDetail{}, notFound[models.Deal](err)
	}
	d := DealDetail{DealListItem: dealItem(ctx, deal), NextSteps: []DealStepView{}, History: []DealHistoryItem{}}
	if deal.Owner != nil {
		d.OwnerName = &deal.Owner.Name
	}
	for _, s := range deal.NextSteps {
		d.NextSteps = append(d.NextSteps, stepView(ctx, s))
	}
	if d.LocalCurrency, err = LocalCurrency(ctx, accountID); err != nil {
		return d, err
	}
	if d.Flow, err = DealFlowOf(ctx, accountID, d.DealFlowID); err != nil {
		return d, err
	}
	if d.Assignees, err = dealAssignees(ctx, accountID); err != nil {
		return d, err
	}
	for _, u := range d.Assignees {
		if u.ID == actorID || d.DefaultAssigneeID == 0 {
			d.DefaultAssigneeID = u.ID
		}
	}
	open := d.IsOpen()
	d.Actions = DealActions{NewEstimate: open, Close: open, Edit: open, Reopen: !open}

	notes, err := model.Query[models.DealNote]().WhereEq("deal_id", id).Get(ctx)
	if err != nil {
		return d, err
	}
	events, err := model.Query[models.DealEvent]().WhereEq("deal_id", id).Get(ctx)
	if err != nil {
		return d, err
	}
	for _, n := range notes {
		d.History = append(d.History, DealHistoryItem{ID: n.ID, Type: models.DealHistoryNote, Text: &n.Text, CreatedAt: n.CreatedAt})
	}
	for _, e := range events {
		d.History = append(d.History, DealHistoryItem{ID: e.ID, Type: models.DealHistoryEvent, Kind: &e.Kind, Text: e.Detail, CreatedAt: e.CreatedAt})
	}
	slices.SortStableFunc(d.History, func(a, b DealHistoryItem) int {
		if c := b.CreatedAt.Compare(a.CreatedAt); c != 0 {
			return c
		}
		if a.Type != b.Type {
			if a.Type == models.DealHistoryNote {
				return -1
			}
			return 1
		}
		return cmp.Compare(b.ID, a.ID)
	})
	d.Estimates, err = db.Table("estimates").Select("id", "number", "issued_on", "status", "subtotal", "currency").
		WhereEq("account_id", accountID).WhereEq("deal_id", id).WhereNull("deleted_at").
		OrderByDesc("issued_on").OrderByDesc("id").Get[DealEstimate](ctx)
	return d, err
}

func DealPrefillOf(ctx context.Context, accountID int64, q DealPrefillQuery) (DealPrefill, error) {
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return DealPrefill{}, err
	}
	p := DealPrefill{Currency: local, ExchangeRate: numeric.FromInt(1), StartDate: models.Today(ctx), LocalCurrency: local}
	if q.From != 0 {
		src, err := Find[models.Deal](ctx, accountID, q.From)
		if err != nil {
			return p, err
		}
		p.ContactID, p.Name, p.DealFlowID, p.Amount, p.Currency, p.ExchangeRate = &src.ContactID, src.Name, &src.DealFlowID, src.Amount, src.Currency, src.ExchangeRate
	}
	if q.ContactID != 0 {
		p.ContactID = &q.ContactID
	}
	if q.DealFlowID != 0 {
		p.DealFlowID = &q.DealFlowID
	}
	if p.DealFlowID == nil {
		if first, err := model.Query[models.DealFlow]().WhereEq("account_id", accountID).OrderBy("id").First(ctx); err == nil {
			p.DealFlowID = &first.ID
		}
	}
	return p, nil
}

func logDeal(ctx context.Context, accountID, dealID int64, kind models.DealEventKind, detail *string) error {
	if err := model.Create(ctx, &models.DealEvent{DealID: dealID, Kind: kind, Detail: detail}); err != nil {
		return err
	}
	_, err := settleTodos(ctx, accountID)
	return err
}

func dealContact(ctx context.Context, accountID, contactID int64) error {
	if _, err := Find[models.Contact](ctx, accountID, contactID); err != nil {
		return errClientNotFound
	}
	return nil
}

func dealAmounts(amount *numeric.Decimal, rate numeric.Decimal, source, local string) (*numeric.Decimal, *numeric.Decimal, error) {
	if money.Trim(rate).Scale() > decimal.RateScale {
		return nil, nil, apierr.BadRequest("INVALID_EXCHANGE_RATE", "Use at most six decimal places for the exchange rate").On("exchange_rate")
	}
	if amount == nil {
		return nil, nil, nil
	}
	if !money.FitsCurrency(*amount, source) {
		return nil, nil, apierr.BadRequest("DOCUMENT_PRECISION_INVALID", "Enter a valid deal amount.").On("amount")
	}
	stored := money.WithPrecision(*amount, source)
	converted := reports.LocalDealAmount(reports.Conversion{Amount: money.MustAmount(stored), Rate: money.MustAmount(rate), Source: currency.Code(source), Currency: currency.Code(local)})
	return &stored, new(money.FromAmount(converted.Amount)), nil
}

func StoreDeal(ctx context.Context, accountID, ownerID int64, f DealForm) (int64, error) {
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return 0, err
	}
	var id int64
	err = changeAccountData(ctx, accountID, func(ctx context.Context) error {
		if err := dealContact(ctx, accountID, f.ContactID); err != nil {
			return err
		}
		flow, err := Find[models.DealFlow](ctx, accountID, f.DealFlowID)
		if err != nil {
			return err
		}
		stage, err := firstDealStage(ctx, flow.ID)
		if err != nil {
			return err
		}
		currency := cmp.Or(f.Currency, local)
		rate, err := documentRate(ctx, accountID, currency, local, f.ExchangeRate)
		if err != nil {
			return err
		}
		amount, localAmount, err := dealAmounts(f.Amount, rate, currency, local)
		if err != nil {
			return err
		}
		deal := models.Deal{
			AccountID: accountID, ContactID: f.ContactID, DealFlowID: flow.ID, DealStageID: stage.ID, OwnerID: &ownerID,
			Name: f.Name, Amount: amount, Currency: currency, ExchangeRate: rate, AmountLocal: localAmount,
			StartDate: ValueOr(f.StartDate, models.Today(ctx)), Status: models.DealOpen,
		}
		if err := model.Create(ctx, &deal); err != nil {
			return err
		}
		id = deal.ID
		if err := logDeal(ctx, accountID, id, models.DealStageChanged, &stage.Name); err != nil {
			return err
		}
		if f.Note == nil {
			return nil
		}
		return model.Create(ctx, &models.DealNote{DealID: id, Text: *f.Note})
	})
	return id, err
}

func UpdateDeal(ctx context.Context, accountID, id int64, f DealChanges) error {
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return err
	}
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		deal, err := model.Query[models.Deal]().Scope(models.InAccount[models.Deal](accountID)).LockForUpdate().Find(ctx, id)
		if err != nil {
			return notFound[models.Deal](err)
		}
		values := db.Values{"name": f.Name, "contact_id": f.ContactID, "amount": f.Amount, "start_date": f.StartDate, "currency": f.Currency}
		if contactID, ok := f.ContactID.Get(); ok {
			if err := dealContact(ctx, accountID, contactID); err != nil {
				return err
			}
		}
		currency, currencySent := f.Currency.Get()
		rate, rateSent := f.ExchangeRate.Get()
		amount, amountSent := f.Amount.Get()
		if currencySent || rateSent || amountSent {
			currency = cmp.Or(currency, deal.Currency)
			var entered *numeric.Decimal
			if rateSent {
				entered = &rate
			} else if currency == deal.Currency {
				entered = &deal.ExchangeRate
			}
			if !amountSent {
				amount = deal.Amount
			}
			resolved, err := documentRate(ctx, accountID, currency, local, entered)
			if err != nil {
				return err
			}
			values["exchange_rate"] = resolved
			stored, converted, err := dealAmounts(amount, resolved, currency, local)
			if err != nil {
				return err
			}
			values["amount"], values["amount_local"] = stored, converted
		}
		if flowID, ok := f.DealFlowID.Get(); ok && flowID != deal.DealFlowID {
			flow, err := Find[models.DealFlow](ctx, accountID, flowID)
			if err != nil {
				return err
			}
			stage, err := firstDealStage(ctx, flow.ID)
			if err != nil {
				return err
			}
			values["deal_flow_id"], values["deal_stage_id"] = flow.ID, stage.ID
			if err := logDeal(ctx, accountID, id, models.DealStageChanged, &stage.Name); err != nil {
				return err
			}
		}
		err = model.Update(ctx, &deal, values)
		return err
	})
}

func DeleteDeal(ctx context.Context, accountID, id int64) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		deal, err := Find[models.Deal](ctx, accountID, id)
		if err != nil {
			return err
		}
		return model.Delete(ctx, &deal)
	})
}

func MoveDealToStage(ctx context.Context, accountID, id, stageID int64) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		deal, err := Find[models.Deal](ctx, accountID, id)
		if err != nil {
			return err
		}
		stage, err := model.Query[models.DealStage]().WhereEq("id", stageID).WhereEq("deal_flow_id", deal.DealFlowID).First(ctx)
		if db.IsNotFound(err) {
			return errDealStageInvalid
		}
		if err != nil || stage.ID == deal.DealStageID {
			return err
		}
		if err := model.Update(ctx, &deal, db.Values{"deal_stage_id": stage.ID}); err != nil {
			return err
		}
		return logDeal(ctx, accountID, deal.ID, models.DealStageChanged, &stage.Name)
	})
}

func CloseDeal(ctx context.Context, accountID, id int64, status models.DealStatus) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		deal, err := Find[models.Deal](ctx, accountID, id)
		if err != nil {
			return err
		}
		if !deal.IsOpen() {
			return errDealClosed
		}
		if err := model.Update(ctx, &deal, db.Values{"status": status, "closed_on": models.Today(ctx)}); err != nil {
			return err
		}
		kind := models.DealEventLost
		if status == models.DealWon {
			kind = models.DealEventWon
		}
		return logDeal(ctx, accountID, deal.ID, kind, nil)
	})
}

func ReopenDeal(ctx context.Context, accountID, id int64) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		deal, err := Find[models.Deal](ctx, accountID, id)
		if err != nil || deal.IsOpen() {
			return err
		}
		if err := model.Update(ctx, &deal, db.Values{"status": models.DealOpen, "closed_on": nil}); err != nil {
			return err
		}
		return logDeal(ctx, accountID, deal.ID, models.DealReopened, nil)
	})
}

func dealAssignee(ctx context.Context, accountID, actorID int64, wanted *int64) (int64, error) {
	users, err := dealAssignees(ctx, accountID)
	if err != nil {
		return 0, err
	}
	id := actorID
	if wanted != nil {
		id = *wanted
	}
	if slices.ContainsFunc(users, func(u DealUser) bool { return u.ID == id }) {
		return id, nil
	}
	if wanted != nil || len(users) == 0 {
		return 0, errDealAssigneeInvalid
	}
	return users[0].ID, nil
}

func hasActiveStep(ctx context.Context, dealID int64) error {
	active, err := model.Query[models.DealNextStep]().WhereEq("deal_id", dealID).Scope(models.DealNextStep{}.Open).Exists(ctx)
	if err == nil && active {
		return errDealStepActive
	}
	return err
}

func StoreDealStep(ctx context.Context, accountID, actorID, dealID int64, f DealStepForm) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		deal, err := Find[models.Deal](ctx, accountID, dealID)
		if err != nil {
			return err
		}
		assignee, err := dealAssignee(ctx, accountID, actorID, f.AssigneeID)
		if err != nil {
			return err
		}
		if err := hasActiveStep(ctx, deal.ID); err != nil {
			return err
		}
		return model.Create(ctx, &models.DealNextStep{DealID: deal.ID, AssigneeID: &assignee, Name: f.Name, DueOn: f.DueOn})
	})
}

func findDealStep(ctx context.Context, accountID, dealID, stepID int64) (models.DealNextStep, error) {
	deal, err := Find[models.Deal](ctx, accountID, dealID)
	if err != nil {
		return models.DealNextStep{}, err
	}
	s, err := model.Query[models.DealNextStep]().WhereEq("deal_id", deal.ID).WhereEq("id", stepID).First(ctx)
	if db.IsNotFound(err) {
		return s, errDealStepNotFound
	}
	return s, err
}

func UpdateDealStep(ctx context.Context, accountID, actorID, dealID, stepID int64, f DealStepForm) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		step, err := findDealStep(ctx, accountID, dealID, stepID)
		if err != nil {
			return err
		}
		assignee := step.AssigneeID
		if f.AssigneeID != nil {
			id, err := dealAssignee(ctx, accountID, actorID, f.AssigneeID)
			if err != nil {
				return err
			}
			assignee = &id
		}
		_, err = model.Query[models.DealNextStep]().WhereEq("id", step.ID).
			Update(ctx, db.Values{"name": f.Name, "due_on": f.DueOn, "assignee_id": assignee})
		if err != nil {
			return err
		}
		_, err = settleDealReminders(ctx, accountID)
		return err
	})
}

func DeleteDealStep(ctx context.Context, accountID, dealID, stepID int64) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		step, err := findDealStep(ctx, accountID, dealID, stepID)
		if err != nil {
			return err
		}
		return model.Delete(ctx, &step)
	})
}

func CompleteDealStep(ctx context.Context, accountID, dealID, stepID int64, done bool) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		step, err := findDealStep(ctx, accountID, dealID, stepID)
		if err != nil || (step.CompletedOn != nil) == done {
			return err
		}
		var completed any
		if done {
			completed = models.Today(ctx)
		} else if err := hasActiveStep(ctx, step.DealID); err != nil {
			return err
		}
		if err := model.Update(ctx, &step, db.Values{"completed_on": completed}); err != nil {
			return err
		}
		if !done {
			return nil
		}
		return logDeal(ctx, accountID, step.DealID, models.DealStepDone, &step.Name)
	})
}

func StoreDealNote(ctx context.Context, accountID, dealID int64, f DealNoteForm) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		deal, err := Find[models.Deal](ctx, accountID, dealID)
		if err != nil {
			return err
		}
		return model.Create(ctx, &models.DealNote{DealID: deal.ID, Text: f.Text})
	})
}

func findDealNote(ctx context.Context, accountID, dealID, noteID int64) (models.DealNote, error) {
	deal, err := Find[models.Deal](ctx, accountID, dealID)
	if err != nil {
		return models.DealNote{}, err
	}
	n, err := model.Query[models.DealNote]().WhereEq("deal_id", deal.ID).WhereEq("id", noteID).First(ctx)
	if db.IsNotFound(err) {
		return n, errDealNoteNotFound
	}
	return n, err
}

func UpdateDealNote(ctx context.Context, accountID, dealID, noteID int64, f DealNoteForm) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		note, err := findDealNote(ctx, accountID, dealID, noteID)
		if err != nil {
			return err
		}
		err = model.Update(ctx, &note, db.Values{"text": f.Text})
		return err
	})
}

func DeleteDealNote(ctx context.Context, accountID, dealID, noteID int64) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		note, err := findDealNote(ctx, accountID, dealID, noteID)
		if err != nil {
			return err
		}
		return model.Delete(ctx, &note)
	})
}
