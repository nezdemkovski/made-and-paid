package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"time"

	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
	"app/support/documents"
	"app/support/money"
	"app/support/spreadsheet"
	"app/support/tax/countries/cz/vat"
	"app/support/tax/country"
	"app/support/tax/decimal"
)

const (
	monthsInVat = 12
	quarters    = 4
)

var (
	ErrCountryUnsupported  = apierr.New(http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED", "Not available for this country yet")
	errMixedZeroTreatments = apierr.New(http.StatusUnprocessableEntity, "VAT_TREATMENT_CONFLICT", "This period contains an invoice with multiple zero-rate treatments. Complete the filing manually.")
	errMixedCoefficients   = apierr.New(http.StatusUnprocessableEntity, "VAT_COEFFICIENT_CONFLICT", "Use the same coefficient for all mixed purchases in this period.")
	errVatPeriodInvalid    = apierr.BadRequest("VAT_PERIOD_INVALID", "Invalid period")

	vatPeriodCode = regexp.MustCompile(`^(\d{1,2})([mq])$`)

	vatFileNames = map[models.VatFileKind]string{
		models.VatFileReturn: "DPH", models.VatFileControlStatement: "KH", models.VatFileRecapitulative: "SH",
	}
)

type VatPeriod struct {
	Year    int    `json:"year"`
	Month   *int   `json:"month"`
	Quarter *int   `json:"quarter"`
	From    string `json:"from"`
	To      string `json:"to"`
}

func (p VatPeriod) Code() string {
	if p.Month != nil {
		return strconv.Itoa(*p.Month) + "m"
	}
	return strconv.Itoa(*p.Quarter) + "q"
}

func (p VatPeriod) suffix() string {
	if p.Month != nil {
		return fmt.Sprintf("%d-%02d", p.Year, *p.Month)
	}
	return fmt.Sprintf("%d-Q%d", p.Year, *p.Quarter)
}

func ParseVatPeriod(year int, code string) (VatPeriod, error) {
	m := vatPeriodCode.FindStringSubmatch(code)
	if m == nil || year < models.MinYear || year > models.MaxYear {
		return VatPeriod{}, errVatPeriodInvalid
	}
	n, _ := strconv.Atoi(m[1])
	monthly := periodUnit(m[2]) == periodMonth
	if n < 1 || (monthly && n > monthsInVat) || (!monthly && n > quarters) {
		return VatPeriod{}, errVatPeriodInvalid
	}
	first, last := n, n
	p := VatPeriod{Year: year}
	if monthly {
		p.Month = &n
	} else {
		first, last = n*3-2, n*3
		p.Quarter = &n
	}
	lastDay := time.Date(year, time.Month(last)+1, 0, 0, 0, 0, 0, time.UTC).Day()
	p.From, p.To = fmt.Sprintf("%d-%02d-01", year, first), fmt.Sprintf("%d-%02d-%02d", year, last, lastDay)
	return p, nil
}

type VatDocumentRef struct {
	ID     int          `json:"id"`
	Kind   country.Kind `json:"kind"`
	Number string       `json:"number"`
}

type VatPeriodIssue struct {
	Code      string           `json:"code"`
	Omitted   bool             `json:"omitted"`
	Count     int              `json:"count"`
	Documents []VatDocumentRef `json:"documents"`
}

type VatPeriodSummary struct {
	GroupQuarter         int                    `json:"group_quarter"`
	Supplement           *country.VATSupplement `json:"supplement"`
	CanSupplement        bool                   `json:"can_supplement"`
	ReviewAdjustmentOnly bool                   `json:"review_adjustment_only"`
	ReviewEmptyReturn    bool                   `json:"review_empty_return"`
	ReviewNegativeTie    bool                   `json:"review_negative_tie"`
	Settlement           *country.VATSettlement `json:"settlement"`
	SettlementChange     numeric.Decimal        `json:"settlement_change"`
	CanSettle            bool                   `json:"can_settle"`
	TravellerRefunds     numeric.Decimal        `json:"traveller_refunds"`
	RefundLine           numeric.Decimal        `json:"refund_line"`
	CanRecordRefunds     bool                   `json:"can_record_refunds"`
	ExcludedCount        int                    `json:"excluded_count"`
	Issues               []VatPeriodIssue       `json:"issues"`
	VatPeriod
	Code              string                                  `json:"code"`
	Documents         int                                     `json:"documents"`
	OutputVat         numeric.Decimal                         `json:"output_vat"`
	Deduction         numeric.Decimal                         `json:"deduction"`
	Result            numeric.Decimal                         `json:"result"`
	EuServices        numeric.Decimal                         `json:"eu_services"`
	OwnTax            numeric.Decimal                         `json:"own_tax"`
	ExcessDeduction   numeric.Decimal                         `json:"excess_deduction"`
	RecapReviews      []country.VATRecapReview                `json:"recap_reviews"`
	HasRecapitulative bool                                    `json:"has_recapitulative"`
	Restrictions      map[country.Form]country.VATRestriction `json:"restrictions"`
}

type VatYear struct {
	HasVatNo bool               `json:"has_vat_no"`
	Year     int                `json:"year"`
	VatMode  models.VatMode     `json:"vat_mode"`
	Periods  []VatPeriodSummary `json:"periods"`
}

type VatFilingProfileView struct {
	models.VatFilingProfile
	EffectiveTaxpayerType models.TaxpayerType `json:"effective_taxpayer_type"`
}

type VatFilingProfileForm struct {
	TaxpayerType      *models.TaxpayerType `json:"taxpayer_type"`
	TaxOffice         *string              `json:"tax_office"`
	TaxOfficeBranch   *string              `json:"tax_office_branch"`
	ActivityCode      *string              `json:"activity_code"`
	ReverseChargeCode *string              `json:"reverse_charge_code"`
}

func (f *VatFilingProfileForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TaxpayerType, rule.In(models.TaxpayerTypes...)),
		rule.Field(&f.TaxOffice, rule.Regex(`^\d{0,3}$`)),
		rule.Field(&f.TaxOfficeBranch, rule.Regex(`^\d{0,4}$`)),
		rule.Field(&f.ActivityCode, rule.Regex(`^\d{0,6}$`)),
		rule.Field(&f.ReverseChargeCode, rule.Max(3)),
	)
}

