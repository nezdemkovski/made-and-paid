package actions

import (
	"context"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"

	"app/models"
	"app/support/apierr"
	"app/support/tax/country"
)

type MCPCompanyContext struct {
	Name          string                            `json:"name"`
	Country       string                            `json:"country"`
	Currency      string                            `json:"currency"`
	TimeZone      string                            `json:"time_zone"`
	Today         string                            `json:"today"`
	IdentityTypes map[string][]country.IdentityType `json:"identity_types" jsonschema:"Contact identifier types by country code; \"*\" applies to every other country."`
}

func MCPCompany(ctx context.Context, accountID int64) (MCPCompanyContext, error) {
	name, err := db.Table("accounts").WhereEq("id", accountID).Value[string](ctx, "name")
	if err != nil {
		return MCPCompanyContext{}, err
	}
	code := currentCountry(ctx)
	return MCPCompanyContext{
		Name: name, Country: code, Currency: CountryCurrency(code),
		TimeZone: models.AccountLocation(ctx).String(), Today: models.Today(ctx).String(), IdentityTypes: country.IdentityTypesByCountry(),
	}, nil
}

type MCPContactQuery struct {
	Query string `json:"query" jsonschema:"Name, full name, registration number or VAT ID to match (1–255 characters)."`
	Page  int    `json:"page,omitempty" jsonschema:"Page number starting at 1. Each page contains up to 25 contacts."`
}

type MCPContact struct {
	ID         int64             `json:"id"`
	Name       string            `json:"name"`
	FullName   *string           `json:"full_name,omitempty"`
	Country    string            `json:"country"`
	Identities models.Identities `json:"identities,omitempty"`
	VatNo      *string           `json:"vat_no,omitempty"`
}

type mcpContactRow struct {
	ID         int64
	Name       string
	FullName   *string
	Country    string
	Identities db.JSON[models.Identities]
	VatNo      *string
	Street     *string
	City       *string
	Zip        *string
}

func (r mcpContactRow) contact() MCPContact {
	return MCPContact{ID: r.ID, Name: r.Name, FullName: r.FullName, Country: r.Country, Identities: r.Identities.V.Clean(), VatNo: r.VatNo}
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
		Select("id", "name", "full_name", "country", "identities", "vat_no").
		WhereEq("account_id", accountID).WhereEq("archived", false).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereLike("name", pattern, false).OrWhereLike("full_name", pattern, false).
				OrWhereRaw(models.IdentityCodeLike("identities"), pattern).OrWhereLike("vat_no", pattern, false)
		}).
		OrderBy("name").OrderBy("id").SimplePaginate[mcpContactRow](ctx, page)
	if err != nil {
		return MCPContactPage{}, err
	}
	contacts := make([]MCPContact, 0, len(rows.Items()))
	for _, r := range rows.Items() {
		contacts = append(contacts, r.contact())
	}
	return MCPContactPage{Contacts: contacts, Page: page.Number, HasMore: page.Number < mcpMaxPage && rows.HasMorePages()}, nil
}
