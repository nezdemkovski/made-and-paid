package documents

import (
	"cmp"
	"regexp"

	"go.laravel.com/str"
)

const (
	slugLimit    = 40
	fallbackSlug = "company"
)

var notInFileName = regexp.MustCompile(`[^\w.-]+`)

func Slug(name string) string {
	slug := str.Slug(str.ASCII(name))
	if len(slug) > slugLimit {
		slug = slug[:slugLimit]
	}
	return cmp.Or(slug, fallbackSlug)
}

func PdfFileName(number string, accountName string, withSlug bool) string {
	name := notInFileName.ReplaceAllString(number, "-") + ".pdf"
	if withSlug {
		return Slug(accountName) + "-" + name
	}
	return name
}
