package actions

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/tax/reports"
)

var (
	autosaveKeyRule               = rule.UUIDVersion(4)
	documentCustomIDRule          = rule.Max(255)
	documentNumberRule            = rule.Max(50)
	documentPaymentReferenceRules = []validation.Rule{paymentReferenceLength, paymentReferencePattern}
	documentPaymentMethodRule     = rule.In(models.PaymentMethods...)
	documentCurrencyRule          = rule.Func(ValidCurrency)
	documentLanguageRule          = rule.In(models.Languages...)
	documentIBANVisibilityRule    = rule.In(models.IbanVisibilities...)
	documentThemeRule             = rule.In(models.Themes...)
	documentVATPriceModeRule      = rule.In(models.VatPriceModes...)
	documentOrderNumberRule       = rule.Max(100)
	documentAttachmentIDsRule     = rule.Max(MaxAttachments)
	documentTagRules              = []validation.Rule{
		rule.Max(MaxDocumentTags),
		rule.Each(rule.Max(TagNameMaxLength)).Label("validation.fields.tag"),
	}
	documentLineLimitRule = rule.Max(500)

	invoiceTypeRule       = rule.In(models.DocumentTypes...)
	invoiceDueRules       = []validation.Rule{rule.Min(0), rule.Max(365)}
	vatSupplyCountRule    = rule.Between(1, 999999)
	vatTurnoverAmountRule = rule.DecimalBetween(0, 2)
	vatTurnoverClassRule  = rule.In(reports.TurnoverClasses...)
	proformaFollowupRule  = rule.In(models.ProformaFollowups...)
	taxDocumentIDsRule    = rule.Max(50)

	estimateTypeRule = rule.In(models.EstimateDocumentTypes...)

	expenseTypeRule                = rule.In(models.ExpenseDocumentTypes...)
	expenseIncomeTaxCostRule       = rule.DecimalBetween(0, 2)
	expenseVATDeductionPercentRule = rule.Between(0, 100)
	expenseOriginalNumberRule      = rule.Max(100)
	expenseIBANRule                = rule.Func(ValidIBAN)
	expenseBICRule                 = rule.Func(ValidBIC)

	generatorNameRules               = []validation.Rule{rule.Required, rule.Max(255)}
	generatorPeriodUnitRule          = rule.In(models.RecurrenceUnits...)
	invoiceGeneratorTypeRule         = rule.In(models.DocumentTypeInvoice, models.DocumentTypeProforma)
	invoiceGeneratorPeriodCountRules = []validation.Rule{rule.Min(1), rule.Max(1000)}
	expenseGeneratorDueRules         = []validation.Rule{rule.Min(0), rule.Max(999)}
	expenseGeneratorPeriodCountRules = []validation.Rule{rule.Min(1), rule.Max(999)}
)
