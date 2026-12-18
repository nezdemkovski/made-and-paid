package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

const (
	recentContacts       = 5
	uninvoicedPreview    = 5
	contactRankingLength = 5
	contactSearchLimit   = 50
)

type UninvoicedContact struct {
	ID              int64           `json:"id"`
	Name            string          `json:"name"`
	LastIssuedOn    string          `json:"last_issued_on"`
	DaysSince       int             `json:"days_since"`
	AverageInterval int             `json:"average_interval"`
	AverageAmount   numeric.Decimal `json:"average_amount"`
}

type ContactRankings struct {
	Year      int          `json:"year"`
	Customers []RankingRow `json:"customers"`
	Suppliers []RankingRow `json:"suppliers"`
}

const latelyUninvoicedQuery = `with history as (
		select i.contact_id, count(*) as invoices, min(i.issued_on) as first_on, max(i.issued_on) as last_on,
			round(avg(i.subtotal_local), ?) as average_amount
		from invoices i
		where i.account_id = ? and i.contact_id is not null and ` + liveInvoice + `
			and i.document_type = ? and i.status <> ? and i.issued_on > ?::date - interval '2 years' and i.issued_on <= ?::date
		group by i.contact_id
		having count(*) >= 2 and max(i.issued_on) > min(i.issued_on)
	)
	select c.id, c.name, h.last_on::text as last_issued_on, (?::date - h.last_on) as days_since,
		round((h.last_on - h.first_on)::numeric / (h.invoices - 1))::int as average_interval,
		h.average_amount::text as average_amount
	from history h join contacts c on c.id = h.contact_id and c.account_id = ?
	where not c.archived and (?::date - h.last_on) * (h.invoices - 1) > 1.5 * (h.last_on - h.first_on)
	order by days_since desc, lower(c.name), c.id`

func LatelyUninvoicedContactsOf(ctx context.Context, accountID int64) ([]UninvoicedContact, error) {
	return latelyUninvoiced(ctx, accountID, nil, 0)
}

func UninvoicedPreviewOf(ctx context.Context, accountID int64) ([]UninvoicedContact, error) {
	limit := uninvoicedPreview
	return latelyUninvoiced(ctx, accountID, &limit, 0)
}

func latelyUninvoiced(ctx context.Context, accountID int64, limit *int, offset int) ([]UninvoicedContact, error) {
	today := models.Today(ctx).String()
	return db.Select[UninvoicedContact](ctx, latelyUninvoicedQuery+" limit ? offset ?",
		reportCurrency(ctx).Def().Subunits, accountID, models.DocumentTypeInvoice, models.InvoiceCancelled, today, today, today, accountID, today, limit, offset)
}

func RecentContactsOf(ctx context.Context, accountID int64) ([]models.Contact, error) {
	return model.Query[models.Contact]().WhereEq("account_id", accountID).WhereEq("archived", false).
		Latest().OrderByDesc("id").Limit(recentContacts).Get(ctx)
}

func SearchContacts(ctx context.Context, accountID int64, term string) ([]models.Contact, error) {
	return model.Query[models.Contact]().WhereEq("account_id", accountID).WhereEq("archived", false).
		Scope(models.ContactsMatching(term)).
		OrderByRaw("lower(name)").OrderBy("id").Limit(contactSearchLimit).Get(ctx)
}

func ContactRankingsOf(ctx context.Context, accountID int64, year int) (ContactRankings, error) {
	customers, err := RankingOf(ctx, accountID, year, models.RankingCustomers, false, contactRankingLength)
	if err != nil {
		return ContactRankings{}, err
	}
	suppliers, err := RankingOf(ctx, accountID, year, models.RankingSuppliers, false, contactRankingLength)
	if err != nil {
		return ContactRankings{}, err
	}
	return ContactRankings{Year: year, Customers: customers, Suppliers: suppliers}, nil
}
