package actions

import (
	"cmp"
	"context"
	"reflect"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
	"app/support/apierr"
	"app/support/money"
)

type MCPBillingFields struct {
	Type       models.ContactType `json:"type,omitempty" jsonschema:"customer, supplier or both."`
	Country    string             `json:"country,omitempty" jsonschema:"Two-letter country code."`
	FullName   *string            `json:"full_name,omitempty"`
	Email      *string            `json:"email,omitempty"`
	Street     *string            `json:"street,omitempty"`
	City       *string            `json:"city,omitempty"`
	Zip        *string            `json:"zip,omitempty"`
	Identities *models.Identities `json:"identities,omitempty" jsonschema:"Identifiers as type and code; types for each country are in the company context's identity_types. On update the list replaces the stored identifiers. Changing the country requires resending the identifiers without the types the new country doesn't use; send [] to remove them all."`
	VatNo      *string            `json:"vat_no,omitempty"`
}

type MCPNewContact struct {
	Name string `json:"name"`
	MCPBillingFields
}

func MCPCreateContact(ctx context.Context, accountID int64, input MCPNewContact) (int64, error) {
	form := ContactForm{
		Type: mcpTrim(input.Type), Name: mcpTrim(input.Name),
		Country: strings.ToUpper(mcpTrim(input.Country)), FullName: mcpText(input.FullName),
		Email: mcpText(input.Email), Street: mcpText(input.Street), City: mcpText(input.City),
		Zip: mcpText(input.Zip), Identities: mcpIdentities(input.Identities), VatNo: mcpText(mcpUpperText(input.VatNo)),
	}
	if err := validateMCPForm(ctx, &form, nil, form.RulesFor(ctx)...); err != nil {
		return 0, err
	}
	duplicate, err := DuplicateContact(ctx, accountID, ContactRegistration{Country: form.Country, Registration: RegistrationCode(form.Identities)}, 0)
	if err != nil {
		return 0, err
	}
	if duplicate.Contact != nil {
		return 0, apierr.Conflict("CONTACT_ALREADY_EXISTS", "A contact already has this registration number")
	}
	c, err := StoreContact(ctx, accountID, form)
	return c.ID, err
}

type MCPContactUpdate struct {
	ContactID int64   `json:"contact_id"`
	Name      *string `json:"name,omitempty"`
	MCPBillingFields
}

func mcpIdentities(input *models.Identities) models.Identities {
	if input == nil || *input == nil {
		return nil
	}
	ids := make(models.Identities, len(*input))
	for i, id := range *input {
		ids[i] = models.Identity{Type: strings.TrimSpace(id.Type), Code: strings.TrimSpace(id.Code)}
	}
	return ids
}

func mcpUpperText(value *string) *string {
	if value == nil {
		return nil
	}
	return new(strings.ToUpper(*value))
}

func (in MCPContactUpdate) changes(ctx context.Context) (ContactChanges, error) {
	invalid := mcpFormErrors{}
	form := ContactChanges{
		Name:     mcpScalarChange(invalid, "/name", in.Name),
		Type:     mcpScalarChange(invalid, "/type", mcpOptional(in.Type)),
		Country:  mcpScalarChange(invalid, "/country", mcpOptional(strings.ToUpper(in.Country))),
		FullName: mcpTextChange(in.FullName), Email: mcpTextChange(in.Email),
		Street: mcpTextChange(in.Street), City: mcpTextChange(in.City), Zip: mcpTextChange(in.Zip),
		VatNo: mcpTextChange(mcpUpperText(in.VatNo)),
	}
	if in.Identities != nil {
		form.Identities = sent(mcpIdentities(in.Identities))
	}
	return form, validateMCPForm(ctx, &form, invalid)
}

