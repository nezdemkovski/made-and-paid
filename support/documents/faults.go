package documents

import (
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/invopop/gobl"

	"app/models"
	"app/support/apierr"
	"app/support/tax/country"
	taxdocs "app/support/tax/documents"
)

const goblDocPath = "$.doc"

var ErrDocumentInvalid = apierr.New(http.StatusUnprocessableEntity, "DOCUMENT_INVALID", "The document is invalid")

var faultRules = map[string]country.Fault{
	"GOBL-EU-EN16931-BILL-INVOICE-04": country.FaultSupplierAddress,
	"GOBL-EU-EN16931-BILL-INVOICE-05": country.FaultClientAddress,
	"GOBL-EU-EN16931-BILL-INVOICE-07": {Field: "due_on", Code: "DOCUMENT_DUE_DATE_REQUIRED"},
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

func faultOf(rule, path string) country.Fault {
	if f, ok := faultRules[rule]; ok {
		return f
	}
	if f, ok := Registry().Fault(rule); ok {
		return f
	}
	for _, f := range faultFields {
		if f.path.MatchString(path) {
			return country.Fault{Field: f.field, Code: f.code}
		}
	}
	return country.Fault{Field: "document"}
}

func faultContext(f country.Fault, mode models.VatMode) string {
	if mode == "" || mode == models.VatModeNonPayer {
		return ""
	}
	return f.Context
}

func TaxNumberDueContext(code string, mode models.VatMode) string {
	m, ok := country.Capability[country.MissingTaxNumber](Registry(), code)
	if !ok {
		return ""
	}
	return faultContext(m.MissingTaxNumber(), mode)
}

func blocksIssuing(f country.Fault) bool { return !f.EInvoiceOnly }

func blocksAll(country.Fault) bool { return true }

type goblFault struct {
	message string
	faults  []country.Fault
}

func faultsOf(ge *gobl.Error) []goblFault {
	var out []goblFault
	for _, f := range ge.Faults().List() {
		g := mapFault(string(f.Code()), f.Paths(), f.Message())
		out = append(out, g)
	}
	return out
}

func issuable(err error) bool {
	var ge *gobl.Error
	if !errors.As(err, &ge) || ge.Faults() == nil {
		return false
	}
	found := faultsOf(ge)
	for _, g := range found {
		if slices.ContainsFunc(g.faults, blocksIssuing) {
			return false
		}
	}
	return len(found) > 0
}

func refusedFor(supplier models.PartySnapshot, err error, blocks func(country.Fault) bool) error {
	matched, err := refusal(err, blocks)
	var e *apierr.Error
	if !errors.As(err, &e) {
		return err
	}
	for _, f := range matched {
		if context := faultContext(f, supplier.VatMode); context != "" {
			return e.With("context", context)
		}
	}
	return err
}

func refused(err error) error {
	_, err = refusal(err, blocksAll)
	return err
}

func refusal(err error, blocks func(country.Fault) bool) ([]country.Fault, error) {
	var r *taxdocs.RefusedError
	if !errors.As(err, &r) {
		return nil, err
	}
	var ge *gobl.Error
	if !errors.As(r.Err, &ge) || ge.Faults() == nil {
		return nil, ErrDocumentInvalid.With("errors", map[string][]string{"document": {r.Err.Error()}})
	}
	return formProblem(faultsOf(ge), blocks)
}

func formProblem(faults []goblFault, blocks func(country.Fault) bool) ([]country.Fault, error) {
	var matched []country.Fault
	fields := map[string][]string{}
	codes := map[string]bool{}
	var known, messages, unmapped []string
	for _, g := range faults {
		kept := slices.DeleteFunc(g.faults, func(f country.Fault) bool { return !blocks(f) })
		if len(kept) == 0 {
			continue
		}
		for _, fault := range kept {
			matched = append(matched, fault)
			field, code := fault.Field, fault.Code
			fields[field] = append(fields[field], g.message)
			codes[code] = true
			if code != "" && !slices.Contains(known, code) {
				known = append(known, code)
			}
			if code == "" && !slices.Contains(unmapped, g.message) {
				unmapped = append(unmapped, g.message)
			}
		}
		messages = append(messages, g.message)
	}
	e := ErrDocumentInvalid.With("errors", fields)
	if codes[""] && len(known) > 0 {
		known = append(known, ErrDocumentInvalid.Code)
		messages = unmapped
	}
	if len(known) > 0 {
		e = e.With("faults", known)
	}
	if len(codes) == 1 && !codes[""] {
		for code := range codes {
			e = e.With("fault", code)
		}
	}
	e.Message = strings.Join(messages, "; ")
	return matched, e
}

func mapFault(code string, paths []string, message string) goblFault {

	if len(paths) == 0 {
		paths = []string{""}
	}
	g := goblFault{message: message}
	for _, p := range paths {
		g.faults = append(g.faults, faultOf(code, strings.TrimPrefix(strings.TrimPrefix(p, goblDocPath), ".")))
	}
	return g
}
