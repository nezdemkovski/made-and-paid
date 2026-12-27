package documents

import (
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/tax"
)

func SetDeliveryOwned(inv *bill.Invoice, ubl bool) {
	if inv.Customer == nil {
		return
	}
	on := inv.OperationDate
	if on == nil {
		on = &inv.IssueDate
	}
	if !hasExportLine(inv) {
		receiver := org.Party{Name: inv.Customer.Name, Addresses: inv.Customer.Addresses}
		inv.Delivery = &bill.DeliveryDetails{Date: on, Receiver: &receiver}
		return
	}
	if ubl {
		if inv.Ordering == nil {
			inv.Ordering = new(bill.Ordering)
		}
		inv.Ordering.Period = &cal.Period{Start: on, End: on}
		inv.Delivery = nil
		return
	}
	inv.Delivery = &bill.DeliveryDetails{Date: on}
}

func hasExportLine(inv *bill.Invoice) bool {
	for _, line := range inv.Lines {
		if vat := line.Taxes.Get(tax.CategoryVAT); vat != nil && vat.Key == tax.KeyExport {
			return true
		}
	}
	return false
}
