package vat

import (
	"sort"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

type RecapRow struct {
	Country string
	VatID   string
	Code    SupplyCode
	Value   int64
	Count   int
}

func recapBase(d Document) decimal.Money {
	if d.ReverseCharge {
		return totalBase(d)
	}
	return classifiedBase(d)
}

func ComputeRecapitulative(docs []Document) []RecapRow {
	rows, _ := RecapitulativeWithReviews(docs)
	return rows
}

func RecapitulativeWithReviews(docs []Document) ([]RecapRow, []country.VATRecapReview) {
	type acc struct {
		credit  bool
		missing bool
		row     RecapRow
		value   decimal.Money
	}
	type group struct {
		country, number string
		code            SupplyCode
	}
	rows := map[group]*acc{}
	for _, d := range docs {
		if !euSale(d) {
			continue
		}
		country, number := splitVatNo(d)
		key := group{country, number, euSupplyCode(d)}
		a, ok := rows[key]
		if !ok {
			a = &acc{row: RecapRow{Country: country, VatID: number, Code: key.code}, value: decimal.ZeroMoney()}
			rows[key] = a
		}
		base := recapBase(d)
		a.credit = a.credit || base.IsNegative()
		if key.code == SupplyGoods && (d.Correction || base.IsNegative()) && d.AdjustmentNotifiedOn == "" {
			a.missing = true
		}
		a.value = a.value.Plus(base)
		a.row.Count += max(1, d.SupplyCount)
	}
	ordered := make([]*acc, 0, len(rows))
	for _, a := range rows {
		a.row.Value = decimal.Ceil(a.value.Amount).Value()
		ordered = append(ordered, a)
	}
	sort.Slice(ordered, func(i, j int) bool {
		a, b := ordered[i].row, ordered[j].row
		if a.Country != b.Country {
			return a.Country < b.Country
		}
		if a.VatID != b.VatID {
			return a.VatID < b.VatID
		}
		return a.Code < b.Code
	})
	out := make([]RecapRow, len(ordered))
	var reviews []country.VATRecapReview
	for i, a := range ordered {
		r := a.row
		out[i] = r
		if a.missing || a.credit || r.Value == 0 {
			reviews = append(reviews, country.VATRecapReview{MissingNotification: a.missing, Row: i + 1, Code: string(r.Code), Count: r.Count, Value: r.Value})
		}
	}
	return out, reviews
}
