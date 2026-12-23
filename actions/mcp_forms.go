package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/middleware"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

type MCPLine struct {
	Name            string `json:"name"`
	Quantity        string `json:"quantity"`
	UnitName        string `json:"unit_name,omitempty"`
	UnitPrice       string `json:"unit_price"`
	VatRate         string `json:"vat_rate"`
	InventoryItemID *int64 `json:"inventory_item_id,omitempty"`
}

func MCPValidate[T any](ctx context.Context, form *T) error {
	failed, err := validation.Validate(ctx, form)
	if err != nil {
		return err
	}
	if len(failed) > 0 {
		return &web.InputError{Fields: failed}
	}
	return nil
}

func MCPForm[T any](ctx context.Context, payload any) (T, error) {
	return MCPFormWithRules[T](ctx, payload, nil)
}

func MCPFormWithRules[T any](ctx context.Context, payload any, rules func(*T) []validation.FieldRules) (T, error) {
	var form T
	b, err := json.Marshal(payload)
	if err != nil {
		return form, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "/", bytes.NewReader(b))
	if err != nil {
		return form, err
	}
	req.Header.Set("Content-Type", "application/json")
	r := web.NewRequest(req)
	web.Handler(func(*web.Request) *web.Response { return web.NoContent() }).Through(middleware.TrimStrings{}, middleware.ConvertEmptyStrings{})(r)
	if err := r.ParseInput(); err != nil {
		return form, err
	}
	var fields []validation.FieldRules
	if rules != nil {
		fields = rules(&form)
	}
	err = r.WithContext(ctx).ValidateInto(&form, fields...)
	return form, err
}

func MCPPreview[T any](ctx context.Context, build func(context.Context) (T, error)) (T, error) {
	var result T
	rollback := errors.New("preview complete")
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		result, err = build(ctx)
		if err != nil {
			return err
		}
		return rollback
	})
	if errors.Is(err, rollback) {
		return result, nil
	}
	return result, err
}

func ValidateMCPInventoryLines(ctx context.Context, accountID int64, lines []models.DocumentLine) error {
	ids := map[int64]bool{}
	for _, line := range lines {
		if line.InventoryItemID != nil {
			ids[*line.InventoryItemID] = true
		}
	}
	if len(ids) == 0 {
		return nil
	}
	if !models.Can(ctx, models.ViewSection(models.SectionInvoices)) {
		return ErrInventoryItemNotFound
	}
	n, err := db.Table("inventory_items").WhereEq("account_id", accountID).WhereIn("id", slices.Sorted(maps.Keys(ids))).Count(ctx)
	if err != nil {
		return err
	}
	if int(n) != len(ids) {
		return ErrInventoryItemNotFound
	}
	return nil
}
