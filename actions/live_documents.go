package actions

const (
	liveInvoice = "not i.draft and i.deleted_at is null"
	liveExpense = "not e.draft and e.deleted_at is null"
)

func overdueInvoiceIn(table string) string {
	return table + ".status in (?, ?) and " + table + ".due_on < ?"
}
