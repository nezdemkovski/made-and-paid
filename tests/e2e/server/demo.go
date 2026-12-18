package main

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"

	"app/actions"
	"app/database/factories"
	"app/models"
)

const (
	DemoEmail    = "demo@made-and-paid.test"
	DemoPassword = "demo-password-123"
)

func demo(ctx context.Context) error {
	password, err := hash.Make(ctx, DemoPassword)
	if err != nil {
		return err
	}
	user, created, err := model.FirstOrCreate[models.User](ctx,
		db.Values{"email": DemoEmail},
		db.Values{"name": "Demo", "password": password},
	)
	if err != nil {
		return err
	}
	if !created {
		return demoInvoicesOf(ctx, user.ID)
	}

	account := models.Account{Name: "Demo s.r.o."}
	if err := model.Create(ctx, &account); err != nil {
		return err
	}
	now := date.Now(ctx)
	membership := models.Membership{
		AccountID: account.ID, UserID: &user.ID, Email: user.Email, Role: models.RoleOwner,
		Sections: db.NewJSON([]models.Section{}), IsDefault: true, InvitedAt: now, AcceptedAt: &now,
	}
	if err := model.Create(ctx, &membership); err != nil {
		return err
	}
	if err := model.Create(ctx, &models.Company{AccountID: account.ID, Country: factories.SampleCountry, TimeZone: models.CompanyDefaults[factories.SampleCountry].TimeZone, VatMode: models.VatModeNonPayer}); err != nil {
		return err
	}
	contacts, err := factories.Contact.For(&account).CreateMany(ctx, 12)
	if err != nil {
		return err
	}
	return demoInvoices(ctx, account.ID, contacts)
}

var demoLines = [][]models.DocumentLine{
	{{Name: "Konzultace", Quantity: numeric.MustParse("8"), UnitName: "hod", UnitPrice: numeric.MustParse("1200")}},
	{{Name: "Webové stránky", Quantity: numeric.MustParse("1"), UnitPrice: numeric.MustParse("24500")}},
	{
		{Name: "Grafický návrh", Quantity: numeric.MustParse("1"), UnitPrice: numeric.MustParse("9800")},
		{Name: "Tisk letáků", Quantity: numeric.MustParse("500"), UnitName: "ks", UnitPrice: numeric.MustParse("3.40")},
	},
}

func demoInvoicesOf(ctx context.Context, userID int64) error {
	membership, err := model.Query[models.Membership]().WhereEq("user_id", userID).WhereEq("role", models.RoleOwner).First(ctx)
	if err != nil {
		return err
	}
	if seeded, err := model.Query[models.Invoice]().WhereEq("account_id", membership.AccountID).Exists(ctx); err != nil || seeded {
		return err
	}
	contacts, err := model.Query[models.Contact]().WhereEq("account_id", membership.AccountID).Get(ctx)
	if err != nil || len(contacts) == 0 {
		return err
	}
	return demoInvoices(ctx, membership.AccountID, contacts)
}

func demoInvoices(ctx context.Context, accountID int64, contacts []models.Contact) error {
	ctx, err := actions.WithAccountLocation(ctx, accountID)
	if err != nil {
		return err
	}
	today := models.Today(ctx)
	for i := range 9 {
		contact := contacts[i%len(contacts)].ID
		id, err := actions.StoreInvoice(ctx, accountID, actions.InvoiceForm{
			Lines:     demoLines[i%len(demoLines)],
			IssuedOn:  today.AddDays(-12 * i),
			ContactID: validation.Sometimes[*int64]{Value: &contact, Present: true},
		})
		if err != nil {
			return err
		}
		if i%3 == 1 {
			if err := actions.PayInvoice(ctx, accountID, id); err != nil {
				return err
			}
		}
	}
	return nil
}
