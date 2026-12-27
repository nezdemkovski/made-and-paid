package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func CountAPIRequest(ctx context.Context, accountID int64) error {
	_, err := db.Table("api_request_counts").UpsertSet(ctx,
		[]db.Values{{"account_id": accountID, "month": startOfMonth(models.Today(ctx)), "requests": 1}},
		[]string{"account_id", "month"},
		db.Values{"requests": db.Raw("api_request_counts.requests + 1")},
	)
	return err
}

type APIRequestCounts struct {
	ThisMonth int64 `json:"this_month"`
	LastMonth int64 `json:"last_month"`
}

func APIRequestCountsOf(ctx context.Context, accountID int64) (APIRequestCounts, error) {
	type row struct {
		Month    date.Date `db:"month"`
		Requests int64     `db:"requests"`
	}
	this := startOfMonth(models.Today(ctx))
	last := this.AddMonths(-1)
	rows, err := db.Table("api_request_counts").Select("month", "requests").
		WhereEq("account_id", accountID).WhereIn("month", []any{this, last}).Get[row](ctx)
	if err != nil {
		return APIRequestCounts{}, fmt.Errorf("api requests of account %d: %w", accountID, err)
	}
	var out APIRequestCounts
	for _, r := range rows {
		if r.Month == this {
			out.ThisMonth = r.Requests
		} else {
			out.LastMonth = r.Requests
		}
	}
	return out, nil
}

type UserAccount struct {
	MCPDisabled  bool              `json:"-"`
	MembershipID int64             `json:"-"`
	ID           int64             `json:"id"`
	Name         string            `json:"name"`
	Identities   models.Identities `json:"identities"`
	Role         models.Role       `json:"role"`
	Sections     []models.Section  `json:"sections"`
	Default      bool              `json:"default"`
}

func UserAccountsOf(ctx context.Context, userID int64) ([]UserAccount, error) {
	type row struct {
		models.Membership
		Name        string
		MCPDisabled bool
		Identities  *db.JSON[models.Identities]
	}
	memberships, err := model.Query[models.Membership]().Scope(models.AcceptedMemberships(userID)).
		Join("accounts", "accounts.id", "=", "memberships.account_id").
		LeftJoin("companies", "companies.account_id", "=", "memberships.account_id").
		OrderBy("id").
		Select("id", "account_id", "role", "sections", "is_default", "accounts.name", "accounts.mcp_disabled", "companies.identities").Get[row](ctx)
	if err != nil {
		return nil, fmt.Errorf("accounts of user %d: %w", userID, err)
	}
	out := make([]UserAccount, 0, len(memberships))
	for _, m := range memberships {
		ids := models.Identities{}
		if m.Identities != nil {
			ids = m.Identities.V
		}
		out = append(out, UserAccount{
			MembershipID: m.ID, MCPDisabled: m.MCPDisabled,
			ID: m.AccountID, Name: m.Name, Identities: ids, Role: m.Role,
			Sections: models.ViewableSections(models.WithMembership(ctx, m.Membership)), Default: m.IsDefault,
		})
	}
	return out, nil
}

type APIAccount struct {
	ID               int64                   `json:"id"`
	Name             string                  `json:"name"`
	Role             models.Role             `json:"role"`
	Sections         []models.Section        `json:"sections"`
	WritableSections []models.Section        `json:"writable_sections"`
	Country          string                  `json:"country"`
	LocalCurrency    string                  `json:"local_currency"`
	TimeZone         string                  `json:"time_zone"`
	VatRates         []models.VatRate        `json:"vat_rates"`
	Company          models.Company          `json:"company"`
	DocumentSettings models.DocumentSettings `json:"document_settings"`
	CreatedAt        time.Time               `json:"created_at"`
}

func APIAccountOf(ctx context.Context) (APIAccount, error) {
	m, _ := models.CurrentMembership(ctx)
	account, err := model.Find[models.Account](ctx, m.AccountID)
	if err != nil {
		return APIAccount{}, fmt.Errorf("account %d: %w", m.AccountID, err)
	}
	company, err := CompanyOf(ctx, m.AccountID)
	if err != nil {
		return APIAccount{}, err
	}
	settings, err := DocumentSettingsOf(ctx, m.AccountID)
	if err != nil {
		return APIAccount{}, err
	}
	writable := []models.Section{}
	for _, s := range models.AllSections {
		if models.Can(ctx, models.ChangeSection(s)) {
			writable = append(writable, s)
		}
	}
	return APIAccount{
		ID: account.ID, Name: account.Name, Role: m.Role,
		Sections: models.ViewableSections(ctx), WritableSections: writable,
		Country: company.Country, LocalCurrency: CountryCurrency(company.Country),
		TimeZone: models.AccountLocation(ctx).String(), VatRates: VatRates(ctx, company.Country),
		Company: company, DocumentSettings: settings, CreatedAt: account.CreatedAt,
	}, nil
}

func startOfMonth(d date.Date) date.Date {
	return date.Date{Year: d.Year, Month: d.Month, Day: 1}
}
