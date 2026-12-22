package emails

import (
	"context"
	"regexp"

	"go.laravel.com/lang"

	"app/languages"
	"app/models"
)

type Template struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

var (
	invoicePlaceholders  = []string{"no", "link", "payment_reference", "price", "due", "overdue", "bank", "note"}
	estimatePlaceholders = []string{"no", "link", "expiration", "note"}
)

func PlaceholdersFor(kind models.EmailKind) []string {
	if kind == models.EmailEstimate {
		return estimatePlaceholders
	}
	return invoicePlaceholders
}

var placeholder = regexp.MustCompile(`#(no|link|payment_reference|price|due|overdue|bank|note|expiration)#`)

func Fill(text string, vars map[string]string) string {
	return placeholder.ReplaceAllStringFunc(text, func(match string) string {
		if v, ok := vars[match[1:len(match)-1]]; ok {
			return v
		}
		return match
	})
}

func DefaultTemplate(ctx context.Context, kind models.EmailKind, language models.Language, accountName string) Template {
	ctx, key := languages.In(ctx, language.Tag()), "emails."+string(kind)
	return Template{Subject: lang.Get(ctx, key+".subject"), Body: lang.Get(ctx, key+".body", "name", accountName)}
}