func vatFilings(ctx context.Context, accountID int64) (country.VATFilings, models.Company, error) {
	company, err := CompanyOf(ctx, accountID)
	if err != nil {
		return nil, models.Company{}, err
	}
	filings, ok := country.Capability[country.VATFilings](documents.Registry(), company.Country)
	if !ok {
		return nil, company, ErrCountryUnsupported
	}
	return filings, company, nil
}

type vatInvoiceRow struct {
	Correction           bool                 `db:"correction"`
	AdjustmentNotifiedOn string               `db:"adjustment_notified_on"`
	CodeBases            []byte               `db:"code_bases"`
	DomesticRC           bool                 `db:"vat_domestic_rc"`
	SpecialService       bool                 `db:"vat_special_service"`
	SupplyCount          int                  `db:"vat_supply_count"`
	FilingDate           string               `db:"filing_date"`
	ZeroLines            []byte               `db:"zero_lines"`
	MixedZeroTreatment   bool                 `db:"mixed_zero_treatment"`
	ZeroTreatment        country.VATTreatment `db:"zero_treatment"`
	VATPayer             bool                 `db:"vat_payer"`
	ID                   int64                `db:"id"`
	Number               string               `db:"number"`
	Date                 string               `db:"date"`
	PartyName            string               `db:"party_name"`
	PartyVatNo           string               `db:"party_vat_no"`
	PartyCountry         string               `db:"party_country"`
	ReverseCharge        bool                 `db:"reverse_charge"`
	ReverseChargeCode    *string              `db:"reverse_charge_code"`
	VATDeductionPercent  *int                 `db:"vat_deduction_percent"`
	CarUseDated          bool                 `db:"car_use_dated"`
	VATCarLimit          bool                 `db:"vat_car_limit"`
	VATCoefficient       *int                 `db:"vat_coefficient"`
	Rows                 []byte               `db:"rows"`
}

