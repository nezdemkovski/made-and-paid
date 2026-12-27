package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/apierr"
)

var ErrContactMergeSelf = apierr.BadRequest("CONTACT_MERGE_SELF", "A contact cannot be merged with itself").On("other_id")

var (
	mergedContactFields = []string{"full_name", "web", "street", "city", "zip",
		"vat_no", "payment_reference", "currency", "language", "bank_account", "iban",
		"swift_bic", "private_note"}
	contactLinks = []string{"invoices", "estimates", "expenses", "generators", "expense_generators", "bank_movements", "deals", "events"}
)

type ContactWithCounts struct {
	models.Contact
	InvoiceCount   int `json:"invoice_count"`
	ExpenseCount   int `json:"expense_count"`
	RecurringCount int `json:"recurring_count"`
}

type ContactMerge struct {
	Contact    ContactWithCounts   `json:"contact"`
	Candidates []ContactWithCounts `json:"candidates"`
}

type contactCounts struct {
	ContactID      int64 `db:"contact_id"`
	InvoiceCount   int   `db:"invoice_count"`
	ExpenseCount   int   `db:"expense_count"`
	RecurringCount int   `db:"recurring_count"`
}

func ContactMergeOf(ctx context.Context, c models.Contact) (ContactMerge, error) {
	q := model.Query[models.Contact]().WhereEq("account_id", c.AccountID).WhereNe("id", c.ID)
	match, matches := registrationMatch(c.Country, RegistrationCode(c.Identities.V))
	q = q.WhereGroup(func(g *model.Builder[models.Contact]) *model.Builder[models.Contact] {
		g = g.WhereRaw("lower(trim(name)) = lower(trim(?))", c.Name)
		if matches {
			g = g.OrWhereGroup(func(g *model.Builder[models.Contact]) *model.Builder[models.Contact] {
				return g.WhereEq("country", c.Country).WhereJSONContains("identities", match)
			})
		}
		return g
	})
	others, err := q.OrderBy("id").Get(ctx)
	if err != nil {
		return ContactMerge{}, err
	}
	all, err := withContactCounts(ctx, c.AccountID, append([]models.Contact{c}, others...))
	if err != nil {
		return ContactMerge{}, err
	}
	return ContactMerge{Contact: all[0], Candidates: all[1:]}, nil
}

func withContactCounts(ctx context.Context, accountID int64, contacts []models.Contact) ([]ContactWithCounts, error) {
	ids := make([]any, 0, len(contacts))
	for _, c := range contacts {
		ids = append(ids, c.ID)
	}
	in := placeholders(len(ids))
	counts, err := db.Select[contactCounts](ctx, fmt.Sprintf(`select c.id as contact_id,
		(select count(*) from invoices i where i.account_id = c.account_id and i.contact_id = c.id and i.deleted_at is null)::int as invoice_count,
		(select count(*) from expenses e where e.account_id = c.account_id and e.contact_id = c.id and e.deleted_at is null)::int as expense_count,
		(select count(*) from generators g where g.account_id = c.account_id and g.contact_id = c.id and g.recurring)::int as recurring_count
		from contacts c where c.account_id = ? and c.id in (%s)`, in), append([]any{accountID}, ids...)...)
	if err != nil {
		return nil, err
	}
	byID := map[int64]contactCounts{}
	for _, n := range counts {
		byID[n.ContactID] = n
	}
	out := make([]ContactWithCounts, 0, len(contacts))
	for _, c := range contacts {
		n := byID[c.ID]
		out = append(out, ContactWithCounts{Contact: c, InvoiceCount: n.InvoiceCount, ExpenseCount: n.ExpenseCount, RecurringCount: n.RecurringCount})
	}
	return out, nil
}

func MergeContacts(ctx context.Context, accountID, keptID, otherID int64) error {
	if keptID == otherID {
		return ErrContactMergeSelf
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := Find[models.Contact](ctx, accountID, keptID); err != nil {
			return err
		}
		if _, err := Find[models.Contact](ctx, accountID, otherID); err != nil {
			return err
		}
		fill := db.Values{
			"federal_recipient":           db.Raw("k.federal_recipient or o.federal_recipient"),
			"federal_references_required": db.Raw("k.federal_references_required or o.federal_references_required"),
			"due":                         db.Raw("coalesce(k.due, o.due)"),
			"type":                        db.Raw("case when k.type <> o.type then ? else k.type end", models.ContactBoth),
			"updated_at":                  date.Now(ctx),
			"edit_version":                nextEditVersion(false, ""),
			"identities": db.Raw("case when k.country = o.country then (select coalesce(jsonb_agg(x), '[]'::jsonb) from (select x from " + models.IdentityElements("k.identities") +
				" x union all select x from " + models.IdentityElements("o.identities") + " x where not exists (select 1 from " + models.IdentityElements("k.identities") +
				" y where y->>'type' = x->>'type')) merged) else k.identities end"),
		}
		for _, column := range mergedContactFields {
			fill[column] = db.Raw(fmt.Sprintf("case when coalesce(k.%[1]s, '') = '' and o.%[1]s is not null then o.%[1]s else k.%[1]s end", column))
		}
		_, err := db.Table("contacts as k").WhereEq("k.id", keptID).WhereEq("k.account_id", accountID).
			UpdateFrom(ctx, "contacts as o", func(q *db.Query) *db.Query {
				return q.WhereColumn("o.account_id", "=", "k.account_id").WhereEq("o.id", otherID)
			}, fill)
		if err != nil {
			return err
		}
		for _, table := range contactLinks {
			if _, err := db.Table(table).WhereEq("account_id", accountID).WhereEq("contact_id", otherID).Update(ctx, db.Values{"contact_id": keptID}); err != nil {
				return err
			}
		}
		_, err = model.Query[models.Contact]().WhereEq("account_id", accountID).WhereEq("id", otherID).Delete(ctx)
		return err
	})
}
