package migrations

import (
	"context"

	"go.laravel.com/cache"
	"go.laravel.com/queue"
	"go.laravel.com/schema"
	"go.laravel.com/session"

	"app/identity"
)

const (
	moneyTotal     = 14
	moneyPlaces    = 2
	quantityTotal  = 14
	quantityPlaces = 3
)

func createSchema(ctx context.Context) error {
	for _, create := range []func(context.Context) error{
		createUsersTable,
		session.CreateTable,
		cache.CreateTables,
		queue.CreateTables,
		identity.CreateTables,
		createAccountsTables,
		createSettingsTables,
		createBankAccountsTables,
		createContactsTable,
		createInvoicesTables,
		createDealsTables,
		createEstimatesTable,
		createExpensesTables,
		createFilesTables,
		addInvoiceImageReferences,
		createStorageDeletions,
		createBankMovementsTables,
		createInventoryTables,
		createReportsAndTaxesTables,
		createTagsTables,
		createActivityTables,
		createEmailTables,
		createIntegrationTables,
		createMailDeliveries,
		createMCPGrants,
		createMCPClients,
		createMCPRequests,
		createMCPGrantCompanies,
		createEetTables,
		createEetSaleAttempts,
		createMonetaryColumns,
		indexInvoiceRelations,
	} {
		if err := create(ctx); err != nil {
			return err
		}
	}
	return nil
}

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.RememberToken()
		table.Timestamps()
	})
}
