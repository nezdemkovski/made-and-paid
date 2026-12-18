package generators

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/handlers/documentforms"
	"app/models"
	"app/support/toast"
)

type GeneratorListQuery struct {
	Recurring *bool  `json:"recurring,omitempty"`
	Q         string `json:"q,omitempty"`
}

type previewInput struct {
	actions.InvoiceForm
	StartOn *date.Date `json:"start_on,omitempty"`
}

var generatorDocumentTypes = []models.DocumentType{models.DocumentTypeInvoice, models.DocumentTypeProforma}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[GeneratorListQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	query := actions.GeneratorsForList(accountID, q.Recurring, q.Q)
	list, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	views, err := actions.GeneratorViews(r, accountID, list)
	if err != nil {
		return web.Fail(err)
	}
	changed := events.AccountChanged{AccountID: accountID}
	return inertia.Render("Generators/Index", inertia.Props{
		"generators": inertia.Live(views, changed), "filters": q,
		"stats": inertia.Lazy(func(ctx context.Context) (actions.RecurringInvoiceStats, error) {
			return actions.RecurringInvoiceStatsOf(ctx, accountID)
		}).Live(changed),
	})
}

func Create(r *web.Request) *web.Response {
	q, err := r.Query[actions.GeneratorPrefillQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	return form(r, "Generators/Create", inertia.Props{"values": func(ctx context.Context) (actions.GeneratorValues, error) {
		return actions.GeneratorPrefillOf(ctx, accountID, q)
	}})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.GeneratorForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.StoreGenerator(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "GENERATOR_CREATED")
	return web.RedirectRoute("generators.show", "generator", id)
}

func Show(r *web.Request) *web.Response {
	generator, err := actions.FromRoute[models.Generator](r)
	if err != nil {
		return web.Fail(err)
	}
	g, err := actions.GeneratorViewOf(r, models.CurrentAccountID(r), generator.ID)
	if err != nil {
		return web.Fail(err)
	}
	changed := events.AccountChanged{AccountID: models.CurrentAccountID(r)}
	return inertia.Render("Generators/Show", inertia.Props{"generator": inertia.Live(g, changed), "resumeOn": inertia.Live(actions.GeneratorResumeOn(r, g.Generator), changed)})
}

func Edit(r *web.Request) *web.Response {
	generator, err := actions.FromRoute[models.Generator](r)
	if err != nil {
		return web.Fail(err)
	}
	g, err := actions.GeneratorViewOf(r, models.CurrentAccountID(r), generator.ID)
	if err != nil {
		return web.Fail(err)
	}
	return form(r, "Generators/Edit", inertia.Props{"generator": g, "values": actions.GeneratorValuesOf(r, g.Generator)})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.GeneratorForm]()
	if err != nil {
		return web.Fail(err)
	}
	generator, err := actions.FromRoute[models.Generator](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateGenerator(r, models.CurrentAccountID(r), generator.ID, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "GENERATOR_SAVED")
	return web.RedirectRoute("generators.show", &generator)
}

func Destroy(r *web.Request) *web.Response {
	generator, err := actions.FromRoute[models.Generator](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteGenerator(r, models.CurrentAccountID(r), generator.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "GENERATOR_DELETED")
	return web.RedirectRoute("generators.index")
}

var generatorForm = documentforms.Form{
	Contacts:     []models.ContactType{models.ContactCustomer, models.ContactBoth},
	Defaults:     actions.DocumentDefaultsOf,
	Inventory:    models.InventoryForInvoices,
	BankAccounts: true,
	Discount:     true,
}

func form(r *web.Request, component string, props inertia.Props) *web.Response {
	accountID := models.CurrentAccountID(r)
	props["documentTypes"], props["paymentMethods"], props["currencies"] = generatorDocumentTypes, models.PaymentMethods, actions.CurrencyOptions(r)
	props["languages"], props["ibanVisibilities"] = models.Languages, models.IbanVisibilities
	props["vatPriceModes"], props["periodUnits"] = models.VatPriceModes, models.RecurrenceUnits
	documentforms.Calculation(r, props, "preview", previewInput{}, func(ctx context.Context, in previewInput) (*actions.InvoicePreview, error) {
		f := in.InvoiceForm
		f.IssuedOn = models.Today(ctx)
		if in.StartOn != nil {
			f.IssuedOn = *in.StartOn
		}
		return actions.InvoicePreviewOf(ctx, accountID, f, nil)
	})
	return generatorForm.Render(r, component, props)
}
