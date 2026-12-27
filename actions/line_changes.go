package actions

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
)

type LineChange struct {
	ID              string                                `json:"id"`
	Delete          bool                                  `json:"delete"`
	Name            validation.Sometimes[string]          `json:"name"`
	Quantity        validation.Sometimes[numeric.Decimal] `json:"quantity"`
	UnitName        validation.Sometimes[string]          `json:"unit_name"`
	UnitPrice       validation.Sometimes[numeric.Decimal] `json:"unit_price"`
	VatRate         validation.Sometimes[numeric.Decimal] `json:"vat_rate"`
	InventoryItemID validation.Sometimes[*int64]          `json:"inventory_item_id"`
}

func (c *LineChange) Rules() validation.Rules {
	return validation.For(c, rule.Field(&c.ID, rule.Required, rule.UUIDVersion(7)), rule.Field(&c.Name, rule.Max(1000)), rule.Field(&c.UnitName, rule.Max(50)), rule.Field(&c.Quantity, rule.Required), rule.Field(&c.UnitPrice, rule.Required), rule.Field(&c.VatRate, rule.Required))
}

func storedLines(lines []models.DocumentLine) db.JSON[[]models.DocumentLine] {
	seen := make(map[string]bool, len(lines))
	for i := range lines {
		if lines[i].ID == "" || seen[lines[i].ID] {
			lines[i].ID = str.UUID7()
		}
		seen[lines[i].ID] = true
	}
	return db.NewJSON(lines)
}

func changedLines(existing []models.DocumentLine, replacement []models.DocumentLine, changes []LineChange) ([]models.DocumentLine, error) {
	if len(changes) == 0 {
		if replacement == nil {
			return existing, nil
		}
		return replacement, nil
	}
	if replacement != nil {
		return nil, apierr.New(http.StatusUnprocessableEntity, "CONFLICTING_LINE_CHANGES", "Send either lines or line_changes").On("line_changes")
	}
	pending := make(map[string]LineChange, len(changes))
	for _, c := range changes {
		if _, found := pending[c.ID]; found {
			return nil, apierr.New(http.StatusUnprocessableEntity, "DUPLICATE_LINE_CHANGE", "Each line can be changed only once").On("line_changes")
		}
		pending[c.ID] = c
	}
	out := make([]models.DocumentLine, 0, len(existing))
	for _, l := range existing {
		if c, ok := pending[l.ID]; ok {
			delete(pending, l.ID)
			if c.Delete {
				continue
			}
			change(&l.Name, c.Name)
			change(&l.Quantity, c.Quantity)
			change(&l.UnitName, c.UnitName)
			change(&l.UnitPrice, c.UnitPrice)
			change(&l.VatRate, c.VatRate)
			change(&l.InventoryItemID, c.InventoryItemID)
			if l.Name == "" && l.UnitPrice.IsZero() {
				return nil, apierr.New(http.StatusUnprocessableEntity, "EMPTY_LINE_CHANGE", "Delete the line explicitly or supply a name or price").On("line_changes")
			}
		}
		out = append(out, l)
	}
	if len(pending) > 0 {
		return nil, apierr.New(http.StatusUnprocessableEntity, "UNKNOWN_LINE", "The line is not on this document").On("line_changes")
	}
	return out, nil
}
