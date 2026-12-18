package jobs

import (
	"app/jobs/cleanup"
	"app/listeners"
)

var All = []any{
	listeners.DeliverWebhook{},
	listeners.EmailRecurringInvoice{},
	listeners.SendPaymentEmails{},
	cleanup.Delete{},
	cleanup.Sweep{},
	RefreshAresContact{},
	RecordWorkerProgress{},
	PurgeOrphanFiles{},
	PurgeExports{},
	PurgeExpiredMCPAccess{},
	PurgeWebhookDeliveries{},
	GenerateExport{},
	PurgeAutosavedDrafts{},
	PurgeTrash{},
	DeliverScheduledEmails{},
	DeliverScheduledEmail{},
}