type vatAmountRow struct {
	Rate json.Number   `json:"rate"`
	Base decimal.Money `json:"base_local"`
	Vat  decimal.Money `json:"vat_local"`
}

func vatDocuments(ctx context.Context, accountID int64, from, to string) ([]country.VATDocument, error) {
	docs, _, err := vatFilingDocuments(ctx, accountID, from, to, false)
	return docs, err
}

func vatFilingDocuments(ctx context.Context, accountID int64, from, to string, includeRecap bool) ([]country.VATDocument, []country.VATDocument, error) {
	invoices, err := db.Select[vatInvoiceRow](ctx, `select i.id, (i.supplier->>'vat_payer')::boolean as vat_payer, coalesce(i.number, i.id::text) as number,
		case when i.transferred_tax_liability and jsonb_path_exists(i.lines, '$[*].vat_rc_code')
			then (select jsonb_agg(jsonb_build_object('code', coalesce(nullif(l->>'vat_rc_code',''), i.reverse_charge_code),
			'base', i.line_summaries->(pos::int - 1)->'base') order by pos)
			from jsonb_array_elements(i.lines) with ordinality as x(l,pos)) end as code_bases,
		i.vat_domestic_rc, false as vat_special_service, coalesce(i.vat_supply_count,1) as vat_supply_count,
		coalesce(i.taxable_fulfillment_due, i.issued_on)::text as filing_date,
		i.document_type = ? as correction, coalesce(i.vat_adjustment_notified_on::text, '') as adjustment_notified_on,
		z.treatments > 1 as mixed_zero_treatment,
 case when z.treatments = 2 and not i.transferred_tax_liability and i.currency = ? and i.advances_total = 0 then (
 select jsonb_agg(jsonb_build_object('treatment',l->>'vat_treatment','base',i.line_summaries->(pos::int - 1)->'base'))
 from jsonb_array_elements(i.lines) with ordinality as x(l,pos) where (l->>'vat_rate')::numeric = 0
 ) end as zero_lines,
		case when z.treatments = 1 then z.treatment else '' end as zero_treatment,
		coalesce(i.taxable_fulfillment_due, i.issued_on)::text as date, coalesce(i.client->>'name', '') as party_name,
		coalesce(i.client->>'vat_no', '') as party_vat_no, coalesce(i.client->>'country', '') as party_country,
		i.transferred_tax_liability as reverse_charge, i.reverse_charge_code, null::integer as vat_deduction_percent, false as vat_car_limit,false as car_use_dated, null::int as vat_coefficient,
		coalesce(nullif(i.vat_rows_after_advances, '[]'::jsonb), i.vat_rows) as rows
		from invoices i
		cross join lateral (select count(distinct coalesce(l->>'vat_treatment','')) as treatments,
			coalesce(max(l->>'vat_treatment'),'') as treatment
			from jsonb_array_elements(i.lines) l where (l->>'vat_rate')::numeric = 0) z
		where i.account_id = ? and `+liveInvoice+` and i.document_type in (?, ?, ?)
		and i.status <> ? and (coalesce(i.taxable_fulfillment_due, i.issued_on) between ? and ?
			or (? and i.vat_adjustment_notified_on between ? and ?))`,
		models.DocumentTypeCorrection, currency.CZK.String(), accountID, models.DocumentTypeInvoice, models.DocumentTypeCorrection, models.DocumentTypeTaxDocument, models.InvoiceCancelled, from, to, includeRecap, from, to)
	if err != nil {
		return nil, nil, err
	}
	expenses, err := db.Select[vatInvoiceRow](ctx, `select e.id, e.vat_payer, coalesce(nullif(e.original_number, ''), e.number, '') as number,
		e.vat_rc_breakdown as code_bases, false as vat_domestic_rc, e.vat_special_service, 0 as vat_supply_count,
		filing.on_date::text as filing_date, '' as zero_treatment,false as mixed_zero_treatment,
		coalesce(e.taxable_fulfillment_due, e.issued_on)::text as date, coalesce(e.supplier->>'name', '') as party_name,
		coalesce(e.supplier->>'vat_no', '') as party_vat_no, coalesce(e.supplier->>'country', '') as party_country,
		e.transferred_tax_liability as reverse_charge, e.reverse_charge_code, e.vat_deduction_percent, e.vat_car_limit,e.vat_car_used_on is not null as car_use_dated, e.vat_coefficient,
		e.vat_rows as rows
		from expenses e
		cross join lateral (select case
			when not e.transferred_tax_liability and e.vat_total_local > 0 and coalesce(e.supplier->>'country','') in ('','CZ')
			then greatest(coalesce(e.taxable_fulfillment_due, e.issued_on), e.received_on)
			else coalesce(e.taxable_fulfillment_due, e.issued_on)
		end as on_date) filing
		where e.account_id = ? and `+liveExpense+`
		and filing.on_date between ? and ? and (e.vat_payer or e.transferred_tax_liability)`, accountID, from, to)
	if err != nil {
		return nil, nil, err
	}
	docs := make([]country.VATDocument, 0, len(invoices)+len(expenses))
	var recap []country.VATDocument
	if includeRecap {
		recap = make([]country.VATDocument, 0, cap(docs))
	}
	decoder := vatRowDecoder{rates: make(map[json.Number]num.Percentage)}
	for kind, list := range map[country.Kind][]vatInvoiceRow{country.Issued: invoices, country.Received: expenses} {
		for _, r := range list {
			d, err := decoder.document(r, kind)
			if err != nil {
				return nil, nil, err
			}
			if d.FilingDate >= from && d.FilingDate <= to {
				docs = append(docs, d)
			}
			if includeRecap {
				if d.AdjustmentNotifiedOn != "" {
					d.FilingDate = d.AdjustmentNotifiedOn
				}
				if d.FilingDate >= from && d.FilingDate <= to {
					recap = append(recap, d)
				}
			}
		}
	}
	sortVATDocuments(docs)
	sortVATDocuments(recap)
	return docs, recap, nil
}

