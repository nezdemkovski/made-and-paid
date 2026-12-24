package vat

import (
	"encoding/xml"
	"fmt"
	"reflect"
	"strings"

	"app/support/tax/decimal"
)

const (
	softwareName    = "Fakturace"
	softwareVersion = "1.0"
)

type attr struct {
	name  string
	value any
}

func el(name string, attrs ...attr) string {
	var b strings.Builder
	b.WriteString("<" + name)
	for _, a := range attrs {
		v := attrValue(a.value)
		if v == "" {
			continue
		}
		b.WriteString(" " + a.name + `="`)
		_ = xml.EscapeText(&b, []byte(v))
		b.WriteString(`"`)
	}
	b.WriteString("/>")
	return b.String()
}

func attrValue(value any) string {
	switch x := value.(type) {
	case string:
		return x
	case int:
		if x != 0 {
			return fmt.Sprint(x)
		}
	case int64:
		if x != 0 {
			return fmt.Sprint(x)
		}
	case *string:
		if x != nil {
			return *x
		}
	case nil:
	default:

		switch v := reflect.ValueOf(value); v.Kind() {
		case reflect.String:
			return v.String()
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if v.Int() != 0 {
				return fmt.Sprint(v.Int())
			}
		default:
			panic(fmt.Sprintf("epo: attribute of unsupported type %T", value))
		}
	}
	return ""
}

func envelope(form Form, body []string) string {
	lines := append([]string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`<Pisemnost nazevSW="` + softwareName + `" verzeSW="` + softwareVersion + `">`,
		"<" + string(form) + ">",
	}, body...)
	lines = append(lines, "</"+string(form)+">", "</Pisemnost>", "")
	return strings.Join(lines, "\n")
}

func epoDate(d string) string {
	if len(d) < len("YYYY-MM-DD") {
		return d
	}
	return d[8:10] + "." + d[5:7] + "." + d[0:4]
}

func periodAttrs(p Period) []attr {
	return []attr{{"rok", p.Year}, {"mesic", p.Month}, {"ctvrt", p.Quarter}}
}

func kc(m decimal.Money) any {
	if m.IsZero() {
		return nil
	}
	return m.Rescale(decimal.MoneyScale).String()
}

func bandAttrs(b Bands) []attr {
	var out []attr
	for i, x := range []BandAmount{b.B1, b.B2, b.B3} {
		out = append(out, attr{fmt.Sprintf("zakl_dane%d", i+1), kc(x.Base)}, attr{fmt.Sprintf("dan%d", i+1), kc(x.VAT)})
	}
	return out
}
