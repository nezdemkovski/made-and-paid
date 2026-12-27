package actions

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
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

type mcpFormErrors map[jsontext.Pointer]validation.Failure

func validateMCPForm[T any](ctx context.Context, form *T, invalid mcpFormErrors, fields ...validation.FieldRules) error {
	var failed validation.Errors
	var err error
	if len(invalid) == 0 {
		failed, err = validation.Validate(ctx, form, fields...)
	} else {
		failed, err = (validation.Validator{}).Validate(ctx, validation.Input{Target: form, Invalid: invalid, Fields: fields})
	}
	if err != nil {
		return err
	}
	if len(failed) > 0 {
		return &web.InputError{Fields: failed}
	}
	return nil
}

func mcpOptional[T comparable](value T) *T {
	var zero T
	if value == zero {
		return nil
	}
	return &value
}

func mcpSlicePointer[T any](value []T) *[]T {
	if value == nil {
		return nil
	}
	return &value
}

func mcpTrim[T ~string](value T) T {
	return T(strings.TrimSpace(string(value)))
}

func (invalid mcpFormErrors) tags(tags *[]string) *[]string {
	if tags == nil || *tags == nil {
		return nil
	}
	values := slices.Clone(*tags)
	for i := range values {
		values[i] = mcpTrim(values[i])
		if values[i] == "" {
			path := jsontext.Pointer("/tags/" + strconv.Itoa(i))
			invalid[path] = validation.Failure{Rule: "required"}
		}
	}
	return &values
}

func mcpSent[T any](value *T) validation.Sometimes[*T] {
	if value == nil {
		return validation.Sometimes[*T]{}
	}
	return sent(value)
}

func mcpText[T ~string](value *T) *T {
	if value == nil {
		return nil
	}
	return mcpOptional(mcpTrim(*value))
}

func mcpTextChange(value *string) validation.Sometimes[*string] {
	if value == nil {
		return validation.Sometimes[*string]{}
	}
	return sent(mcpText(value))
}

func mcpScalarChange[T ~string](invalid mcpFormErrors, path jsontext.Pointer, value *T) validation.Sometimes[T] {
	if value == nil {
		return validation.Sometimes[T]{}
	}
	trimmed := mcpTrim(*value)
	if trimmed == "" {
		invalid[path] = validation.Failure{Rule: "required"}
	}
	return sent(trimmed)
}

func (invalid mcpFormErrors) blank[T ~string](path jsontext.Pointer, value T) {
	if value != "" && mcpTrim(value) == "" {
		invalid[path] = validation.Failure{Rule: "required"}
	}
}

func (invalid mcpFormErrors) date(path jsontext.Pointer, value *string) *date.Date {
	text := mcpText(value)
	if text == nil {
		return nil
	}
	parsed, err := date.Parse(*text)
	if err != nil || parsed.Year < 1 || parsed.String() != *text {
		invalid[path] = validation.Failure{Rule: "date"}
		return nil
	}
	return &parsed
}

func (invalid mcpFormErrors) dateValueChange(path jsontext.Pointer, value string) validation.Sometimes[date.Date] {
	if value == "" {
		return validation.Sometimes[date.Date]{}
	}
	return sent(ValueOr(invalid.date(path, &value), date.Date{}))
}

func (invalid mcpFormErrors) decimal(path jsontext.Pointer, value *string) *numeric.Decimal {
	text := mcpText(value)
	if text == nil {
		return nil
	}
	parsed, err := numeric.Parse(*text)
	if err != nil {
		invalid[path] = validation.Failure{Rule: "numeric"}
		return nil
	}
	return &parsed
}

func (invalid mcpFormErrors) dateChange(path jsontext.Pointer, value *string) validation.Sometimes[*date.Date] {
	if value == nil {
		return validation.Sometimes[*date.Date]{}
	}
	return sent(invalid.date(path, value))
}

func (invalid mcpFormErrors) decimalChange(path jsontext.Pointer, value *string) validation.Sometimes[*numeric.Decimal] {
	if value == nil {
		return validation.Sometimes[*numeric.Decimal]{}
	}
	return sent(invalid.decimal(path, value))
}

func (invalid mcpFormErrors) decimalValueChange(path jsontext.Pointer, value *string) validation.Sometimes[numeric.Decimal] {
	if value == nil {
		return validation.Sometimes[numeric.Decimal]{}
	}
	if strings.TrimSpace(*value) == "" {
		invalid[path] = validation.Failure{Rule: "required"}
	}
	return sent(ValueOr(invalid.decimal(path, value), numeric.Decimal{}))
}

func (invalid mcpFormErrors) lines(input []MCPLine) []models.DocumentLine {
	if input == nil {
		return nil
	}
	lines := make([]models.DocumentLine, len(input))
	for i, line := range input {
		path := jsontext.Pointer("/lines/" + strconv.Itoa(i))
		lines[i] = models.DocumentLine{
			Name: strings.TrimSpace(line.Name), UnitName: strings.TrimSpace(line.UnitName), InventoryItemID: line.InventoryItemID,
			Quantity:  ValueOr(invalid.decimal(path+"/quantity", &line.Quantity), numeric.Decimal{}),
			UnitPrice: ValueOr(invalid.decimal(path+"/unit_price", &line.UnitPrice), numeric.Decimal{}),
			VatRate:   ValueOr(invalid.decimal(path+"/vat_rate", &line.VatRate), numeric.Decimal{}),
		}
	}
	return lines
}

func mcpResumeForm(ctx context.Context, nextOccurrenceOn string) (ResumeForm, error) {
	invalid := mcpFormErrors{}
	form := ResumeForm{NextOccurrenceOn: invalid.date("/next_occurrence_on", &nextOccurrenceOn)}
	return form, validateMCPForm(ctx, &form, invalid)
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