func sortVATDocuments(docs []country.VATDocument) {
	sort.SliceStable(docs, func(i, j int) bool {
		if docs[i].FilingDate != docs[j].FilingDate {
			return docs[i].FilingDate < docs[j].FilingDate
		}
		if docs[i].Number != docs[j].Number {
			return docs[i].Number < docs[j].Number
		}
		return docs[i].Kind < docs[j].Kind
	})
}

type vatRowDecoder struct {
	amounts []vatAmountRow
	rates   map[json.Number]num.Percentage
}

func (decoder *vatRowDecoder) document(r vatInvoiceRow, kind country.Kind) (country.VATDocument, error) {
	clear(decoder.amounts)
	if err := json.Unmarshal(r.Rows, &decoder.amounts); err != nil {
		return country.VATDocument{}, fmt.Errorf("vat rows of %s %d: %w", kind, r.ID, err)
	}
	d := country.VATDocument{
		Correction: r.Correction, AdjustmentNotifiedOn: r.AdjustmentNotifiedOn,
		DomesticRC: r.DomesticRC, SpecialService: r.SpecialService, SupplyCount: r.SupplyCount,
		FilingDate: r.FilingDate, MixedZeroTreatment: r.MixedZeroTreatment, ZeroTreatment: r.ZeroTreatment, VATPayer: r.VATPayer, VATCarLimit: r.VATCarLimit, CarUseDated: r.CarUseDated, VATCoefficient: r.VATCoefficient, Kind: kind, ID: int(r.ID), Number: r.Number, Date: r.Date, PartyName: r.PartyName, PartyVatNo: r.PartyVatNo,
		PartyCountry: r.PartyCountry, ReverseCharge: r.ReverseCharge, ReverseChargeCode: ValueOr(r.ReverseChargeCode, ""), DeductionPercent: r.VATDeductionPercent, Rows: make([]country.VATRow, 0, len(decoder.amounts)),
	}
	if len(r.CodeBases) > 0 {
		if err := json.Unmarshal(r.CodeBases, &d.CodeBases); err != nil {
			return country.VATDocument{}, fmt.Errorf("VAT supply breakdown of %s %d: %w", kind, r.ID, err)
		}
	}
	if kind == country.Received && !r.VATPayer {
		d.DeductionPercent = new(0)
	}
	for _, a := range decoder.amounts {
		rate, ok := decoder.rates[a.Rate]
		if !ok {
			value, err := numeric.Parse(a.Rate.String())
			if err != nil {
				return country.VATDocument{}, fmt.Errorf("vat rate of %s %d: %w", kind, r.ID, err)
			}
			rate, err = money.ToPercentage(value)
			if err != nil {
				return country.VATDocument{}, fmt.Errorf("vat rate of %s %d: %w", kind, r.ID, err)
			}
			decoder.rates[a.Rate] = rate
		}
		d.Rows = append(d.Rows, country.VATRow{Rate: rate, Base: a.Base, VAT: a.Vat})
	}
	if len(r.ZeroLines) > 0 {
		var lines []vat.ZeroLine
		if err := json.Unmarshal(r.ZeroLines, &lines); err != nil {
			return country.VATDocument{}, fmt.Errorf("zero-rate lines of %s %d: %w", kind, r.ID, err)
		}
		d = vat.AllocateZeroLines(d, lines)
	}
	return d, nil
}

