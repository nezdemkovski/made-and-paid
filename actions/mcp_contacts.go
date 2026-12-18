package actions

import (
	"context"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"

	"app/models"
	"app/support/apierr"
)

type MCPCompanyContext struct {
	Name     string `json:"name"`
	Country  string `json:"country"`
	Currency string `json:"currency"`
	TimeZone string `json:"time_zone"`
	Today    string `json:"today"`
}

func MCPCompany(ctx context.Context, accountID int64) (MCPCompanyContext, error) {
	name, err := db.Table("accounts").WhereEq("id", accountID).Value[string](ctx, "name")
	if err != nil {
		return MCPCompanyContext{}, err
	}
	country := currentCountry(ctx)
	return MCPCompanyContext{
		Name: name, Country: country, Currency: CountryCurrency(country),
		TimeZone: models.AccountLocation(ctx).String(), Today: models.Today(ctx).String(),
	}, nil
}

type MCPContactQuery struct {
	Query string `json:"query" jsonschema:"Name, full name, registration number or VAT ID to match (1–255 characters)."`
	Page  int    `json:"page,omitempty" jsonschema:"Page number starting at 1. Each page contains up to 25 contacts."`
}

type MCPContact struct {
	ID             int64   `json:"id"`
	Name           string  `json:"name"`
	FullName       *string `json:"full_name,omitempty"`
	Country        string  `json:"country"`
	RegistrationNo *string `json:"registration_no,omitempty"`
	VatNo          *string `json:"vat_no,omitempty"`
}

type MCPContactPage struct {
	Contacts []MCPContact `json:"contacts"`
	Page     int          `json:"page"`
	HasMore  bool         `json:"has_more"`
}

func MCPContacts(ctx context.Context, accountID int64, input MCPContactQuery) (MCPContactPage, error) {
	term := strings.TrimSpace(input.Query)
	if term == "" || utf8.RuneCountInString(term) > 255 || strings.ContainsRune(term, 0) {
		return MCPContactPage{}, apierr.BadRequest("INVALID_CONTACT_QUERY", "Enter a search term of 1 to 255 characters").On("query")
	}
	page, err := mcpPage(input.Page)
	if err != nil {
		return MCPContactPage{}, err
	}
	pattern := models.Containing(term)
	rows, err := db.Table("contacts").
		Select("id", "name", "full_name", "country", "registration_no", "vat_no").
		WhereEq("account_id", accountID).WhereEq("archived", false).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereLike("name", pattern, false).OrWhereLike("full_name", pattern, false).
				OrWhereLike("registration_no", pattern, false).OrWhereLike("vat_no", pattern, false)
		}).
		OrderBy("name").OrderBy("id").SimplePaginate[MCPContact](ctx, page)
	if err != nil {
		return MCPContactPage{}, err
	}
	return MCPContactPage{Contacts: rows.Items(), Page: page.Number, HasMore: page.Number < mcpMaxPage && rows.HasMorePages()}, nil
}
