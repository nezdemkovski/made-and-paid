package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_11_000001_create_schema", Run: createSchema},
	{Name: "2026_12_18_224303_index_document_payments_and_contacts", Run: indexDocumentPaymentsAndContacts},
}
