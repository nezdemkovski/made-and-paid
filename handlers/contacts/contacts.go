package contacts

import (
	"cmp"
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/handlers/bankdetails"
	"app/models"
	"app/support/apierr"
	"app/support/emails"
	"app/support/registries"
	"app/support/toast"
)

const perPage = 50

type ContactFilters struct {
	Q        string             `json:"q,omitempty"`
	Type     models.ContactType `json:"type,omitempty"`
	Archived bool               `json:"archived,omitempty"`
}

func (f *ContactFilters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Type, rule.In(models.ContactTypes...)))
}

type ContactLookup struct {
	bankdetails.Lookup
	Search string `json:"search,omitempty"`
	actions.ContactRegistration
	VatNo string `json:"vat_no,omitempty"`
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[ContactFilters]()
	if err != nil {
		return web.Fail(err)
	}

	page, err := actions.ContactsIn(models.CurrentAccountID(r), actions.ContactListQuery{
		Q: q.Q, Type: q.Type, Archived: &q.Archived,
	}).Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	page = page.WithQueryString().OnEachSide(4)
	return inertia.Render("Contacts/Index", inertia.Props{"contacts": inertia.Live(page, events.AccountChanged{AccountID: models.CurrentAccountID(r)}), "filters": q, "types": models.ContactTypes})
}

func Create(r *web.Request) *web.Response {
	q, err := r.Query[ContactFilters]()
	if err != nil {
		return web.Fail(err)
	}
	return form(r, "Contacts/Create", inertia.Props{"type": cmp.Or(q.Type, models.ContactCustomer)}, 0)
}

type StoreQuery struct {
	Inline bool `json:"inline,omitempty"`
}

func Store(r *web.Request) *web.Response {
	q, err := r.Query[StoreQuery]()
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[actions.ContactForm]()
	if err != nil {
		return web.Fail(err)
	}
	c, err := actions.StoreContact(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "CONTACT_CREATED")
	if q.Inline {
		inertia.Flash(r, "createdContactId", c.ID)
		return web.Back()
	}
	return web.RedirectRoute("contacts.show", &c)
}

func Show(r *web.Request) *web.Response {
	c, err := actions.FromRoute[models.Contact](r)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"contact": inertia.Live(c, events.AccountChanged{AccountID: c.AccountID})}
	if err := detailProps(r, c, props); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Contacts/Show", props)
}

func Edit(r *web.Request) *web.Response {
	c, err := actions.FromRoute[models.Contact](r)
	if err != nil {
		return web.Fail(err)
	}
	return form(r, "Contacts/Edit", inertia.Props{"contact": c, "editVersion": c.EditVersion.String()}, c.ID)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ContactForm]()
	if err != nil {
		return web.Fail(err)
	}
	contact, err := actions.FromRoute[models.Contact](r)
	if err != nil {
		return web.Fail(err)
	}
	c, err := actions.UpdateContact(r, models.CurrentAccountID(r), contact.ID, form)
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "CONTACT_SAVED")
	return web.RedirectRoute("contacts.show", &c)
}

func Destroy(r *web.Request) *web.Response {
	contact, err := actions.FromRoute[models.Contact](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteContact(r, models.CurrentAccountID(r), contact.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "CONTACT_DELETED")
	return web.RedirectRoute("contacts.index")
}

func form(r *web.Request, component string, props inertia.Props, except int64) *web.Response {
	lookup, err := r.Query[ContactLookup]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	props["countries"] = models.CompanyCountries
	props["types"], props["currencies"], props["languages"], props["webinvoiceHistories"] = models.ContactTypes, actions.CurrencyOptions(r), models.Languages, models.WebinvoiceHistories
	props["emailPlaceholders"] = map[models.EmailKind][]string{
		models.EmailInvoice:  emails.PlaceholdersFor(models.EmailInvoice),
		models.EmailEstimate: emails.PlaceholdersFor(models.EmailEstimate),
	}
	props["bankDetails"] = lookup.Details()
	props["registrySuggestions"] = inertia.Optional(apierr.Lookup(func(ctx context.Context) ([]registries.RegistrySuggestion, error) {
		return actions.SearchRegistry(ctx, accountID, lookup.Search)
	}))
	props["registryCompany"] = inertia.Optional(apierr.Lookup(func(ctx context.Context) (*registries.RegistryCompany, error) {
		if lookup.RegistrationNo == "" {
			return nil, nil
		}
		company, err := actions.LookUpCompany(ctx, accountID, lookup.RegistrationNo)
		return &company, err
	}))
	props["vies"] = inertia.Optional(func(ctx context.Context) (*registries.VIESCheck, error) {
		if lookup.VatNo == "" {
			return nil, nil
		}
		return &registries.VIESCheck{VatNo: lookup.VatNo, Result: registries.CheckVIES(ctx, lookup.VatNo)}, nil
	})
	props["duplicate"] = inertia.Optional(func(ctx context.Context) (actions.ContactDuplicate, error) {
		return actions.DuplicateContact(ctx, accountID, lookup.ContactRegistration, except)
	})
	return inertia.Render(component, props)
}
