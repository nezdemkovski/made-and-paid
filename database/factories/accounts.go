package factories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

const SampleCountry = "CZ"

const InvitationToken = "invitation-token-for-tests"

var Account = factory.New(func(fake *factory.Faker) models.Account {
	return models.Account{Name: fake.Company()}
}).AfterCreating(func(ctx context.Context, account *models.Account) error {
	return model.Create(ctx, &models.Company{AccountID: account.ID, Country: SampleCountry, TimeZone: models.CompanyDefaults[SampleCountry].TimeZone, VatMode: models.VatModeNonPayer})
})

var Invitation = factory.New(func(fake *factory.Faker) models.Membership {
	hash := actions.HashToken(InvitationToken)
	return models.Membership{
		Email: fake.Unique().Email(), Role: models.RoleWrite,
		Sections:        db.NewJSON([]models.Section{models.SectionInvoices, models.SectionExpenses, models.SectionReports}),
		InviteTokenHash: &hash, InvitedAt: fake.Now(),
	}
})

func Member(user models.User, role models.Role) func(*factory.Faker, *models.Membership) {
	return func(fake *factory.Faker, m *models.Membership) {
		now := fake.Now()
		m.UserID, m.Email, m.Role, m.InviteTokenHash, m.AcceptedAt = &user.ID, user.Email, role, nil, &now
	}
}
