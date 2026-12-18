package estimates

import (
	"cmp"
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/handlers/documentforms"
	"app/handlers/documentlists"
	"app/models"
	"app/support/apierr"
	"app/support/toast"
)

const perPage = 40

type EstimateListQuery struct {
	actions.DocumentListQuery
	Filter models.EstimateFilter `json:"filter,omitempty"`
	Sort   models.EstimateSort   `json:"sort,omitempty"`
	Order  models.SortOrder      `json:"order,omitempty"`
	DealID int64                 `json:"deal_id,omitempty"`
}

func (q *EstimateListQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Filter, rule.In(models.EstimateFilters...)),
		rule.Field(&q.Sort, rule.In(models.EstimateSorts...)),
		rule.Field(&q.Order, rule.In(models.SortOrders...)),
		rule.Field(&q.Statuses, rule.Each(rule.In(actions.EstimateStatuses...))),
		rule.Field(&q.Documents, rule.Max(0)),
	)
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[EstimateListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	accountID := models.CurrentAccountID(r)
	changed := events.AccountChanged{AccountID: accountID}
	match := q.Match(actions.EstimateSearchDates)
	filters := withDefaults(q)
	facets := actions.EstimateFacetsOf(r, filters.Filter, q.DealID, match)
	page := r.Page(perPage)
	return inertia.Render("Estimates/Index", inertia.Props{
		"estimates": inertia.Lazy(func(ctx context.Context) (*pagination.Paginator[models.EstimateListItem], error) {
			query := actions.EstimatesForList(ctx, q.Filter, q.DealID, match).Scope(models.Sorted[models.Estimate](q.Sort.Column(), q.Order))
			estimates, err := actions.PaginateEstimates(ctx, query, page)
			if err != nil {
				return nil, err
			}
			return estimates.WithQueryString().OnEachSide(4), nil
		}).Live(changed),
		"filters": filters, "filterOptions": models.EstimateFilters, "sortOptions": models.EstimateSorts,
		"tags": func(ctx context.Context) ([]models.TagRef, error) { return actions.TagsOf(ctx, accountID) },
		"summary": inertia.Lazy(func(ctx context.Context) (actions.EstimateSummary, error) {
			return actions.EstimateSummaryOf(ctx, q.DealID, match)
		}).Live(changed),
		"periodOptions": models.ListPeriodOptions(models.Today(r)), "moreOptions": actions.EstimateMoreOptions,
		"facets":         inertia.Defer(facets.All).Live(changed),
		"contactMatches": documentlists.ContactMatches(r, facets.Contacts),
	})
}

func Create(r *web.Request) *web.Response {
	q, err := r.Query[actions.EstimatePrefillQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	return form(r, "Estimates/Create", inertia.Props{"values": func(ctx context.Context) (actions.EstimateValues, error) {
		return actions.EstimatePrefillOf(ctx, accountID, q)
	}}, nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.EstimateForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.StoreEstimate(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	if form.Autosave {
		inertia.Flash(r, "draftId", id)
		return web.Back()
	}
	toast.Flash(r, "ESTIMATE_CREATED")
	return web.RedirectRoute("estimates.show", "estimate", id)
}

func Show(r *web.Request) *web.Response {
	view, err := r.Query[models.DocumentDialogQuery]()
	if err != nil {
		return web.Fail(err)
	}
	estimate, err := actions.FromRoute[models.Estimate](r)
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	return inertia.Render("Estimates/Show", inertia.Props{
		"dialog": view.Dialog,
		"estimate": inertia.Lazy(func(ctx context.Context) (actions.EstimateDetail, error) {
			return actions.EstimateDetailFrom(ctx, estimate)
		}).Live(events.AccountChanged{AccountID: accountID}),
		"tags": func(ctx context.Context) ([]models.TagRef, error) {
			return actions.TagsOf(ctx, accountID)
		},
		"events": inertia.Lazy(func(ctx context.Context) ([]models.EventView, error) {
			return actions.EventsOf(ctx, accountID, actions.EventFilter{EstimateID: estimate.ID})
		}).Live(events.AccountChanged{AccountID: accountID}),
		"emailDraft": inertia.Optional(apierr.Lookup(func(ctx context.Context) (actions.EmailDraft, error) {
			return actions.EstimateEmailDraftOf(ctx, accountID, estimate.ID)
		})),
	})
}

func Edit(r *web.Request) *web.Response {
	estimate, err := actions.FromRoute[models.Estimate](r)
	if err != nil {
		return web.Fail(err)
	}
	if estimate.DeletedAt != nil {
		actions.ErrEstimateDeleted.Flash(r)
		return web.RedirectRoute("estimates.show", &estimate)
	}
	props := documentforms.EditProps("estimate", estimate, actions.EstimateDetailFrom, actions.EstimateValuesOf)
	props["editVersion"] = estimate.EditVersion.String()
	return form(r, "Estimates/Edit", props, &estimate)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.EstimateForm]()
	if err != nil {
		return web.Fail(err)
	}
	estimate, err := actions.FromRoute[models.Estimate](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateEstimate(r, models.CurrentAccountID(r), estimate.ID, form); err != nil {
		return web.Fail(err)
	}
	if form.Autosave {
		inertia.Flash(r, "draftId", estimate.ID)
		return web.Back()
	}
	toast.Flash(r, "ESTIMATE_SAVED")
	return web.RedirectRoute("estimates.show", &estimate)
}

func Destroy(r *web.Request) *web.Response {
	estimate, err := actions.FromRoute[models.Estimate](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.TrashEstimate(r, models.CurrentAccountID(r), estimate.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "ESTIMATE_TRASHED")
	return web.RedirectRoute("estimates.index")
}

func withDefaults(q EstimateListQuery) EstimateListQuery {
	q.Filter = cmp.Or(q.Filter, models.EstimateFilterAll)
	q.Sort = cmp.Or(q.Sort, models.EstimateSortIssued)
	q.DocumentListQuery = q.Folded()
	return q
}
