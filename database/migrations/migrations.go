package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_11_000001_create_schema", Run: createSchema},
	{Name: "2026_12_18_224303_index_document_payments_and_contacts", Run: indexDocumentPaymentsAndContacts},
	{Name: "2026_12_18_225000_add_live_revision_to_accounts", Run: addLiveRevisionToAccounts},
	{Name: "2026_12_20_000001_keep_czech_payment_references_digits", Run: keepCzechPaymentReferencesDigits},
	{Name: "2026_12_20_000002_require_direct_write_consent", Run: requireDirectWriteConsent},
	{Name: "2026_12_20_000003_keep_paid_percent_below_full_while_owed", Run: keepPaidPercentBelowFullWhileOwed},
	{Name: "2026_12_24_000001_correct_vat_reporting", Run: correctVATReporting},
	{Name: "2026_12_24_000002_record_income_tax_cost", Run: recordIncomeTaxCost},
	{Name: "2026_12_24_000003_bound_fixed_exchange_rates", Run: boundFixedExchangeRates},
	{Name: "2026_12_24_000004_classify_vat_turnover", Run: classifyVATTurnover},
	{Name: "2026_12_24_000005_stock_valuation", Run: stockValuation},
	{Name: "2026_12_24_000006_record_vat_supply_details", Run: recordVATSupplyDetails},
	{Name: "2026_12_24_000007_record_vat_coefficient", Run: recordVATCoefficient},
	{Name: "2026_12_24_000008_vat_traveller_refunds", Run: vatTravellerRefunds},
	{Name: "2026_12_24_000009_store_purchase_vat_breakdown", Run: storePurchaseVATBreakdown},
	{Name: "2026_12_24_000010_preserve_fixed_rate_periods", Run: preserveFixedRatePeriods},
	{Name: "2026_12_24_000011_vat_settlements", Run: vatSettlements},
	{Name: "2026_12_24_000015_mark_unspecified_advances", Run: markUnspecifiedAdvances},
	{Name: "2026_12_24_000018_mixed_turnover", Run: mixedTurnover},
	{Name: "2026_12_24_000019_vat_turnover_adjustments", Run: vatTurnoverAdjustments},
	{Name: "2026_12_24_000020_record_car_commissioning", Run: recordCarCommissioning},
	{Name: "2026_12_24_000021_vat_supplements", Run: vatSupplements},
	{Name: "2026_12_24_000022_record_vat_adjustment_notification", Run: recordVATAdjustmentNotification},
	{Name: "2026_12_24_000023_preserve_document_rates", Run: preserveDocumentRates},
	{Name: "2026_12_24_000026_report_start_year", Run: reportStartYear},
	{Name: "2026_12_24_000027_classify_eu_purchases", Run: classifyEUPurchases},
	{Name: "2026_12_24_000028_classify_recurring_eu_purchases", Run: classifyRecurringEUPurchases},
	{Name: "2026_12_24_000029_payment_rate_evidence", Run: paymentRateEvidence},
}
