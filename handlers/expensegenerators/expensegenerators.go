package expensegenerators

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

type previewInput struct {
	actions.ExpenseForm
	StartOn *date.Date `json:"start_on,omitempty"`
}

func Index(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	list, err := actions.ExpenseGeneratorsForList(accountID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	views, err := actions.ExpenseGeneratorViews(r, accountID, list)
	if err != nil {
		return web.Fail(err)
	}
	changed := events.AccountChanged{AccountID: accountID}
	return inertia.Render("ExpenseGenerators/Index", inertia.Props{
		"generators": inertia.Live(views, changed),
		"stats": inertia.Lazy(func(ctx context.Context) (actions.RecurringExpenseStats, error) {
			return actions.RecurringExpenseStatsOf(ctx, accountID)
		}).Live(changed),
	})
}

func Create(r *web.Request) *web.Response {
	q, err := r.Query[actions.ExpenseGeneratorPrefillQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	return form(r, "ExpenseGenerators/Create", inertia.Props{"values": func(ctx context.Context) (actions.ExpenseGeneratorValues, error) {
		return actions.ExpenseGeneratorPrefillOf(ctx, accountID, q)
	}})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ExpenseGeneratorForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.StoreExpenseGenerator(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "EXPENSE_GENERATOR_CREATED")
	return web.RedirectRoute("expense-generators.show", "expense_generator", id)
}

func Show(r *web.Request) *web.Response {
	generator, err := actions.FromRoute[models.ExpenseGenerator](r)
	if err != nil {
		return web.Fail(err)
	}
	g, err := actions.ExpenseGeneratorViewOf(r, models.CurrentAccountID(r), generator.ID)
	if err != nil {
		return web.Fail(err)
	}
	changed := events.AccountChanged{AccountID: models.CurrentAccountID(r)}
	return inertia.Render("ExpenseGenerators/Show", inertia.Props{"generator": inertia.Live(g, changed), "resumeOn": inertia.Live(actions.ExpenseGeneratorResumeOn(r, g.ExpenseGenerator), changed)})
}

func Edit(r *web.Request) *web.Response {
	generator, err := actions.FromRoute[models.ExpenseGenerator](r)
	if err != nil {
		return web.Fail(err)
	}
	g, err := actions.ExpenseGeneratorViewOf(r, models.CurrentAccountID(r), generator.ID)
	if err != nil {
		return web.Fail(err)
	}
	company, err := actions.CompanyOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return form(r, "ExpenseGenerators/Edit", inertia.Props{"generator": g, "values": actions.ExpenseGeneratorValuesOf(g.ExpenseGenerator, company)})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ExpenseGeneratorForm]()
	if err != nil {
		return web.Fail(err)
	}
	generator, err := actions.FromRoute[models.ExpenseGenerator](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateExpenseGenerator(r, models.CurrentAccountID(r), generator.ID, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "EXPENSE_GENERATOR_SAVED")
	return web.RedirectRoute("expense-generators.show", &generator)
}

func Destroy(r *web.Request) *web.Response {
	generator, err := actions.FromRoute[models.ExpenseGenerator](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteExpenseGenerator(r, models.CurrentAccountID(r), generator.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "EXPENSE_GENERATOR_DELETED")
	return web.RedirectRoute("expense-generators.index")
}

var expenseGeneratorForm = documentforms.Form{
	Contacts:  []models.ContactType{models.ContactSupplier, models.ContactBoth},
	Defaults:  actions.ExpenseDefaultsOf,
	Inventory: models.InventoryForExpenses,
	Tags:      true,
}

func form(r *web.Request, component string, props inertia.Props) *web.Response {
	accountID := models.CurrentAccountID(r)
	props["documentTypes"], props["paymentMethods"], props["currencies"] = models.ExpenseDocumentTypes, models.PaymentMethods, actions.CurrencyOptions(r)
	props["vatPriceModes"], props["periodUnits"] = models.VatPriceModes, models.RecurrenceUnits
	documentforms.Calculation(r, props, "preview", previewInput{}, func(ctx context.Context, in previewInput) (*actions.ExpensePreview, error) {
		f := in.ExpenseForm
		f.IssuedOn = models.Today(ctx)
		if in.StartOn != nil {
			f.IssuedOn = *in.StartOn
		}
		return actions.ExpensePreviewOf(ctx, accountID, f, nil)
	})
	return expenseGeneratorForm.Render(r, component, props)
}
