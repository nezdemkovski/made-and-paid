package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
)

var (
	ErrDealFlowNotFound = apierr.NotFound("DEAL_FLOW_NOT_FOUND", "Deal type not found")
	errDealFlowInUse    = apierr.Conflict("DEAL_FLOW_IN_USE", "The deal type has deals, so it cannot be deleted")
	errDealStageInUse   = apierr.Conflict("DEAL_STAGE_IN_USE", "A stage that deals are in cannot be deleted")
)

type DealFlowPrefill struct {
	Name   string `json:"name"`
	Number int    `json:"number"`
}

type DealStageForm struct {
	ID   *int64 `json:"id,omitempty"`
	Name string `json:"name"`
}

func (f *DealStageForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)))
}

type DealFlowForm struct {
	Name   string          `json:"name"`
	Stages []DealStageForm `json:"stages"`
}

func (f *DealFlowForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Stages, rule.Required, rule.Min(1), rule.Max(50)),
	)
}

func DealFlowsOf(ctx context.Context, accountID int64) ([]models.DealFlow, error) {
	return accountDealFlows(accountID).OrderBy("id").Get(ctx)
}

func DealFlowOf(ctx context.Context, accountID, id int64) (models.DealFlow, error) {
	flow, err := accountDealFlows(accountID).Find(ctx, id)
	return flow, notFound[models.DealFlow](err)
}

func accountDealFlows(accountID int64) *model.Builder[models.DealFlow] {
	return model.Query[models.DealFlow]().Scope(models.InAccount[models.DealFlow](accountID)).WithCount("deals").
		WithWhere("stages", func(q *model.Builder[models.DealStage]) *model.Builder[models.DealStage] {
			return q.OrderBy("position").OrderBy("id").WithExists("deals")
		})
}

func DealFlowPrefillOf(ctx context.Context, accountID int64) (DealFlowPrefill, error) {
	n, err := model.Query[models.DealFlow]().WhereEq("account_id", accountID).Count(ctx)
	if err != nil {
		return DealFlowPrefill{}, err
	}
	return DealFlowPrefill{Number: n + 1}, nil
}

func StoreDealFlow(ctx context.Context, accountID int64, f DealFlowForm) (int64, error) {
	flow := models.DealFlow{AccountID: accountID, Name: f.Name}
	err := changeAccountData(ctx, accountID, func(ctx context.Context) error {
		if err := model.Create(ctx, &flow); err != nil {
			return err
		}
		for i, s := range f.Stages {
			if err := model.Create(ctx, &models.DealStage{DealFlowID: flow.ID, Name: s.Name, Position: i}); err != nil {
				return err
			}
		}
		return nil
	})
	return flow.ID, err
}

func UpdateDealFlow(ctx context.Context, accountID, id int64, f DealFlowForm) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		flow, err := Find[models.DealFlow](ctx, accountID, id)
		if err != nil {
			return err
		}
		existing, err := model.Query[models.DealStage]().WhereEq("deal_flow_id", flow.ID).Get(ctx)
		if err != nil {
			return err
		}
		kept := map[int64]bool{}
		for _, s := range f.Stages {
			if s.ID != nil {
				kept[*s.ID] = true
			}
		}
		var removed []int64
		own := map[int64]bool{}
		for _, s := range existing {
			own[s.ID] = true
			if !kept[s.ID] {
				removed = append(removed, s.ID)
			}
		}
		if len(removed) > 0 {
			used, err := model.Query[models.Deal]().WhereIn("deal_stage_id", removed).Exists(ctx)
			if err != nil {
				return err
			}
			if used {
				return errDealStageInUse
			}
			if _, err := model.Query[models.DealStage]().WhereIn("id", removed).Delete(ctx); err != nil {
				return err
			}
		}
		for i, s := range f.Stages {
			if s.ID != nil && own[*s.ID] {
				if _, err := model.Query[models.DealStage]().WhereEq("id", *s.ID).Update(ctx, db.Values{"name": s.Name, "position": i}); err != nil {
					return err
				}
				continue
			}
			if err := model.Create(ctx, &models.DealStage{DealFlowID: flow.ID, Name: s.Name, Position: i}); err != nil {
				return err
			}
		}
		err = model.Update(ctx, &flow, db.Values{"name": f.Name})
		return err
	})
}

func DeleteDealFlow(ctx context.Context, accountID, id int64) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		flow, err := Find[models.DealFlow](ctx, accountID, id)
		if err != nil {
			return err
		}
		used, err := model.Query[models.Deal]().WhereEq("deal_flow_id", flow.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if used {
			return errDealFlowInUse
		}
		err = model.Delete(ctx, &flow)
		return err
	})
}

func firstDealStage(ctx context.Context, flowID int64) (models.DealStage, error) {
	return model.Query[models.DealStage]().WhereEq("deal_flow_id", flowID).OrderBy("position").OrderBy("id").First(ctx)
}
