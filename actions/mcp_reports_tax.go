package actions

import (
	"context"
	"strconv"

	"app/models"
	"app/support/tax/countries/cz/vat"
	"app/support/tax/country"
)

type MCPVATThreshold struct {
	Adjustment      string `json:"adjustment,omitempty"`
	Confirmed       string `json:"confirmed"`
	Provisional     string `json:"provisional"`
	Unreviewed      string `json:"unreviewed"`
	UnreviewedCount int    `json:"unreviewed_count"`
	Year            int    `json:"year"`
	Currency        string `json:"currency"`
	Amount          string `json:"amount"`
	Exceeded        bool   `json:"exceeded"`
	Limit           string `json:"limit"`
	HardLimit       string `json:"hard_limit"`
	Share           string `json:"share"`
}

func MCPVATThresholdOf(ctx context.Context, accountID int64, q MCPReportYear) (MCPVATThreshold, error) {
	if !q.valid() {
		return MCPVATThreshold{}, ErrYearNotFound
	}
	if !CurrentCapabilities(ctx).VATThreshold {
		return MCPVATThreshold{}, ErrCountryUnsupported
	}
	company, err := CompanyOf(ctx, accountID)
	if err != nil {
		return MCPVATThreshold{}, err
	}
	r, err := turnoverOf(ctx, accountID, company, q.Year)
	if err != nil {
		return MCPVATThreshold{}, err
	}
	var adjustment string
	if r.Adjustment != nil {
		adjustment = r.Adjustment.Amount.String()
	}
	return MCPVATThreshold{Adjustment: adjustment,
		Confirmed: r.Confirmed.String(), Provisional: r.Provisional.String(), Unreviewed: r.Unreviewed.String(), UnreviewedCount: r.UnreviewedCount,
		Year: q.Year, Currency: string(reportCurrency(ctx)), Amount: r.Amount.String(), Exceeded: r.Exceeded,
		Limit: r.Limit.String(), HardLimit: r.HardLimit.String(), Share: r.Share.String(),
	}, nil
}

type MCPVATSummary struct {
	RecapReviews     []country.VATRecapReview `json:"recap_reviews"`
	SettlementChange string                   `json:"settlement_change"`
	TravellerRefunds string                   `json:"traveller_refunds"`
	From             string                   `json:"from"`
	To               string                   `json:"to"`
	Currency         string                   `json:"currency"`
	Documents        int                      `json:"documents"`
	ExcludedCount    int                      `json:"excluded_count"`
	Issues           []VatPeriodIssue         `json:"issues"`
	OutputVAT        string                   `json:"output_vat"`
	Deduction        string                   `json:"deduction"`
	Result           string                   `json:"result"`
	OwnTax           string                   `json:"own_tax"`
	ExcessDeduction  string                   `json:"excess_deduction"`
}

func MCPVATSummaryOf(ctx context.Context, accountID int64, q MCPReportPeriod) (MCPVATSummary, error) {
	period, no, err := q.period()
	if err != nil {
		return MCPVATSummary{}, err
	}
	if period == models.PeriodYears {
		return MCPVATSummary{}, errVatPeriodInvalid
	}
	suffix := "m"
	if period == models.PeriodQuarters {
		suffix = "q"
	}
	p, err := ParseVatPeriod(q.Year, strconv.Itoa(no)+suffix)
	if err != nil {
		return MCPVATSummary{}, err
	}
	filings, company, err := vatFilings(ctx, accountID)
	if err != nil {
		return MCPVATSummary{}, err
	}
	all, recap, err := vatFilingDocuments(ctx, accountID, p.From, p.To, true)
	if err != nil {
		return MCPVATSummary{}, err
	}
	docs, omitted := eligibleVATDocuments(filings, all)
	if vat.MixedZeroTreatments(docs) {
		return MCPVATSummary{}, errMixedZeroTreatments
	}
	if vat.ConflictingCoefficients(docs) {
		return MCPVATSummary{}, errMixedCoefficients
	}
	adjustments, err := vatAdjustmentsOf(ctx, accountID, q.Year)
	if err != nil {
		return MCPVATSummary{}, err
	}
	input := filingInput(docs, identifiedPerson(company))
	input.RecapDocuments, _ = eligibleVATDocuments(filings, recap)
	adjustments.apply(p, &input)
	r := vatSummary(filings, p, input, omitted, nil)
	return MCPVATSummary{
		RecapReviews: r.RecapReviews, From: p.From, To: p.To, Currency: string(reportCurrency(ctx)), Documents: r.Documents, ExcludedCount: r.ExcludedCount, Issues: r.Issues,
		SettlementChange: r.SettlementChange.String(), TravellerRefunds: r.RefundLine.String(), OutputVAT: r.OutputVat.String(), Deduction: r.Deduction.String(), Result: r.Result.String(), OwnTax: r.OwnTax.String(), ExcessDeduction: r.ExcessDeduction.String(),
	}, nil
}

type MCPTaxAmount struct {
	Kind    models.TaxKind `json:"kind"`
	Due     string         `json:"due"`
	Paid    string         `json:"paid"`
	Balance string         `json:"balance"`
}

type MCPIncomeTaxEstimate struct {
	Year           int                   `json:"year"`
	Currency       string                `json:"currency"`
	AccountingType models.AccountingType `json:"accounting_type"`
	Income         string                `json:"income"`
	Expenses       string                `json:"expenses"`
	Profit         string                `json:"profit"`
	Rows           []MCPTaxAmount        `json:"rows"`
}

func MCPIncomeTaxEstimateOf(ctx context.Context, accountID int64, q MCPReportYear) (MCPIncomeTaxEstimate, error) {
	if !q.valid() {
		return MCPIncomeTaxEstimate{}, ErrYearNotFound
	}
	r, err := TaxEstimateOf(ctx, accountID, q.Year)
	if err != nil {
		return MCPIncomeTaxEstimate{}, err
	}
	out := MCPIncomeTaxEstimate{
		Year: r.Year, Currency: string(reportCurrency(ctx)), AccountingType: r.AccountingType,
		Income: r.Income.String(), Expenses: r.Expenses.String(), Profit: r.Profit.String(), Rows: make([]MCPTaxAmount, len(r.Rows)),
	}
	for i, row := range r.Rows {
		out.Rows[i] = MCPTaxAmount{Kind: row.Kind, Due: row.Due.String(), Paid: row.Paid.String(), Balance: row.Balance.String()}
	}
	return out, nil
}
