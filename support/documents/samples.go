package documents

import (
	"context"
	"fmt"
	"html/template"

	"go.laravel.com/date"
	"go.laravel.com/lang"
	"go.laravel.com/numeric"

	"app/languages"
	"app/models"
)

func ThemeSample(ctx context.Context, design models.ThemeDesign, language models.Language, currency string, today date.Date) InvoicePage {
	ctx = languages.In(ctx, language.Tag())
	amount := func(n int64) string { return FormatMoney(numeric.FromInt(n), currency, language) }
	bank := Field{Label: lang.Get(ctx, "documents.bankAccount"), Value: "123456789 / 0100"}
	dates := []Field{{Label: lang.Get(ctx, "documents.issuedOn"), Value: FormatDate(today, language)}, {Label: lang.Get(ctx, "documents.dueOn"), Value: FormatDate(today.AddDays(14), language)}}
	return InvoicePage{
		Theme: design.Value, Color: template.CSS(design.Color), OnColor: template.CSS(textOn(design.Color)),
		Cover: coverOf(models.HeaderCover1), Title: lang.Get(ctx, "documents.invoice"), Number: fmt.Sprintf("%d-0018", today.Year),
		SupplierTitle: lang.Get(ctx, "documents.supplier"),
		Supplier:      PageParty{Name: "Forma Studio", Address: []string{"Křižíkova 12", "186 00 Praha"}},
		Customer:      PageParty{Name: "Linea Design", Address: []string{"Masarykova 7", "602 00 Brno"}},
		Dates:         dates, Payment: []Field{bank},
		Raw: PageRaw{BankAccount: bank.Value, IssuedOn: dates[0].Value, DueOn: dates[1].Value},
		Lines: PageLines{Rows: []PageLine{
			{Name: []string{"Studio"}, Base: amount(1250)},
			{Name: []string{"Design"}, Base: amount(500)},
			{Name: []string{"Print"}, Base: amount(250)},
		}},
		Total: amount(2000), AmountDue: amount(2000),
	}
}
