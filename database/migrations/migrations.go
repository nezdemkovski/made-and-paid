package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_11_000001_create_schema", Run: createSchema},
	{Name: "2026_12_18_224303_index_document_payments_and_contacts", Run: indexDocumentPaymentsAndContacts},
	{Name: "2026_12_18_225000_add_live_revision_to_accounts", Run: addLiveRevisionToAccounts},
	{Name: "2026_12_20_000001_keep_czech_payment_references_digits", Run: keepCzechPaymentReferencesDigits},
	{Name: "2026_12_20_000002_require_direct_write_consent", Run: requireDirectWriteConsent},
	{Name: "2026_12_20_000003_keep_paid_percent_below_full_while_owed", Run: keepPaidPercentBelowFullWhileOwed},
}
