package actions

import (
	"reflect"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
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

func rulesFor[S any](target *S, set []namedRules) validation.Rules {
	fields := jsonFields(target)
	specs := make([]validation.FieldRules, 0, len(set))
	for _, r := range set {
		if ptr, ok := fields[r.name]; ok {
			specs = append(specs, fieldRules{ptr: ptr, rules: r.rules})
		}
	}
	return validation.For(target, specs...)
}

var tagRules = on("tags", rule.Max(MaxDocumentTags), rule.Each(rule.Max(TagNameMaxLength)))

var invoiceRules = []namedRules{
	on("autosave_key", rule.UUIDVersion(4)),
	on("custom_id", rule.Max(255)),
	on("reverse_charge_code", reverseChargeCode),
	on("next_step", rule.In(InvoiceNextSteps...)),
	on("lines", rule.Max(500)),
	on("line_changes", rule.Max(500)),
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
	on("autosave_key", rule.UUIDVersion(4)),
	on("custom_id", rule.Max(255)),
	on("lines", rule.Max(500)),
	on("line_changes", rule.Max(500)),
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
	on("custom_id", rule.Max(255)),
	on("reverse_charge_code", reverseChargeCode),
	on("vat_deduction_percent", rule.Between(0, 100)),
	on("lines", rule.Max(500)),
	on("line_changes", rule.Max(500)),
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
	on("line_changes", rule.Max(500)),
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
	on("line_changes", rule.Max(500)),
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
