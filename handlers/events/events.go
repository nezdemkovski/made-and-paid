package events

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type EventQuery struct {
	Category models.EventCategory `json:"category,omitempty"`
}

func (q *EventQuery) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Category, rule.In(models.EventCategories...)))
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[EventQuery]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := actions.EventPageOf(r, models.CurrentAccountID(r), actions.EventFilter{Category: q.Category}, r.Page(actions.EventsPerPage))
	if err != nil {
		return web.Fail(err)
	}
	page = page.WithQueryString().OnEachSide(4)
	return inertia.Render("Events/Index", inertia.Props{"events": page, "filters": q, "categories": models.EventCategories, "feeds": actions.CurrentFeedLinks})
}
