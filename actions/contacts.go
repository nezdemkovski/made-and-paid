package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/support/apierr"
	"app/support/registries"
)

var (
	ErrContactNotFound = apierr.NotFound("CONTACT_NOT_FOUND", "Contact not found")
	errContactInUse    = apierr.Conflict("CONTACT_IN_USE", "The contact has documents and can't be deleted; merge it with another contact instead")
)

func DeleteContact(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		c, err := findForUpdate[models.Contact](ctx, accountID, id)
		if err != nil {
			return err
		}
		for _, documents := range []string{"invoices", "expenses"} {
			used, err := db.Table(documents).WhereEq("contact_id", c.ID).Exists(ctx)
			if err != nil {
				return err
			}
			if used {
				return errContactInUse
			}
		}
		if err := LogEvent(ctx, accountID, models.EventContactDeleted, EventRefs{ContactID: &id, Detail: &c.Name}); err != nil {
			return err
		}
		if err := model.Delete(ctx, &c); err != nil {
			if apierr.IsForeignKeyViolation(err) {
				return errContactInUse
			}
			return err
		}
		return nil
	})
}

const registrySearchLimit = 100

type ContactRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ContactRegistration struct {
	Country        string `json:"country,omitempty" transform:"uppercase"`
	RegistrationNo string `json:"registration_no,omitempty"`
}

type ContactDuplicate struct {
	Country        string      `json:"country"`
	RegistrationNo string      `json:"registration_no"`
	Contact        *ContactRef `json:"contact"`
}

func DuplicateContact(ctx context.Context, accountID int64, registration ContactRegistration, except int64) (ContactDuplicate, error) {
	country := registration.Country
	if country == "" {
		country = currentCountry(ctx)
	}
	registrationNo := strings.Join(strings.Fields(registration.RegistrationNo), "")
	if registrationNo == "" {
		return ContactDuplicate{}, nil
	}
	found, err := model.Query[models.Contact]().
		WhereEq("account_id", accountID).WhereEq("country", country).WhereEq("registration_no", registrationNo).WhereNe("id", except).
		OrderBy("id").Limit(1).Get(ctx)
	if err != nil || len(found) == 0 {
		return ContactDuplicate{}, err
	}
	return ContactDuplicate{Country: country, RegistrationNo: registrationNo, Contact: &ContactRef{ID: found[0].ID, Name: found[0].Name}}, nil
}

func SearchRegistry(ctx context.Context, accountID int64, query string) ([]registries.RegistrySuggestion, error) {
	if query == "" || len(query) > registrySearchLimit {
		return []registries.RegistrySuggestion{}, nil
	}
	registry, err := registryOf(ctx, accountID)
	if err != nil {
		return nil, err
	}
	return registry.Search(ctx, query)
}

func LookUpCompany(ctx context.Context, accountID int64, registrationNo string) (registries.RegistryCompany, error) {
	registry, err := registryOf(ctx, accountID)
	if err != nil {
		return registries.RegistryCompany{}, err
	}
	return registry.Lookup(ctx, registrationNo)
}

func registryOf(ctx context.Context, accountID int64) (registries.Registry, error) {
	company, err := CompanyOf(ctx, accountID)
	if err != nil {
		return nil, err
	}
	registry, ok := services.From(ctx).Registries[company.Country]
	if !ok {
		return nil, registries.ErrCountryUnsupported
	}
	return registry, nil
}
