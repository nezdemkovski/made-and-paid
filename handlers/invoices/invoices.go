package invoices

import (
	"cmp"
	"context"
	"errors"

	laravel "go.laravel.com"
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

type InvoiceListQuery struct {
	actions.DocumentListQuery
	Focus  validation.Sometimes[*string] `json:"focus,omitzero"`
	Filter models.InvoiceFilter          `json:"filter,omitempty"`
	Sort   models.InvoiceSort            `json:"sort,omitempty"`
	Order  models.SortOrder              `json:"order,omitempty"`
}

func (q *InvoiceListQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Filter, rule.In(models.InvoiceFilters...)),
		rule.Field(&q.Sort, rule.In(models.InvoiceSorts...)),
		rule.Field(&q.Order, rule.In(models.SortOrders...)),
		rule.Field(&q.Statuses, rule.Each(rule.In(models.ExportInvoiceStatuses...))),
		rule.Field(&q.Documents, rule.Each(rule.In(models.DocumentTypes...))),
	)
}

func (q InvoiceListQuery) match() actions.DocumentListMatch {
	return q.Match(actions.InvoiceSearchDates)
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[InvoiceListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	accountID := models.CurrentAccountID(r)
	changed := events.AccountChanged{AccountID: accountID}
	match := q.match()
	filters := withDefaults(q)
	facets := actions.InvoiceFacetsOf(r, filters.Filter, match)
	page := r.Page(perPage)
	return inertia.Render("Invoices/Index", inertia.Props{
		"focus": q.Focus.Present,
		"invoices": inertia.Lazy(func(ctx context.Context) (*pagination.Paginator[models.InvoiceListItem], error) {
			query := actions.InvoicesForList(ctx, &q.Filter, match).Scope(models.Sorted[models.Invoice](q.Sort.Column(), q.Order))
			invoices, err := actions.PaginateInvoices(ctx, query, page)
			if err != nil {
				return nil, err
			}
			return invoices.WithQueryString().OnEachSide(4), nil
		}).Live(changed),
		"filters": filters, "sortOptions": models.InvoiceSorts,
		"periodOptions": models.ListPeriodOptions(models.Today(r)), "moreOptions": actions.InvoiceMoreOptions,
		"tags": func(ctx context.Context) ([]models.TagRef, error) {
			return actions.TagsOf(ctx, accountID)
		},
		"tabs": inertia.Defer(func(ctx context.Context) (actions.InvoiceTabs, error) {
			return actions.InvoiceTabsOf(ctx, match)
		}).Live(changed),
		"selection": inertia.Optional(apierr.Lookup(func(ctx context.Context) (actions.SearchSummary, error) {
			sel, err := r.Query[actions.SelectionQuery]()
			if err != nil {
				return actions.SearchSummary{}, err
			}
			return actions.InvoiceSelectionOf(ctx, sel.Selected)
		})),
		"facets":         inertia.Defer(facets.All).Live(changed),
		"contactMatches": documentlists.ContactMatches(r, facets.Contacts),
	})
}

func Create(r *web.Request) *web.Response {
	q, err := r.Query[actions.InvoicePrefillQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	return form(r, "Invoices/Create", inertia.Props{
		"values": func(ctx context.Context) (actions.InvoicePrefill, error) {
			return actions.InvoicePrefillOf(ctx, accountID, q)
		},
		"kindLinks": func(ctx context.Context) (map[actions.NewInvoiceKind]string, error) {
			return actions.InvoiceKindLinksOf(ctx, q)
		},
	}, nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.InvoiceForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.StoreInvoice(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	if form.Autosave {
		inertia.Flash(r, "draftId", id)
		return web.Back()
	}
	return saved(r, id, form, "INVOICE_CREATED")
}

func saved(r *web.Request, id int64, form actions.InvoiceForm, code string) *web.Response {
	if form.NextStep == "" || (form.Draft != nil && *form.Draft) {
		toast.Flash(r, code)
		return web.RedirectRoute("invoices.show", "invoice", id)
	}
	if form.NextStep == actions.NextNewInvoice {
		i, err := actions.Find[models.Invoice](r, models.CurrentAccountID(r), id)
		if err != nil {
			return web.Fail(err)
		}
		toast.FlashWith(r, "INVOICE_ISSUED", map[string]any{"number": i.Number})
		return web.RedirectRoute("invoices.create")
	}
	toast.Flash(r, code)
	return web.RedirectRoute("invoices.show", "invoice", id, "dialog", string(form.NextStep))
}

type EmailDraftQuery struct {
	EmailKind models.EmailKind `json:"email_kind,omitempty"`
}

func Show(r *web.Request) *web.Response {
	view, err := r.Query[models.DocumentDialogQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	invoice, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	detail := laravel.Once(func(ctx context.Context) (actions.InvoiceDetail, error) {
		return actions.InvoiceDetailFrom(ctx, invoice)
	})
	return inertia.Render("Invoices/Show", inertia.Props{
		"invoice":   inertia.Lazy(detail).Live(events.AccountChanged{AccountID: accountID}),
		"dialog":    view.Dialog,
		"emailKind": view.EmailKind,
		"tags":      func(ctx context.Context) ([]models.TagRef, error) { return actions.TagsOf(ctx, accountID) },
		"events": inertia.Lazy(func(ctx context.Context) ([]models.EventView, error) {
			return actions.EventsOf(ctx, accountID, actions.EventFilter{InvoiceID: invoice.ID})
		}).Live(events.AccountChanged{AccountID: accountID}),
		"paymentAccounts": func(ctx context.Context) ([]actions.PaymentAccount, error) {
			return actions.PaymentAccountsOf(ctx, accountID, invoice.Currency, invoice.BankAccountID)
		},
		"paymentEmailDefaults": func(ctx context.Context) (actions.PaymentEmailDefaults, error) {
			return actions.PaymentEmailDefaultsOf(ctx, accountID)
		},
		"emailDraft": inertia.Optional(apierr.Lookup(func(ctx context.Context) (actions.EmailDraft, error) {
			q, err := r.Query[EmailDraftQuery]()
			if err != nil {
				return actions.EmailDraft{}, err
			}
			return actions.InvoiceEmailDraftOf(ctx, accountID, invoice.ID, q.EmailKind)
		})),
		"proformaFollowups": models.ProformaFollowups,
		"eInvoiceBlocked":   actions.InvoiceEInvoiceBlocked(invoice),
		"cashReceipt": inertia.Optional(func(ctx context.Context) (*actions.CashVoucher, error) {
			filter, err := r.Query[actions.CashVoucherQuery]()
			if err != nil {
				return nil, err
			}
			return filter.InvoiceCashReceipt(ctx, invoice)
		}),
	})
}

func Edit(r *web.Request) *web.Response {
	invoice, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	if refused, ok := errors.AsType[*apierr.Error](actions.AssertInvoiceUnlocked(invoice)); ok {
		refused.Flash(r)
		return web.RedirectRoute("invoices.show", &invoice)
	}
	if invoice.Draft && invoice.VATTurnoverClass != nil {
		company, err := actions.CompanyOf(r, invoice.AccountID)
		if err != nil {
			return web.Fail(err)
		}
		if actions.ObsoleteDraftExclusion(invoice, company) {
			invoice.VATTurnoverClass = nil
		}
	}
	props := documentforms.EditProps("invoice", invoice, actions.InvoiceDetailFrom, actions.InvoiceValuesOf)
	props["editVersion"] = invoice.EditVersion.String()
	return form(r, "Invoices/Edit", props, &invoice)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.InvoiceForm]()
	if err != nil {
		return web.Fail(err)
	}
	invoice, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateInvoice(r, models.CurrentAccountID(r), invoice.ID, form); err != nil {
		return web.Fail(err)
	}
	if form.Autosave {
		inertia.Flash(r, "draftId", invoice.ID)
		return web.Back()
	}
	return saved(r, invoice.ID, form, "INVOICE_SAVED")
}

func Destroy(r *web.Request) *web.Response {
	invoice, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.TrashInvoice(r, models.CurrentAccountID(r), invoice.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "INVOICE_TRASHED")
	return web.RedirectRoute("invoices.index")
}

func withDefaults(q InvoiceListQuery) InvoiceListQuery {
	q.Filter = cmp.Or(q.Filter, models.InvoiceFilterAll)
	q.Sort = cmp.Or(q.Sort, models.InvoiceSortIssued)
	q.DocumentListQuery = q.Folded()
	return q
}
