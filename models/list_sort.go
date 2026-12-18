package models

import "go.laravel.com/model"

type SortOrder string

const (
	Ascending  SortOrder = "asc"
	Descending SortOrder = "desc"
)

var SortOrders = []SortOrder{Ascending, Descending}

type InvoiceSort string

const (
	InvoiceSortIssued  InvoiceSort = "issued"
	InvoiceSortTaxable InvoiceSort = "taxable"
	InvoiceSortPaid    InvoiceSort = "paid"
	InvoiceSortDue     InvoiceSort = "due"
	InvoiceSortNumber  InvoiceSort = "number"
)

var InvoiceSorts = []InvoiceSort{InvoiceSortIssued, InvoiceSortTaxable, InvoiceSortPaid, InvoiceSortDue, InvoiceSortNumber}

var invoiceSortColumns = map[InvoiceSort]string{
	InvoiceSortIssued: "issued_on", InvoiceSortTaxable: "taxable_fulfillment_due", InvoiceSortPaid: "paid_on",
	InvoiceSortDue: "due_on", InvoiceSortNumber: "number",
}

func (s InvoiceSort) Column() string {
	return columnOr(invoiceSortColumns, s, InvoiceSortIssued)
}

type EstimateSort string

const (
	EstimateSortIssued  EstimateSort = "issued"
	EstimateSortExpires EstimateSort = "expires"
	EstimateSortNumber  EstimateSort = "number"
)

var EstimateSorts = []EstimateSort{EstimateSortIssued, EstimateSortExpires, EstimateSortNumber}

var estimateSortColumns = map[EstimateSort]string{
	EstimateSortIssued: "issued_on", EstimateSortExpires: "expires_on", EstimateSortNumber: "number",
}

func (s EstimateSort) Column() string {
	return columnOr(estimateSortColumns, s, EstimateSortIssued)
}

type ExpenseSort string

const (
	ExpenseSortIssuedOn              ExpenseSort = "issued_on"
	ExpenseSortReceivedOn            ExpenseSort = "received_on"
	ExpenseSortTaxableFulfillmentDue ExpenseSort = "taxable_fulfillment_due"
	ExpenseSortPaidOn                ExpenseSort = "paid_on"
	ExpenseSortDueOn                 ExpenseSort = "due_on"
	ExpenseSortNumber                ExpenseSort = "number"
)

var ExpenseSorts = []ExpenseSort{
	ExpenseSortIssuedOn, ExpenseSortReceivedOn, ExpenseSortTaxableFulfillmentDue, ExpenseSortPaidOn, ExpenseSortDueOn,
	ExpenseSortNumber,
}

var expenseSortColumns = map[ExpenseSort]string{
	ExpenseSortIssuedOn: "issued_on", ExpenseSortReceivedOn: "received_on",
	ExpenseSortTaxableFulfillmentDue: "taxable_fulfillment_due", ExpenseSortPaidOn: "paid_on",
	ExpenseSortDueOn: "due_on", ExpenseSortNumber: "number",
}

func (s ExpenseSort) Column() string {
	return columnOr(expenseSortColumns, s, ExpenseSortIssuedOn)
}

func columnOr[S comparable](columns map[S]string, sort, fallback S) string {
	if column, ok := columns[sort]; ok {
		return column
	}
	return columns[fallback]
}

func Sorted[T any](column string, order SortOrder) func(*model.Builder[T]) *model.Builder[T] {
	return sortedBy[T](column, order, "")
}

func SortedNullsLast[T any](column string, order SortOrder) func(*model.Builder[T]) *model.Builder[T] {
	return sortedBy[T](column, order, " nulls last")
}

func sortedBy[T any](column string, order SortOrder, nulls string) func(*model.Builder[T]) *model.Builder[T] {
	direction := Descending
	if order == Ascending {
		direction = Ascending
	}
	return func(q *model.Builder[T]) *model.Builder[T] {
		return q.OrderByRaw(column + " " + string(direction) + nulls).OrderByRaw("id " + string(direction))
	}
}