func eligibleVATDocuments(filings country.VATFilings, all []country.VATDocument) ([]country.VATDocument, []country.VATDocument) {
	omitted := []country.VATDocument{}
	all = slices.DeleteFunc(all, func(d country.VATDocument) bool {
		if !slices.ContainsFunc(filings.VATFilingIssues(d), func(i country.VATIssue) bool { return i.Omitted }) {
			return false
		}
		omitted = append(omitted, d)
		return true
	})
	return all, omitted
}

func VatYearOf(ctx context.Context, accountID int64, year int) (VatYear, error) {
	filings, company, err := vatFilings(ctx, accountID)
	if err != nil {
		return VatYear{}, err
	}
	all, recap, err := vatFilingDocuments(ctx, accountID, fmt.Sprintf("%d-01-01", year), fmt.Sprintf("%d-12-31", year), true)
	if err != nil {
		return VatYear{}, err
	}
	filer, err := filerOf(ctx, accountID, company)
	if err != nil {
		return VatYear{}, err
	}
	out := VatYear{
		Year: year, VatMode: company.VatMode, HasVatNo: filings.ValidVATFilingID(ValueOr(company.VatNo, "")),
		Periods: []VatPeriodSummary{},
	}
	visible := map[country.Kind]bool{
		country.Issued:   models.Can(ctx, models.ViewSection(models.SectionInvoices)),
		country.Received: models.Can(ctx, models.ViewSection(models.SectionExpenses)),
	}
	all, omitted := eligibleVATDocuments(filings, all)
	recap, _ = eligibleVATDocuments(filings, recap)
	adjustments, err := vatAdjustmentsOf(ctx, accountID, year)
	if err != nil {
		return VatYear{}, err
	}
	today := models.Today(ctx).String()
	for q := 1; q <= quarters; q++ {
		codes := []string{}
		for i := range 3 {
			codes = append(codes, strconv.Itoa(q*3-2+i)+"m")
		}
		for _, code := range append(codes, strconv.Itoa(q)+"q") {
			p, err := ParseVatPeriod(year, code)
			if err != nil {
				return VatYear{}, err
			}
			opts := p.filingOptions(all, company, filer)
			recapOpts := p.filingOptions(recap, company, filer)
			opts.RecapDocuments = recapOpts.Documents
			adjustments.apply(p, &opts.VATFilingsInput)
			summary := vatSummary(filings, p, opts.VATFilingsInput, p.documents(omitted), visible)
			summary.GroupQuarter = q
			summary.CanSupplement = year == 2026 && company.VatPayer() && !opts.IdentifiedPerson && p.From <= today
			summary.CanSettle = company.VatPayer() && !opts.IdentifiedPerson && p.yearEnd() && p.From <= today
			summary.CanRecordRefunds = company.VatPayer() && !opts.IdentifiedPerson && p.Month != nil && p.From <= today
			summary.Restrictions = filings.VATFilingRestrictions(opts)
			if reason := filings.VATFilingRestrictions(recapOpts)[country.FormRecapitulative]; reason != "" {
				summary.Restrictions[country.FormRecapitulative] = reason
			} else {
				delete(summary.Restrictions, country.FormRecapitulative)
			}
			out.Periods = append(out.Periods, summary)
		}
	}
	return out, nil
}

