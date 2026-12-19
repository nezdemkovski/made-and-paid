package lang

import (
	"fmt"
	"regexp"
	"testing"

	"golang.org/x/text/feature/plural"
	"golang.org/x/text/language"
)

var placeholder = regexp.MustCompile(`\{\{\s*(\w+)\s*\}\}`)

func (t Tag) Has(key string) bool {
	_, ok := t.lookup(key)
	return ok
}

func (t Tag) lookup(key string) (string, bool) {
	return t.find([]string{key}, 0, false)
}

func (t Tag) T(key string, args ...any) string {
	return t.translate([]string{key}, args)
}

func (t Tag) ForCountry(key, country string, args ...any) string {
	if country == "" {
		return t.translate([]string{key}, args)
	}
	return t.translate([]string{key + "_" + country, key}, args)
}

func (t Tag) translate(keys []string, args []any) string {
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
	message, ok := t.find(keys, count, counted)
	if !ok {
		if testing.Testing() {
			panic("lang: no " + string(t) + " text for " + keys[len(keys)-1])
		}
		return keys[len(keys)-1]
	}
	return placeholder.ReplaceAllStringFunc(message, func(match string) string {
		name := placeholder.FindStringSubmatch(match)[1]
		if value, ok := values[name]; ok {
			return value
		}
		return match
	})
}

func (t Tag) find(keys []string, count int, counted bool) (string, bool) {
	for _, layer := range t.Chain() {
		for _, key := range keys {
			candidates := []string{key}
			if counted {
				candidates = []string{key + "_" + t.pluralForm(count), key + "_other", key}
			}
			for _, candidate := range candidates {
				if message, ok := catalogs[layer][candidate]; ok {
					return message, true
				}
			}
		}
	}
	return "", false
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
