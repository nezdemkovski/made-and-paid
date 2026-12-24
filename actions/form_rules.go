package actions

import (
	"fmt"
	"reflect"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/tax/reports"
)

type namedRules struct {
	name  string
	rules []validation.Rule
}

func on(name string, rules ...validation.Rule) namedRules {
	return namedRules{name: name, rules: rules}
}

type fieldRules struct {
	ptr   any
	rules []validation.Rule
}

func (f fieldRules) FieldSpec() (any, []validation.Rule, string, string) {
	return f.ptr, f.rules, "", ""
}

func jsonFields(target any) map[string]any {
	v := reflect.ValueOf(target).Elem()
	fields := map[string]any{}
	for i := range v.NumField() {
		name, _, _ := strings.Cut(v.Type().Field(i).Tag.Get("json"), ",")
		if name != "" && name != "-" {
			fields[name] = v.Field(i).Addr().Interface()
		}
	}
	return fields
}

func rulesFor[S any](target *S, sets ...[]namedRules) validation.Rules {
	fields := jsonFields(target)
	var specs []validation.FieldRules
	for _, set := range sets {
		for _, r := range set {
			ptr, ok := fields[r.name]
			if !ok {
				panic(fmt.Sprintf("actions: %T has no field %q", target, r.name))
			}
			specs = append(specs, fieldRules{ptr: ptr, rules: r.rules})
		}
	}
	return validation.For(target, specs...)
}

var tagRules = on("tags", rule.Max(MaxDocumentTags), rule.Each(rule.Max(TagNameMaxLength)))

var lineChangeRules = []namedRules{on("line_changes", rule.Max(500))}

var invoiceCreateRules = []namedRules{
	on("autosave_key", rule.UUIDVersion(4)),
	on("next_step", rule.In(InvoiceNextSteps...)),
}

var estimateCreateRules = []namedRules{on("autosave_key", rule.UUIDVersion(4))}

var invoiceRules = []namedRules{
	on("vat_supply_count", rule.Between(1, 999999)),
	on("vat_turnover_amount", rule.DecimalBetween(0, 2)),
	on("vat_turnover_class", rule.In(reports.TurnoverClasses...)),
	on("custom_id", rule.Max(255)),
	on("reverse_charge_code", reverseChargeCode),
	on("lines", rule.Max(500)),
	on("issued_on", rule.Required),
	on("document_type", rule.In(models.DocumentTypes...)),
	on("number", rule.Max(50)),
	on("payment_reference", paymentReferenceLength, paymentReferencePattern),
	on("due", rule.Min(0), rule.Max(365)),
	on("payment_method", rule.In(models.PaymentMethods...)),
	on("currency", rule.Func(ValidCurrency)),
	on("language", rule.In(models.Languages...)),
	on("iban_visibility", rule.In(models.IbanVisibilities...)),
	on("theme", rule.In(models.Themes...)),
	on("vat_price_mode", rule.In(models.VatPriceModes...)),
	on("proforma_followup", rule.In(models.ProformaFollowups...)),
	on("order_number", rule.Max(100)),
	on("tax_document_ids", rule.Max(50)),
	on("attachment_ids", rule.Max(MaxAttachments)),
	tagRules,
}

var estimateRules = []namedRules{
	on("custom_id", rule.Max(255)),
	on("lines", rule.Max(500)),
	on("issued_on", rule.Required),
	on("expires_on", rule.Required),
	on("document_type", rule.In(models.EstimateDocumentTypes...)),
	on("number", rule.Max(50)),
	on("currency", rule.Func(ValidCurrency)),
	on("language", rule.In(models.Languages...)),
	on("vat_price_mode", rule.In(models.VatPriceModes...)),
	on("order_number", rule.Max(100)),
	on("attachment_ids", rule.Max(MaxAttachments)),
	tagRules,
}

var expenseRules = []namedRules{
	on("income_tax_cost", rule.DecimalBetween(0, 2)),
	on("custom_id", rule.Max(255)),
	on("reverse_charge_code", reverseChargeCode),
	on("vat_deduction_percent", rule.Between(0, 100)),
	on("lines", rule.Max(500)),
	on("issued_on", rule.Required),
	on("received_on", rule.Required),
	on("number", rule.Max(50)),
	on("original_number", rule.Max(100)),
	on("iban", rule.Func(ValidIBAN)),
	on("swift_bic", rule.Func(ValidBIC)),
	on("payment_reference", paymentReferenceLength, paymentReferencePattern),
	on("document_type", rule.In(models.ExpenseDocumentTypes...)),
	on("payment_method", rule.In(models.PaymentMethods...)),
	on("currency", rule.Func(ValidCurrency)),
	on("vat_price_mode", rule.In(models.VatPriceModes...)),
	on("attachment_ids", rule.Max(MaxAttachments)),
	tagRules,
}

var generatorRules = []namedRules{
	on("name", rule.Required, rule.Max(255)),
	on("lines", rule.Max(500)),
	on("document_type", rule.In(models.DocumentTypeInvoice, models.DocumentTypeProforma)),
	on("payment_method", rule.In(models.PaymentMethods...)),
	on("due", rule.Min(0), rule.Max(365)),
	on("currency", rule.Func(ValidCurrency)),
	on("language", rule.In(models.Languages...)),
	on("iban_visibility", rule.In(models.IbanVisibilities...)),
	on("order_number", rule.Max(100)),
	on("theme", rule.In(models.Themes...)),
	on("vat_price_mode", rule.In(models.VatPriceModes...)),
	on("reverse_charge_code", reverseChargeCode),
	on("period_unit", rule.In(models.RecurrenceUnits...)),
	on("period_count", rule.Min(1), rule.Max(1000)),
}

var expenseGeneratorRules = []namedRules{
	on("name", rule.Required, rule.Max(255)),
	on("contact_id", rule.Required),
	on("start_on", rule.Required),
	on("lines", rule.Max(500)),
	on("document_type", rule.In(models.ExpenseDocumentTypes...)),
	on("original_number", rule.Max(100)),
	on("iban", rule.Func(ValidIBAN)),
	on("swift_bic", rule.Func(ValidBIC)),
	on("payment_reference", paymentReferenceLength, paymentReferencePattern),
	on("period_count", rule.Min(1), rule.Max(999)),
	on("period_unit", rule.In(models.RecurrenceUnits...)),
	on("due", rule.Min(0), rule.Max(999)),
	on("payment_method", rule.In(models.PaymentMethods...)),
	on("currency", rule.Func(ValidCurrency)),
	on("reverse_charge_code", reverseChargeCode),
	on("vat_deduction_percent", rule.Between(0, 100)),
	on("vat_price_mode", rule.In(models.VatPriceModes...)),
	tagRules,
}
