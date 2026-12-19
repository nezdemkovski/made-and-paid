package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/registries"
	"app/support/registries/ares"
)

func AresContacts() *model.Builder[models.Contact] {
	return model.Query[models.Contact]().WhereEq("country", ares.HomeCountry).WhereEq("archived", false).
		WhereRaw(models.IdentityCodeMatches("identities"), registrationKey(ares.HomeCountry), "^[0-9]{6,8}$").
		WhereRaw(`exists (select 1 from companies c left join document_settings d on d.account_id = c.account_id
 where c.account_id = contacts.account_id and c.country = ?
 and coalesce(d.registry_updates, ?) <> ? and coalesce(contacts.update_from_ares, d.registry_updates = ?, true))`, ares.HomeCountry, models.RegistryUpdatesOn, models.RegistryUpdatesDisabled, models.RegistryUpdatesOn)
}

func RefreshContactFromAres(ctx context.Context, accountID, id int64) error {
	eligible := func() *model.Builder[models.Contact] {
		return AresContacts().WhereEq("account_id", accountID).WhereEq("id", id)
	}
	before, err := eligible().First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	registration := RegistrationCode(before.Identities.V)
	company, err := LookUpCompany(ctx, accountID, registration)
	if errors.Is(err, registries.ErrNotFound) || errors.Is(err, registries.ErrInvalidID) {
		return nil
	}
	if err != nil {
		return err
	}
	if company.Country != ares.HomeCountry || RegistrationCode(company.Identities) != fmt.Sprintf("%08s", registration) || strings.TrimSpace(company.Name) == "" || company.City == nil || company.Zip == nil {
		return nil
	}
	if company.VatNo != nil {
		if _, err := registries.ParseVatNo(company.Country, *company.VatNo); err != nil {
			return nil
		}
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		match, _ := registrationMatch(ares.HomeCountry, registration)
		c, err := eligible().WhereJSONContains("identities", match).WhereEq("updated_at", before.UpdatedAt).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		changes := db.Values{}
		if c.Name != company.Name {
			changes["name"] = company.Name
		}
		update := func(field string, old, next *string) {
			if ValueOr(old, "") != ValueOr(next, "") {
				changes[field] = next
			}
		}
		update("street", c.Street, company.Street)
		update("city", c.City, company.City)
		update("zip", c.Zip, company.Zip)
		update("vat_no", c.VatNo, company.VatNo)
		if company.LegalForm != nil {
			update("legal_form", c.LegalForm, company.LegalForm)
		}
		if len(changes) == 0 {
			return nil
		}
		if err := model.Update(ctx, &c, changes); err != nil {
			return err
		}
		return LogEvent(ctx, accountID, models.EventContactUpdated, EventRefs{ContactID: &id, Detail: new("ARES")})
	})
}
