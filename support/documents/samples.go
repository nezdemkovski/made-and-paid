package documents

import (
	"context"
	"fmt"
	"html/template"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
)

func ThemeSample(ctx context.Context, design models.ThemeDesign, language models.Language, currency string, today date.Date) InvoicePage {
	t := TextsFor(ctx, language)
	amount := func(n int64) string { return FormatMoney(numeric.FromInt(n), currency, language) }
	bank := Field{Label: t.BankAccount, Value: "123456789 / 0100"}
	dates := []Field{{Label: t.IssuedOn, Value: FormatDate(today, language)}, {Label: t.DueOn, Value: FormatDate(today.AddDays(14), language)}}
	return InvoicePage{
		Theme: design.Value, Color: template.CSS(design.Color), OnColor: template.CSS(textOn(design.Color)),
		Cover: coverOf(models.HeaderCover1), Lang: htmlLang(language), Title: t.Invoice, Number: fmt.Sprintf("%d-0018", today.Year),
		Labels: PageLabels{Supplier: t.Supplier, Customer: t.Customer, SupplierTitle: t.Supplier, AmountDue: t.AmountDue,
			BankAccount: t.BankAccount, IssuedOn: t.IssuedOn, DueOn: t.DueOn, PaymentMethod: t.PaymentMethod},
		Supplier: PageParty{Name: "Forma Studio", Address: []string{"Křižíkova 12", "186 00 Praha"}},
		Customer: PageParty{Name: "Linea Design", Address: []string{"Masarykova 7", "602 00 Brno"}},
		Dates:    dates, Payment: []Field{bank},
		Raw: PageRaw{BankAccount: bank.Value, IssuedOn: dates[0].Value, DueOn: dates[1].Value},
		Lines: PageLines{Item: t.Item, Price: t.Price, Total: t.Total, Rows: []PageLine{
			{Name: []string{"Studio"}, Base: amount(1250)},
			{Name: []string{"Design"}, Base: amount(500)},
			{Name: []string{"Print"}, Base: amount(250)},
		}},
		Total: amount(2000), AmountDue: amount(2000),
	}
}