func MCPUpdateContact(ctx context.Context, accountID int64, input MCPContactUpdate) (int64, error) {
	if input.Name == nil && reflect.ValueOf(input.MCPBillingFields).IsZero() {
		return 0, apierr.BadRequest("NO_CONTACT_CHANGES", "Supply at least one billing field")
	}
	changes, err := input.changes(ctx)
	if err != nil {
		return 0, err
	}
	c, err := ChangeContact(ctx, accountID, input.ContactID, changes)
	return c.ID, err
}

type MCPNewDeal struct {
	ContactID    int64   `json:"contact_id"`
	DealFlowID   int64   `json:"deal_flow_id"`
	Name         string  `json:"name"`
	Amount       *string `json:"amount,omitempty" jsonschema:"Decimal string in the deal currency."`
	Currency     string  `json:"currency,omitempty" jsonschema:"Three-letter currency code. Defaults to company currency."`
	ExchangeRate *string `json:"exchange_rate,omitempty" jsonschema:"Company currency per deal currency unit, up to 6 decimal places."`
	StartDate    *string `json:"start_date,omitempty" jsonschema:"YYYY-MM-DD"`
}

func MCPCreateDeal(ctx context.Context, accountID int64, input MCPNewDeal) (int64, error) {
	invalid := mcpFormErrors{}
	form := DealForm{
		ContactID: input.ContactID, DealFlowID: input.DealFlowID, Name: mcpTrim(input.Name),
		Amount: invalid.decimal("/amount", input.Amount), Currency: strings.ToUpper(mcpTrim(input.Currency)),
		ExchangeRate: invalid.decimal("/exchange_rate", input.ExchangeRate), StartDate: invalid.date("/start_date", input.StartDate),
	}
	if err := validateMCPForm(ctx, &form, invalid); err != nil {
		return 0, err
	}
	currency := cmp.Or(form.Currency, CountryCurrency(currentCountry(ctx)))
	if form.Amount != nil && !money.FitsCurrency(*form.Amount, currency) {
		return 0, apierr.BadRequest("DOCUMENT_PRECISION_INVALID", "Enter an amount in the deal currency's precision")
	}
	const rateScale = 6
	if form.ExchangeRate != nil && money.Trim(*form.ExchangeRate).Scale() > rateScale {
		return 0, apierr.BadRequest("INVALID_EXCHANGE_RATE", "Use at most six decimal places for the exchange rate")
	}
	return StoreDeal(ctx, accountID, models.CurrentUser(ctx).ID, form)
}

type MCPDealMove struct {
	DealID      int64 `json:"deal_id"`
	DealStageID int64 `json:"deal_stage_id"`
}

func MCPMoveDeal(ctx context.Context, accountID int64, input MCPDealMove) (int64, error) {
	form := DealStageChange{DealStageID: input.DealStageID}
	if err := validateMCPForm(ctx, &form, nil); err != nil {
		return 0, err
	}
	return input.DealID, MoveDealToStage(ctx, accountID, input.DealID, form.DealStageID)
}

type MCPNewDealStep struct {
	DealID int64  `json:"deal_id"`
	Name   string `json:"name"`
	DueOn  string `json:"due_on" jsonschema:"YYYY-MM-DD"`
}

func MCPAddDealNextStep(ctx context.Context, accountID int64, input MCPNewDealStep) (int64, error) {
	invalid := mcpFormErrors{}
	form := DealStepForm{Name: mcpTrim(input.Name), DueOn: ValueOr(invalid.date("/due_on", &input.DueOn), date.Date{})}
	if err := validateMCPForm(ctx, &form, invalid); err != nil {
		return 0, err
	}
	if _, err := findForUpdate[models.Deal](ctx, accountID, input.DealID); err != nil {
		return 0, err
	}
	if err := StoreDealStep(ctx, accountID, models.CurrentUser(ctx).ID, input.DealID, form); err != nil {
		return 0, err
	}
	return db.Table("deal_next_steps").WhereEq("deal_id", input.DealID).WhereNull("completed_on").Value[int64](ctx, "id")
}

