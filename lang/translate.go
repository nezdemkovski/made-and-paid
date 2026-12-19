package lang

import (
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/text/feature/plural"
	"golang.org/x/text/language"
)

var placeholder = regexp.MustCompile(`\{\{\s*(\w+)\s*\}\}`)

func (t Tag) Has(key string) bool {
	_, ok := t.lookup(key)
	return ok
}

func (t Tag) lookup(key string) (string, bool) {
	for _, tag := range t.Chain() {
		if message, ok := catalogs[tag][key]; ok {
			return message, true
		}
	}
	return "", false
}

func (t Tag) T(key string, args ...any) string {
	values := map[string]string{}
	count, counted := 0, false
	for i := 0; i+1 < len(args); i += 2 {
		name := fmt.Sprint(args[i])
		values[name] = fmt.Sprint(args[i+1])
		if name == "count" {
			if n, ok := args[i+1].(int); ok {
				count, counted = n, true
			}
		}
	}
	message, ok := "", false
	if counted {
		message, ok = t.lookup(key + "_" + t.pluralForm(count))
		if !ok {
			message, ok = t.lookup(key + "_other")
		}
	}
	if !ok {
		message, ok = t.lookup(key)
	}
	if !ok {
		return key
	}
	return placeholder.ReplaceAllStringFunc(message, func(match string) string {
		name := placeholder.FindStringSubmatch(match)[1]
		if value, ok := values[name]; ok {
			return value
		}
		return match
	})
}

var forms = map[plural.Form]string{
	plural.Zero: "zero", plural.One: "one", plural.Two: "two",
	plural.Few: "few", plural.Many: "many", plural.Other: "other",
}

func (t Tag) pluralForm(n int) string {
	if n < 0 {
		n = -n
	}
	form := plural.Cardinal.MatchPlural(language.Make(string(t)), n, 0, 0, 0, 0)
	return forms[form]
}

func (t Tag) Messages(prefix string) map[string]string {
	out := map[string]string{}
	chain := t.Chain()
	for i := len(chain) - 1; i >= 0; i-- {
		for key, message := range catalogs[chain[i]] {
			if strings.HasPrefix(key, prefix+".") {
				out[strings.TrimPrefix(key, prefix+".")] = message
			}
		}
	}
	return out
}
