package migrations

import (
	"go.laravel.com/db"
	"go.laravel.com/workflow"
)

var All = []db.Migration{
	{Name: "2026_12_11_000001_create_schema", Run: createSchema},
	{Name: "2026_12_18_224303_index_document_payments_and_contacts", Run: indexDocumentPaymentsAndContacts},
	{Name: "2026_12_18_225000_add_live_revision_to_accounts", Run: addLiveRevisionToAccounts},
	{Name: "2026_12_20_000001_keep_czech_payment_references_digits", Run: keepCzechPaymentReferencesDigits},
	{Name: "2026_12_20_000002_require_direct_write_consent", Run: requireDirectWriteConsent},
	{Name: "2026_12_20_000003_keep_paid_percent_below_full_while_owed", Run: keepPaidPercentBelowFullWhileOwed},
	{Name: "2026_12_24_000001_reporting_and_document_rates", Run: reportingAndDocumentRates},
	{Name: "2026_12_24_000024_document_delivery_and_archive", Run: documentDeliveryAndArchive},
	{Name: "2026_12_24_000031_approved_email_content", Run: approvedEmailContent},
	{Name: "2026_12_27_000001_native_authentication", Run: nativeAuthentication},
	{Name: "2026_12_27_000006_create_workflow_tables", Run: workflow.CreateTables},
}
