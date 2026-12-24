package country

type Fault struct {
	Field, Code, Context string
	EInvoiceOnly         bool
}

var (
	FaultSupplierAddress = Fault{Field: "supplier_address", Code: "SUPPLIER_ADDRESS_REQUIRED"}
	FaultClientAddress   = Fault{Field: "client_address", Code: "CONTACT_ADDRESS_REQUIRED"}
)

type Faults interface {
	Country
	Faults() map[string]Fault
}

type MissingTaxNumber interface {
	Country
	MissingTaxNumber() Fault
}
