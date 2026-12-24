package vat

type Issue string

const (
	IssueEUCreditReview            Issue = "eu_credit_review"
	IssueMixedTreatments           Issue = "mixed_zero_treatments"
	IssueMissingSupplierVATID      Issue = "missing_supplier_vat_id"
	IssueUnknownRate               Issue = "unknown_rate"
	IssueRateBeforeChange          Issue = "rate_before_change"
	IssueExemptSupply              Issue = "exempt_supply"
	IssueZeroRatedSupplyAbroad     Issue = "zero_rated_supply_abroad"
	IssueForeignPurchaseWithoutVAT Issue = "foreign_purchase_without_vat"
	IssueEUSupplyCodeMissing       Issue = "eu_supply_code_missing"
)

func (i Issue) Omits() bool {
	return i == IssueMissingSupplierVATID || i == IssueUnknownRate
}

func Omitted(d Document) bool {
	if MissingSupplierVATID(d) {
		return true
	}
	_, status := rateStatus(d)
	return status == RateUnknown
}

func Issues(d Document) []Issue {
	if MissingSupplierVATID(d) {
		return []Issue{IssueMissingSupplierVATID}
	}
	checked, status := rateStatus(d)
	if checked && status == RateUnknown {
		return []Issue{IssueUnknownRate}
	}
	var out []Issue
	if checked && status == RateBeforeChange {
		out = append(out, IssueRateBeforeChange)
	}
	place := placeOf(d)
	switch {
	case d.Kind == Issued && !d.ReverseCharge && d.MixedZeroTreatment:
		out = append(out, IssueMixedTreatments)
	case euSale(d) && euSupplyCode(d) != SupplyUnspecified && recapBase(d).IsNegative():
		out = append(out, IssueEUCreditReview)
	case d.Kind == Issued && d.ReverseCharge:
		if place == EU && euSupplyCode(d) == SupplyUnspecified {
			out = append(out, IssueEUSupplyCodeMissing)
		}
	case classifiedBase(d).IsZero() || classifiedZeroLine(d) != "":
	case d.Kind == Issued && place == Domestic:
		out = append(out, IssueExemptSupply)
	case d.Kind == Issued:
		out = append(out, IssueZeroRatedSupplyAbroad)
	case !d.ReverseCharge && place != Domestic:
		out = append(out, IssueForeignPurchaseWithoutVAT)
	}
	return out
}

func ratesReachFiling(d Document) bool {
	if d.Kind == Issued {
		return !d.ReverseCharge
	}
	return d.ReverseCharge || placeOf(d) == Domestic
}

func rateStatus(d Document) (bool, RateStatus) {
	if !ratesReachFiling(d) {
		return false, RateValid
	}
	on, worst := dateOf(d), RateValid
	for _, r := range d.Rows {
		if _, status := classifyRate(r.Rate, on); status > worst {
			worst = status
		}
	}
	return true, worst
}
