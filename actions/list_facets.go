package actions

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

const facetContacts = 100

type ContactFacet struct {
	ID    int64  `json:"id" db:"contact_id"`
	Name  string `json:"name" db:"name"`
	Count int    `json:"count" db:"count"`
}

type TagFacet struct {
	models.TagRef
	Count int `json:"count"`
}

type CurrencyFacet struct {
	Code  string `json:"code" db:"currency"`
	Count int    `json:"count" db:"count"`
}

type ValueFacet struct {
	Value string `json:"value" db:"value"`
	Count int    `json:"count" db:"count"`
}

type ListFacets struct {
	ContactsLimited bool            `json:"contacts_limited"`
	Contacts        []ContactFacet  `json:"contacts"`
	Tags            []TagFacet      `json:"tags"`
	Currencies      []CurrencyFacet `json:"currencies"`
	Statuses        []ValueFacet    `json:"statuses"`
	Documents       []ValueFacet    `json:"documents"`
	PaymentMethods  []ValueFacet    `json:"payment_methods"`
	Countries       []ValueFacet    `json:"countries"`
}

type FacetQuery[T any] struct {
	match         DocumentListMatch
	list          func(DocumentListMatch) *model.Builder[T]
	table         string
	tagged        string
	tags          TagDocuments
	statuses      []string
	whereStatuses func(statuses []string) (string, []any)

	documents bool
}

func InvoiceFacetsOf(ctx context.Context, filter models.InvoiceFilter, match DocumentListMatch) FacetQuery[models.Invoice] {
	today := models.Today(ctx)
	return FacetQuery[models.Invoice]{
		match:         match,
		list:          func(m DocumentListMatch) *model.Builder[models.Invoice] { return InvoicesForList(ctx, &filter, m) },
		table:         "invoices",
		tagged:        InvoiceTagged,
		tags:          invoiceTags,
		statuses:      strs(models.ExportInvoiceStatuses),
		whereStatuses: func(s []string) (string, []any) { return invoiceStatusesWhere(s, today) },
		documents:     true,
	}
}

func EstimateFacetsOf(ctx context.Context, filter models.EstimateFilter, dealID int64, match DocumentListMatch) FacetQuery[models.Estimate] {
	today := models.Today(ctx)
	return FacetQuery[models.Estimate]{
		match: match,
		list: func(m DocumentListMatch) *model.Builder[models.Estimate] {
			return EstimatesForList(ctx, filter, dealID, m)
		},
		table:         "estimates",
		tagged:        EstimateTagged,
		tags:          estimateTags,
		statuses:      strs(EstimateStatuses),
		whereStatuses: func(s []string) (string, []any) { return estimateStatusesWhere(s, today) },
	}
}

func ExpenseFacetsOf(ctx context.Context, filter models.ExpenseFilter, match DocumentListMatch, first date.Date) FacetQuery[models.Expense] {
	today := models.Today(ctx)
	return FacetQuery[models.Expense]{
		match: match,
		list: func(m DocumentListMatch) *model.Builder[models.Expense] {
			q := ExpensesForList(ctx, filter, m)
			if first.Year != 0 {
				return models.InMonth(q, first)
			}
			return q
		},
		table:         "expenses",
		tagged:        ExpenseTagged,
		tags:          expenseTags,
		statuses:      strs(models.ExpenseDisplayStatuses),
		whereStatuses: func(s []string) (string, []any) { return expenseStatusesWhere(s, today) },
		documents:     true,
	}
}

type ContactMatches struct {
	Contacts []ContactFacet `json:"contacts"`
	Limited  bool           `json:"limited"`
}

func (k FacetQuery[T]) Contacts(ctx context.Context, term string) (ContactMatches, error) {
	match := k.match
	match.ContactIDs = nil
	q := k.list(match).WhereNotNull("contact_id")
	if term != "" {
		contacts := model.Query[models.Contact]().WhereEq("account_id", models.CurrentAccountID(ctx)).Scope(models.ContactsMatching(term)).Select("id")
		q = q.WhereIn("contact_id", contacts)
	} else if len(k.match.ContactIDs) > 0 {
		q = q.OrderByRaw("contact_id in (?) desc", db.In(k.match.ContactIDs))
	}
	page, err := q.Select("contact_id").
		SelectRaw("count(*) as count, (select c.name from contacts c where c.id = " + k.table + ".contact_id) as name").
		GroupBy("contact_id").OrderByDesc("count").OrderBy("name").OrderBy("contact_id").
		SimplePaginate[ContactFacet](ctx, pagination.Page{Number: 1, Size: facetContacts})
	if err != nil {
		return ContactMatches{}, err
	}
	return ContactMatches{Contacts: page.Items(), Limited: page.HasMorePages()}, nil
}

type facetFilters []string

func (filters facetFilters) without(field string) string {
	var conditions []string
	for _, other := range filters {
		if other != field {
			conditions = append(conditions, "matches_"+other)
		}
	}
	if len(conditions) == 0 {
		return "true"
	}
	return strings.Join(conditions, " and ")
}

func (filters facetFilters) grouped(field, column string) string {
	return `(select coalesce(json_agg(g), '[]') from (
		select ` + field + ` as ` + column + `, count(*) as count
		from matches where ` + field + ` is not null and ` + filters.without(field) + `
		group by ` + field + ` order by count desc, ` + field + `
	) g)`
}

