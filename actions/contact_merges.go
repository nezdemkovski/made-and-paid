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

type ContactMerge struct {
	Contact    models.Contact   `json:"contact"`
	Candidates []models.Contact `json:"candidates"`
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
	candidates, err := withDocumentCounts(q, c.AccountID).OrderBy("id").Get(ctx)
	if err != nil {
		return ContactMerge{}, err
	}
	c, err = withDocumentCounts(model.Query[models.Contact]().WhereEq("account_id", c.AccountID), c.AccountID).Find(ctx, c.ID)
	return ContactMerge{Contact: c, Candidates: candidates}, err
}

func withDocumentCounts(q *model.Builder[models.Contact], accountID int64) *model.Builder[models.Contact] {
	return q.WithCountWhere("invoices", func(q *model.Builder[models.Invoice]) *model.Builder[models.Invoice] {
		return q.WhereEq("account_id", accountID).WhereNull("deleted_at")
	}).WithCountWhere("expenses", func(q *model.Builder[models.Expense]) *model.Builder[models.Expense] {
		return q.WhereEq("account_id", accountID).WhereNull("deleted_at")
	}).WithCountWhere("generators", func(q *model.Builder[models.Generator]) *model.Builder[models.Generator] {
		return q.WhereEq("account_id", accountID).WhereEq("recurring", true)
	})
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