func identifiedPerson(company models.Company) bool {
	return company.VatMode == models.VatModeIdentifiedPerson
}

func filingInput(docs []country.VATDocument, identified bool) country.VATFilingsInput {
	if len(docs) > 0 {
		identified = !slices.ContainsFunc(docs, func(d country.VATDocument) bool { return d.VATPayer })
	}
	return country.VATFilingsInput{Documents: docs, IdentifiedPerson: identified}
}

func (p VatPeriod) documents(sorted []country.VATDocument) []country.VATDocument {
	from := sort.Search(len(sorted), func(i int) bool { return sorted[i].FilingDate >= p.From })
	to := sort.Search(len(sorted), func(i int) bool { return sorted[i].FilingDate > p.To })
	return sorted[from:to]
}

func (p VatPeriod) filingOptions(sorted []country.VATDocument, company models.Company, filer country.Filer) country.VATFormOptions {
	opts := country.VATFormOptions{VATFilingsInput: filingInput(p.documents(sorted), identifiedPerson(company)), Period: country.Period{Year: p.Year}, Filer: filer}
	if p.Quarter != nil {
		opts.Period.Quarter = *p.Quarter
		opts.EarlierDocuments = sorted[:sort.Search(len(sorted), func(i int) bool { return sorted[i].FilingDate >= p.From })]
	} else {
		opts.Period.Month = *p.Month
	}
	return opts
}

func vatPeriodIssues(filings country.VATFilings, docs []country.VATDocument, visible map[country.Kind]bool) []VatPeriodIssue {
	out := []VatPeriodIssue{}
	index := map[string]int{}
	for _, d := range docs {
		for _, issue := range filings.VATFilingIssues(d) {
			i, ok := index[issue.Code]
			if !ok {
				i = len(out)
				index[issue.Code] = i
				out = append(out, VatPeriodIssue{Code: issue.Code, Omitted: issue.Omitted, Documents: []VatDocumentRef{}})
			}
			out[i].Count++
			if visible[d.Kind] {
				out[i].Documents = append(out[i].Documents, VatDocumentRef{ID: d.ID, Kind: d.Kind, Number: d.Number})
			}
		}
	}
	return out
}

func vatSummary(filings country.VATFilings, p VatPeriod, input country.VATFilingsInput, omitted []country.VATDocument, visible map[country.Kind]bool) VatPeriodSummary {
	docs := input.Documents
	f := filings.SummarizeVATFilings(input)
	return VatPeriodSummary{
		RecapReviews:         f.RecapReviews,
		ReviewAdjustmentOnly: f.AdjustmentOnly,
		ReviewEmptyReturn:    !f.HasRoundedReturnData && (len(docs)+len(omitted) > 0 || !input.TravellerRefunds.IsZero()), ReviewNegativeTie: f.NegativeHalfTie,
		Supplement: input.Supplement, Settlement: input.Settlement, SettlementChange: fromMoney(f.SettlementChange), TravellerRefunds: fromMoney(input.TravellerRefunds), RefundLine: fromMoney(f.TravellerRefunds),
		VatPeriod: p, Code: p.Code(), Documents: len(docs), ExcludedCount: len(omitted),
		Issues:    vatPeriodIssues(filings, slices.Concat(omitted, docs), visible),
		OutputVat: fromMoney(f.OutputVAT), Deduction: fromMoney(f.Deduction), Result: fromMoney(f.Result),
		EuServices: fromMoney(f.EUServices), OwnTax: fromMoney(f.OwnTax), ExcessDeduction: fromMoney(f.ExcessDeduction),
		HasRecapitulative: slices.Contains(f.Forms, country.FormRecapitulative),
	}
}

