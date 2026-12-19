package documents

import (
	"fmt"
	"html/template"
	"strconv"
	"strings"

	"github.com/skip2/go-qrcode"

	"app/models"
	"app/support/money"
	"app/support/tax/country"
)

const qrPlatbaLabel = "QRPLATBA"

func InvoicePaymentCode(i models.Invoice, message string) *country.EncodedPaymentCode {
	if i.PaymentMethod != models.PaymentMethodBank || i.HideBankAccount || i.Remaining.Sign() <= 0 {
		return nil
	}
	amount, err := money.ToAmount(i.Remaining)
	if err != nil {
		return nil
	}
	code, ok := Registry().PaymentCode(value(i.Supplier.V.Country), country.PaymentCode{
		Name: i.Supplier.V.Name, IBAN: value(i.IBAN), BIC: value(i.SwiftBIC), Account: value(i.BankAccountNumber), Amount: amount, Currency: i.Currency,
		Reference: value(i.PaymentReference), Message: message, Number: value(i.Number),
		Advance: i.DocumentType == models.DocumentTypeProforma,
	})
	if !ok {
		return nil
	}
	return &code
}

func QrMessage(i models.Invoice, mode models.QrMessage) string {
	switch mode {
	case models.QrMessageQrPlatba:
		return qrPlatbaLabel
	case models.QrMessageClientName:
		return strings.ToUpper(i.Client.V.Name)
	}
	return strings.ToUpper(i.Supplier.V.Name)
}

func QrSvg(text string) (template.HTML, error) {
	code, err := qrcode.New(text, qrcode.Medium)
	if err != nil {
		return "", fmt.Errorf("documents: qr code: %w", err)
	}
	code.DisableBorder = true
	modules := code.Bitmap()
	size := len(modules)
	n := strconv.Itoa(size)
	return template.HTML(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ` + n + ` ` + n + `" shape-rendering="crispEdges">` +
		`<path fill="#ffffff" d="M0 0h` + n + `v` + n + `H0z"/><path stroke="#000000" d="` + qrPath(modules) + `"/></svg>` + "\n"), nil
}

func qrPath(modules [][]bool) string {
	var b strings.Builder
	size := len(modules)
	moveBy, length := 0, 0
	for row := range size {
		newRow := true
		for col := range size {
			if !modules[row][col] {
				moveBy++
				continue
			}
			length++
			if col == 0 || !modules[row][col-1] {
				if newRow {
					fmt.Fprintf(&b, "M%d %s", col, strconv.FormatFloat(float64(row)+0.5, 'f', -1, 64))
				} else {
					fmt.Fprintf(&b, "m%d 0", moveBy)
				}
				moveBy, newRow = 0, false
			}
			if col+1 >= size || !modules[row][col+1] {
				fmt.Fprintf(&b, "h%d", length)
				length = 0
			}
		}
	}
	return b.String()
}
