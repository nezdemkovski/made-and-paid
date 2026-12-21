package emails

import (
	"regexp"
	"slices"
	"strings"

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

func HasLink(texts ...string) bool {
	return slices.ContainsFunc(texts, func(text string) bool { return strings.Contains(text, "#link#") })
}

func AttachedPdf(language models.Language) string {
	return language.Tag().T("emails.attached_pdf")
}

func DefaultTemplate(kind models.EmailKind, language models.Language, accountName string) Template {
	tag, key := language.Tag(), "emails."+string(kind)
	return Template{Subject: tag.T(key + ".subject"), Body: tag.T(key+".body", "name", accountName)}
}