func (k FacetQuery[T]) matches() (*db.Query, facetFilters) {
	m := k.match
	m.ContactIDs, m.Currencies, m.TagIDs, m.Countries = nil, nil, nil, nil
	m.Statuses, m.Documents, m.PaymentMethods = nil, nil, nil
	country := partyColumn[T](nil) + "->>'country'"
	q := k.list(m).Select("id", "account_id", "contact_id", "currency").SelectRaw(country + " as country")
	if k.documents {
		q = q.Select("document_type", "payment_method")
	}

	var active facetFilters
	filter := func(field, expr string, args ...any) {
		active = append(active, field)
		q = q.SelectRaw("("+expr+") as matches_"+field, args...)
	}
	if len(k.match.ContactIDs) > 0 {
		filter("contact_id", "contact_id in (?)", db.In(k.match.ContactIDs))
	}
	if len(k.match.TagIDs) > 0 {
		filter("tag_id", k.tagged, db.In(k.match.TagIDs))
	}
	if len(k.match.Currencies) > 0 {
		filter("currency", "currency in (?)", db.In(k.match.Currencies))
	}
	if len(k.match.Countries) > 0 {
		filter("country", country+" in (?)", db.In(k.match.Countries))
	}
	if len(k.match.Documents) > 0 && k.documents {
		filter("document_type", "document_type in (?)", db.In(k.match.Documents))
	}
	if len(k.match.PaymentMethods) > 0 && k.documents {
		filter("payment_method", "payment_method in (?)", db.In(k.match.PaymentMethods))
	}
	if where, args := k.whereStatuses(k.match.Statuses); where != "" {
		filter("status", where, args...)
	}
	return q, active
}

type facetCounts struct {
	Contacts   db.JSON[[]ContactFacet]
	Currencies db.JSON[[]CurrencyFacet]
	Documents  db.JSON[[]ValueFacet]
	Payments   db.JSON[[]ValueFacet]
	Countries  db.JSON[[]ValueFacet]
	Counts     []int64
	Tags       db.JSON[[]TagFacet]
}

func (k FacetQuery[T]) All(ctx context.Context) (ListFacets, error) {
	q, filters := k.matches()
	var counts []string
	for i, s := range k.statuses {
		where, args := k.whereStatuses([]string{s})
		name := "status_" + strconv.Itoa(i)
		q = q.SelectRaw("("+where+") as "+name, args...)
		counts = append(counts, "count(*) filter (where "+name+")")
	}
	sql, args, err := q.ToSQL(ctx)
	if err != nil {
		return ListFacets{}, err
	}
	order := ""
	if len(k.match.ContactIDs) > 0 {
		order = "bool_or(matches_contact_id) desc, "
	}
	documents, payments := "'null'::json", "'null'::json"
	if k.documents {
		documents = filters.grouped("document_type", "value")
		payments = filters.grouped("payment_method", "value")
	}
	row, err := db.SelectOne[facetCounts](ctx, `with matches as (`+sql+`)
	select (select coalesce(json_agg(g), '[]') from (
		select contact_id as id, (select c.name from contacts c where c.id = matches.contact_id) as name, count(*) as count
		from matches where contact_id is not null and `+filters.without("contact_id")+`
		group by contact_id order by `+order+`count desc, name, contact_id limit `+strconv.Itoa(facetContacts+1)+`
	) g) as contacts,
	`+filters.grouped("currency", "code")+` as currencies,
	`+filters.grouped("country", "value")+` as countries,
	`+documents+` as documents,
	`+payments+` as payments,
	(select array[`+strings.Join(counts, ", ")+`] from matches where `+filters.without("status")+`) as counts,
	(select coalesce(json_agg(g), '[]') from (
		select t.id, t.name, t.color, count(*) as count
		from matches m join `+k.tags.table+` dt on dt.`+k.tags.column+` = m.id
		join tags t on t.id = dt.tag_id and t.account_id = m.account_id
		where `+filters.without("tag_id")+` group by t.id order by lower(t.name), t.id
	) g) as tags`, args...)
	if err != nil {
		return ListFacets{}, err
	}

	contacts := pagination.NewSimple(row.Contacts.V, pagination.Page{Number: 1, Size: facetContacts})
	facets := ListFacets{
		Contacts: contacts.Items(), ContactsLimited: contacts.HasMorePages(),
		Currencies:     row.Currencies.V,
		Countries:      row.Countries.V,
		Documents:      row.Documents.V,
		PaymentMethods: row.Payments.V,
		Tags:           row.Tags.V,
	}
	facets.Statuses = make([]ValueFacet, len(k.statuses))
	for i, s := range k.statuses {
		facets.Statuses[i] = ValueFacet{Value: s, Count: int(row.Counts[i])}
	}
	var missing []int64
	for _, id := range k.match.ContactIDs {
		if !slices.ContainsFunc(facets.Contacts, func(c ContactFacet) bool { return c.ID == id }) {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		empty, err := model.Query[models.Contact]().WhereEq("account_id", models.CurrentAccountID(ctx)).WhereIn("id", missing).
			Select("name").SelectRaw("id as contact_id, 0 as count").OrderBy("name").OrderBy("id").Get[ContactFacet](ctx)
		if err != nil {
			return facets, err
		}
		facets.Contacts = append(facets.Contacts, empty...)
	}
	return facets, nil
}