func VatFilingProfileOf(ctx context.Context, accountID int64) (VatFilingProfileView, error) {
	filings, _, err := vatFilings(ctx, accountID)
	if err != nil {
		return VatFilingProfileView{}, err
	}
	account, err := model.Find[models.Account](ctx, accountID)
	if err != nil {
		return VatFilingProfileView{}, err
	}
	defaults := filings.VATFilingProfileDefaults(account.Name)
	p, err := model.Query[models.VatFilingProfile]().WhereEq("account_id", accountID).First(ctx)
	if db.IsNotFound(err) {
		p, err = models.VatFilingProfile{AccountID: accountID, ReverseChargeCode: defaults.ReverseChargeCode}, nil
	}
	if err != nil {
		return VatFilingProfileView{}, err
	}
	view := VatFilingProfileView{VatFilingProfile: p, EffectiveTaxpayerType: models.TaxpayerNaturalPerson}
	switch {
	case p.TaxpayerType != nil:
		view.EffectiveTaxpayerType = *p.TaxpayerType
	case defaults.LegalPerson:
		view.EffectiveTaxpayerType = models.TaxpayerLegalPerson
	}
	return view, nil
}

func SaveVatFilingProfile(ctx context.Context, accountID int64, f VatFilingProfileForm) error {
	filings, _, err := vatFilings(ctx, accountID)
	if err != nil {
		return err
	}
	code := filings.VATFilingProfileDefaults("").ReverseChargeCode
	if f.ReverseChargeCode != nil {
		code = *f.ReverseChargeCode
	}
	now := date.Now(ctx)
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Table("vat_filing_profiles").Upsert(ctx, []db.Values{{
			"account_id": accountID, "taxpayer_type": f.TaxpayerType, "tax_office": f.TaxOffice, "tax_office_branch": f.TaxOfficeBranch,
			"activity_code": f.ActivityCode, "reverse_charge_code": code, "created_at": now, "updated_at": now,
		}}, []string{"account_id"}, []string{"taxpayer_type", "tax_office", "tax_office_branch", "activity_code", "reverse_charge_code", "updated_at"})
		if err != nil {
			return err
		}
		return announceChange(ctx, accountID)
	})
}

func filerOf(ctx context.Context, accountID int64, company models.Company) (country.Filer, error) {
	profile, err := VatFilingProfileOf(ctx, accountID)
	if err != nil {
		return country.Filer{}, err
	}
	account, err := model.Find[models.Account](ctx, accountID)
	if err != nil {
		return country.Filer{}, err
	}
	return country.Filer{
		LegalPerson: profile.EffectiveTaxpayerType == models.TaxpayerLegalPerson,
		Name:        account.Name, FullName: ValueOr(company.FullName, ""), VatNo: ValueOr(company.VatNo, ""), Street: ValueOr(company.Street, ""), City: ValueOr(company.City, ""),
		Zip: ValueOr(company.Zip, ""), Email: ValueOr(company.Email, ""), Phone: ValueOr(company.Phone, ""), TaxOffice: ValueOr(profile.TaxOffice, ""),
		TaxOfficeBranch: ValueOr(profile.TaxOfficeBranch, ""), ActivityCode: ValueOr(profile.ActivityCode, ""),
		ReverseChargeCode: profile.ReverseChargeCode,
	}, nil
}

type VatFile struct {
	Name        string
	ContentType string
	Data        []byte
}