type MCPDealStepCompletion struct {
	DealID int64 `json:"deal_id"`
	StepID int64 `json:"step_id"`
}

func MCPCompleteDealNextStep(ctx context.Context, accountID int64, input MCPDealStepCompletion) (int64, error) {
	return input.StepID, CompleteDealStep(ctx, accountID, input.DealID, input.StepID, true)
}

type MCPTaskChange struct {
	TaskID int64 `json:"task_id"`
}

func MCPResolveTask(ctx context.Context, accountID int64, input MCPTaskChange) (int64, error) {
	return input.TaskID, ResolveTodo(ctx, accountID, input.TaskID)
}

func MCPReopenTask(ctx context.Context, accountID int64, input MCPTaskChange) (int64, error) {
	return input.TaskID, ReopenTodo(ctx, accountID, input.TaskID)
}

type MCPTaskImpact struct {
	Kind           models.TodoKind      `json:"kind"`
	BankMovementID *int64               `json:"bank_movement_id,omitempty"`
	PairingAfter   *models.PairingState `json:"pairing_after,omitempty"`
}

func MCPTaskPreview(reopen bool) func(context.Context, int64, MCPTaskChange) (MCPTaskImpact, error) {
	return func(ctx context.Context, accountID int64, input MCPTaskChange) (MCPTaskImpact, error) {
		q, err := writableTodos(ctx, accountID)
		if err != nil {
			return MCPTaskImpact{}, err
		}
		task, err := q.WhereIn("kind", mcpTaskKinds(ctx, accountID)).WhereEq("id", input.TaskID).First[models.Todo](ctx)
		if err != nil {
			return MCPTaskImpact{}, notFound[models.Todo](err)
		}
		if (task.ResolvedAt != nil) != reopen {
			return MCPTaskImpact{}, apierr.Conflict("TASK_STATE_CHANGED", "Task already has the requested state")
		}
		impact := MCPTaskImpact{Kind: task.Kind, BankMovementID: task.BankMovementID}
		if task.BankMovementID != nil {
			movement, err := Find[models.BankMovement](ctx, accountID, *task.BankMovementID)
			if err != nil {
				return MCPTaskImpact{}, err
			}
			switch {
			case reopen && movement.PairingState == models.PairingDismissed:
				impact.PairingAfter = new(models.PairingUnpaired)
			case !reopen && movement.Origin == models.MovementImport && movement.MatchedInvoicePaymentID == nil && movement.MatchedExpensePaymentID == nil:
				impact.PairingAfter = new(models.PairingDismissed)
			}
		}
		return impact, nil
	}
}

type MCPRecipientSchedule struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type MCPContactEffect struct {
	Previous  string                 `json:"previous_email"`
	Recipient string                 `json:"new_email"`
	Schedules []MCPRecipientSchedule `json:"automatic_invoice_templates"`
}

func MCPPreviewContactUpdate(ctx context.Context, accountID int64, in MCPContactUpdate) (MCPContactEffect, error) {
	var effect MCPContactEffect
	if in.Email == nil {
		return effect, nil
	}
	c, err := findForUpdate[models.Contact](ctx, accountID, in.ContactID)
	if err != nil {
		return effect, err
	}
	changes, err := in.changes(ctx)
	if err != nil {
		return effect, err
	}
	effect.Previous = ValueOr(c.Email, "")
	effect.Recipient = ValueOr(changes.Email.Value, "")
	if effect.Previous == effect.Recipient {
		return effect, nil
	}
	effect.Schedules, err = db.Table("generators").WhereEq("account_id", accountID).WhereEq("contact_id", c.ID).WhereEq("active", true).WhereEq("recurring", true).WhereEq("send_email", true).WhereRaw("(end_on is null or next_occurrence_on is null or next_occurrence_on <= end_on)").OrderBy("id").LockForUpdate().Select("id", "name").Get[MCPRecipientSchedule](ctx)
	return effect, err
}
