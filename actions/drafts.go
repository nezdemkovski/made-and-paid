package actions

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/apierr"
)

const autosavedDraftAge = 7 * 24 * time.Hour

var errDraftNotFound = apierr.NotFound("DRAFT_NOT_FOUND", "Draft not found")

type DraftRow struct {
	ID          int64     `json:"id"`
	ContactID   *int64    `json:"contact_id"`
	ContactName *string   `json:"contact_name"`
	Description *string   `json:"description"`
	SavedAt     time.Time `json:"saved_at"`
	Autosaved   bool      `json:"autosaved"`
}

type Drafts struct {
	Manual    []DraftRow `json:"manual"`
	Autosaved []DraftRow `json:"autosaved"`
}

type draftKind[T any] struct {
	column fileOwnerColumn
	row    func(T) DraftRow
}

var (
	invoiceDrafts = draftKind[models.Invoice]{invoiceColumn, func(i models.Invoice) DraftRow {
		return draftRow(i.ID, i.ContactID, i.Client.V, i.Lines.V, i.UpdatedAt, i.Autosaved)
	}}
	estimateDrafts = draftKind[models.Estimate]{estimateColumn, func(e models.Estimate) DraftRow {
		return draftRow(e.ID, e.ContactID, e.Client.V, e.Lines.V, e.UpdatedAt, e.Autosaved)
	}}
)

type DraftDocument string

const (
	DraftInvoice     DraftDocument = "invoice"
	DraftEstimate    DraftDocument = "estimate"
	recentDraftLimit               = 4
)

type RecentDraft struct {
	DraftRow
	Kind      DraftDocument `json:"kind"`
	ExpiresAt *time.Time    `json:"expires_at,omitempty"`
}

func RecentDraftsOf(ctx context.Context, accountID int64) ([]RecentDraft, error) {
	invoices, err := recentDrafts(ctx, accountID, invoiceDrafts, DraftInvoice)
	if err != nil {
		return nil, err
	}
	estimates, err := recentDrafts(ctx, accountID, estimateDrafts, DraftEstimate)
	if err != nil {
		return nil, err
	}
	rows := append(invoices, estimates...)
	slices.SortStableFunc(rows, func(a, b RecentDraft) int { return b.SavedAt.Compare(a.SavedAt) })
	return rows[:min(len(rows), recentDraftLimit)], nil
}

func recentDrafts[T any](ctx context.Context, accountID int64, kind draftKind[T], document DraftDocument) ([]RecentDraft, error) {
	docs, err := openDrafts[T](accountID).OrderByDesc("updated_at").OrderByDesc("id").Limit(recentDraftLimit).
		Select("id", "contact_id", "client", "lines", "updated_at", "autosaved").Get[T](ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]RecentDraft, 0, len(docs))
	for _, doc := range docs {
		row := RecentDraft{DraftRow: kind.row(doc), Kind: document}
		if row.Autosaved {
			row.ExpiresAt = new(row.SavedAt.Add(autosavedDraftAge))
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func InvoiceDraftsOf(ctx context.Context, accountID int64) (Drafts, error) {
	return draftsOf(ctx, accountID, invoiceDrafts)
}

func EstimateDraftsOf(ctx context.Context, accountID int64) (Drafts, error) {
	return draftsOf(ctx, accountID, estimateDrafts)
}

func KeepInvoiceDraft(ctx context.Context, accountID, id int64) error {
	return keepDraft[models.Invoice](ctx, accountID, id)
}

func KeepEstimateDraft(ctx context.Context, accountID, id int64) error {
	return keepDraft[models.Estimate](ctx, accountID, id)
}

func DeleteInvoiceDraft(ctx context.Context, accountID, id int64) error {
	return deleteDraft(ctx, accountID, id, invoiceDrafts)
}

func DeleteEstimateDraft(ctx context.Context, accountID, id int64) error {
	return deleteDraft(ctx, accountID, id, estimateDrafts)
}

func PurgeAutosavedDrafts(ctx context.Context) (int, error) {
	cutoff := date.Now(ctx).Add(-autosavedDraftAge)
	removed := 0
	err := db.Transaction(ctx, func(ctx context.Context) error {
		invoices, err := purgeAutosaved(ctx, cutoff, invoiceDrafts)
		if err != nil {
			return err
		}
		estimates, err := purgeAutosaved(ctx, cutoff, estimateDrafts)
		removed = invoices + estimates
		return err
	})
	return removed, err
}

func openDrafts[T any](accountID int64) *model.Builder[T] {
	return model.Query[T]().WhereEq("account_id", accountID).WhereEq("draft", true).WhereNull("deleted_at")
}

func draftsOf[T any](ctx context.Context, accountID int64, kind draftKind[T]) (Drafts, error) {
	list, err := openDrafts[T](accountID).OrderByDesc("updated_at").OrderByDesc("id").Get(ctx)
	if err != nil {
		return Drafts{}, err
	}
	d := Drafts{Manual: []DraftRow{}, Autosaved: []DraftRow{}}
	for _, doc := range list {
		row := kind.row(doc)
		if row.Autosaved {
			d.Autosaved = append(d.Autosaved, row)
		} else {
			d.Manual = append(d.Manual, row)
		}
	}
	return d, nil
}

func keepDraft[T any](ctx context.Context, accountID, id int64) error {
	n, err := openDrafts[T](accountID).WhereEq("id", id).Update(ctx, db.Values{"autosaved": false})
	if err == nil && n == 0 {
		return errDraftNotFound
	}
	return err
}

func deleteDraft[T any](ctx context.Context, accountID, id int64, kind draftKind[T]) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		ids, err := openDrafts[T](accountID).WhereEq("id", id).LockForUpdate().Pluck[int64](ctx, "id")
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			return errDraftNotFound
		}
		return deleteDocuments[T](ctx, ids, kind.column)
	})
}

func purgeAutosaved[T any](ctx context.Context, cutoff time.Time, kind draftKind[T]) (int, error) {
	ids, err := model.Query[T]().WhereEq("draft", true).WhereEq("autosaved", true).WhereLt("updated_at", cutoff).
		LockForUpdate().Pluck[int64](ctx, "id")
	if err != nil {
		return 0, err
	}
	return len(ids), deleteDocuments[T](ctx, ids, kind.column)
}

func draftRow(id int64, contactID *int64, client models.PartySnapshot, lines []models.DocumentLine, savedAt time.Time, autosaved bool) DraftRow {
	row := DraftRow{ID: id, ContactID: contactID, SavedAt: savedAt, Autosaved: autosaved}
	if strings.TrimSpace(client.Name) != "" {
		name := client.Name
		row.ContactName = &name
	}
	for _, l := range lines {
		if name := strings.TrimSpace(l.Name); name != "" {
			row.Description = &name
			break
		}
	}
	return row
}
