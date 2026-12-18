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

type DealStageView struct {
	models.DealStage
	InUse bool `json:"in_use"`
}

type DealFlowView struct {
	ID        int64           `json:"id"`
	Name      string          `json:"name"`
	Stages    []DealStageView `json:"stages"`
	DealCount int             `json:"deal_count"`
}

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

type dealStageRow struct {
	models.DealStage
	InUse bool `db:"in_use"`
}

type dealFlowCount struct {
	ID    int64 `db:"id"`
	Deals int   `db:"deals"`
}

func DealFlowsOf(ctx context.Context, accountID int64) ([]DealFlowView, error) {
	flows, err := model.Query[models.DealFlow]().WhereEq("account_id", accountID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	return dealFlowViews(ctx, flows)
}

func DealFlowOf(ctx context.Context, accountID, id int64) (DealFlowView, error) {
	flow, err := Find[models.DealFlow](ctx, accountID, id)
	if err != nil {
		return DealFlowView{}, err
	}
	views, err := dealFlowViews(ctx, []models.DealFlow{flow})
	if err != nil {
		return DealFlowView{}, err
	}
	return views[0], nil
}

func dealFlowViews(ctx context.Context, flows []models.DealFlow) ([]DealFlowView, error) {
	if len(flows) == 0 {
		return []DealFlowView{}, nil
	}
	ids := db.In(idsOf(flows, func(f models.DealFlow) int64 { return f.ID }))
	stages, err := db.Select[dealStageRow](ctx, `select s.*, exists(select 1 from deals d where d.deal_stage_id = s.id) as in_use
		from deal_stages s where s.deal_flow_id in (?) order by s.position, s.id`, ids)
	if err != nil {
		return nil, err
	}
	counts, err := db.Select[dealFlowCount](ctx, `select f.id, count(d.id) as deals from deal_flows f
		left join deals d on d.deal_flow_id = f.id where f.id in (?) group by f.id`, ids)
	if err != nil {
		return nil, err
	}
	deals := map[int64]int{}
	for _, c := range counts {
		deals[c.ID] = c.Deals
	}
	list := make([]DealFlowView, 0, len(flows))
	for _, f := range flows {
		v := DealFlowView{ID: f.ID, Name: f.Name, Stages: []DealStageView{}, DealCount: deals[f.ID]}
		for _, s := range stages {
			if s.DealFlowID == f.ID {
				v.Stages = append(v.Stages, DealStageView{DealStage: s.DealStage, InUse: s.InUse})
			}
		}
		list = append(list, v)
	}
	return list, nil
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
