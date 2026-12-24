package documents

import (
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/invopop/gobl"

	"app/support/apierr"
	taxdocs "app/support/tax/documents"
)

const goblDocPath = "$.doc"

var ErrDocumentInvalid = apierr.New(http.StatusUnprocessableEntity, "DOCUMENT_INVALID", "The document is invalid")

type faultTarget struct{ field, code string }

var faultRules = map[string]faultTarget{
	"GOBL-EU-EN16931-BILL-INVOICE-04": {"supplier_address", "SUPPLIER_ADDRESS_REQUIRED"},
	"GOBL-EU-EN16931-BILL-INVOICE-05": {"client_address", "CONTACT_ADDRESS_REQUIRED"},
	"GOBL-EU-EN16931-BILL-INVOICE-07": {"due_on", "DOCUMENT_DUE_DATE_REQUIRED"},
}

var faultFields = []struct {
	path  *regexp.Regexp
	field string
	code  string
}{
	{regexp.MustCompile(`^supplier\.tax_id`), "supplier_vat_no", "SUPPLIER_VAT_ID_INVALID"},
	{regexp.MustCompile(`^customer\.tax_id`), "client_vat_no", "CONTACT_VAT_ID_INVALID"},
	{regexp.MustCompile(`^lines`), "lines", "DOCUMENT_LINES_INVALID"},
	{regexp.MustCompile(`^currency|^exchange_rates`), "exchange_rate", "EXCHANGE_RATE_INVALID"},
	{regexp.MustCompile(`^payment\.instructions`), "bank_account_id", "BANK_ACCOUNT_INVALID"},
}

func faultOf(rule, path string) (field, code string) {
	if f, ok := faultRules[rule]; ok {
		return f.field, f.code
	}
	for _, f := range faultFields {
		if f.path.MatchString(path) {
			return f.field, f.code
		}
	}
	return "document", ""
}

func refused(err error) error {
	var r *taxdocs.RefusedError
	if !errors.As(err, &r) {
		return err
	}
	var ge *gobl.Error
	if !errors.As(r.Err, &ge) || ge.Faults() == nil {
		return ErrDocumentInvalid.With("errors", map[string][]string{"document": {r.Err.Error()}})
	}
	faults := newFormFaults()
	for _, f := range ge.Faults().List() {
		faults.add(string(f.Code()), f.Paths(), f.Message())
	}
	return faults.problem()
}

type formFaults struct {
	fields                    map[string][]string
	codes                     map[string]bool
	known, messages, unmapped []string
}

func newFormFaults() formFaults {
	return formFaults{fields: map[string][]string{}, codes: map[string]bool{}}
}

func (ff *formFaults) add(rule string, paths []string, message string) {
	if len(paths) == 0 {
		paths = []string{""}
	}
	for _, p := range paths {
		field, code := faultOf(rule, strings.TrimPrefix(strings.TrimPrefix(p, goblDocPath), "."))
		ff.fields[field] = append(ff.fields[field], message)
		ff.codes[code] = true
		if code != "" && !slices.Contains(ff.known, code) {
			ff.known = append(ff.known, code)
		}
		if code == "" && !slices.Contains(ff.unmapped, message) {
			ff.unmapped = append(ff.unmapped, message)
		}
	}
	ff.messages = append(ff.messages, message)
}

func (ff formFaults) problem() *apierr.Error {
	e := ErrDocumentInvalid.With("errors", ff.fields)
	if ff.codes[""] && len(ff.known) > 0 {
		ff.known = append(ff.known, ErrDocumentInvalid.Code)
		ff.messages = ff.unmapped
	}
	if len(ff.known) > 0 {
		e = e.With("faults", ff.known)
	}
	if len(ff.codes) == 1 && !ff.codes[""] {
		for code := range ff.codes {
			e = e.With("fault", code)
		}
	}
	e.Message = strings.Join(ff.messages, "; ")
	return e
}