func VatFileOf(ctx context.Context, accountID int64, year int, code string, kind models.VatFileKind, quarterlyConfirmed bool) (VatFile, error) {
	period, err := ParseVatPeriod(year, code)
	if err != nil {
		return VatFile{}, err
	}
	filings, company, err := vatFilings(ctx, accountID)
	if err != nil {
		return VatFile{}, err
	}
	if period.Quarter != nil && kind != models.VatFileOverview && !quarterlyConfirmed {
		return VatFile{}, apierr.New(http.StatusUnprocessableEntity, "VAT_QUARTER_UNCONFIRMED", "Confirm that the quarterly VAT period applies to this company for the selected quarter.")
	}
	from := period.From
	if kind == models.VatFileRecapitulative && period.Quarter != nil {
		from = fmt.Sprintf("%d-01-01", year)
	}
	docs, recap, err := vatFilingDocuments(ctx, accountID, from, period.To, kind == models.VatFileRecapitulative)
	if kind == models.VatFileRecapitulative {
		docs = recap
	}
	if err != nil {
		return VatFile{}, err
	}
	var adjustments vatAdjustments
	if kind == models.VatFileOverview || kind == models.VatFileReturn {
		adjustments, err = vatAdjustmentsOf(ctx, accountID, year)
		if err != nil {
			return VatFile{}, err
		}
	}
	if kind == models.VatFileOverview {
		if vat.MixedZeroTreatments(docs) {
			return VatFile{}, errMixedZeroTreatments
		}
		if vat.ConflictingCoefficients(docs) {
			return VatFile{}, errMixedCoefficients
		}
		input := filingInput(docs, identifiedPerson(company))
		adjustments.apply(period, &input)
		data, err := vatOverviewSheet(filings.VATFilingOverview(input))
		return VatFile{Name: "DPH-prehled-" + period.suffix() + ".xlsx", ContentType: spreadsheet.XLSXType, Data: data}, err
	}
	filer, err := filerOf(ctx, accountID, company)
	if err != nil {
		return VatFile{}, err
	}
	docs, _ = eligibleVATDocuments(filings, docs)
	opts := period.filingOptions(docs, company, filer)
	adjustments.apply(period, &opts.VATFilingsInput)
	opts.Form = country.Form(kind)
	opts.FiledOn = models.Today(ctx).String()
	file, err := filings.WriteVATFiling(opts)
	if err != nil {
		var input *country.InputError
		if errors.As(err, &input) {
			if input.Location == "filing" || input.Location == "filing.amount" {
				return VatFile{}, apierr.New(http.StatusUnprocessableEntity, "VAT_FILING_UNAVAILABLE", input.Message)
			}
			return VatFile{}, apierr.New(http.StatusUnprocessableEntity, "VAT_FILING_PROFILE_INVALID", input.Message)
		}
		return VatFile{}, err
	}
	return VatFile{Name: vatFileNames[kind] + "-" + period.suffix() + ".xml", ContentType: file.ContentType, Data: file.Data}, nil
}

func commissionedCars(ctx context.Context, accountID int64, year int) ([]country.VATDocument, error) {
	rows, err := db.Select[vatInvoiceRow](ctx, `select e.id,e.vat_payer,e.vat_car_limit,e.vat_car_used_on::text as filing_date,
 coalesce(e.taxable_fulfillment_due,e.issued_on)::text as date,
 e.vat_deduction_percent,e.vat_coefficient,e.vat_rows as rows
 from expenses e where e.account_id = ? and `+liveExpense+`
 and e.vat_payer and e.vat_car_limit and e.vat_car_used_on between ? and ?
 order by e.vat_car_used_on,e.id`, accountID, fmt.Sprintf("%d-01-01", year), fmt.Sprintf("%d-12-31", year))
	if err != nil {
		return nil, err
	}
	cars := make([]country.VATDocument, 0, len(rows))
	decoder := vatRowDecoder{rates: make(map[json.Number]num.Percentage)}
	for _, row := range rows {
		car, err := decoder.document(row, country.Received)
		if err != nil {
			return nil, err
		}
		cars = append(cars, car)
	}
	return cars, nil
}
