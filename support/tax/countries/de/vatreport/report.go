package vatreport

import (
	"cmp"
	"slices"
	"time"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
	"app/support/tax/countries/de"
	"app/support/tax/decimal"
)

const Year = 2026

type Status string

const (
	Normal     Status = "normal"
	Warning    Status = "warning"
	Exceeded   Status = "exceeded"
	Ineligible Status = "ineligible"
)

type Turnover struct {
	Share      string `json:"share"`
	Previous   string `json:"previous"`
	Current    string `json:"current"`
	Limit      string `json:"limit"`
	Status     Status `json:"status"`
	CrossingID int64  `json:"crossing_id"`
}

type Box string

const (
	Standard           Box = "81"
	Reduced            Box = "86"
	Goods              Box = "41"
	Export             Box = "43"
	Service            Box = "21"
	Foreign            Box = "45"
	DomesticRC         Box = "60"
	Input              Box = "66"
	Acquisition        Box = "89"
	ReducedAcquisition Box = "93"
	InputAcquisition   Box = "61"
	ReceivedService    Box = "46"
	ReceivedServiceTax Box = "47"
	InputService       Box = "67"
	Review             Box = ""
)

type Line struct {
	TaxBox Box    `json:"tax_box,omitempty"`
	Box    Box    `json:"box"`
	Base   string `json:"base"`
	Tax    string `json:"tax"`
}

func line(box Box, base string, tax num.Amount) Line {
	row := Line{Box: box, Base: base, Tax: euros(tax)}
	if box == ReceivedService {
		row.TaxBox = ReceivedServiceTax
	}
	return row
}

type SourceKind string

const (
	Invoice SourceKind = "invoice"
	Expense SourceKind = "expense"
)

type Source struct {
	Line
	ID        int64      `json:"id"`
	Kind      SourceKind `json:"kind"`
	Number    string     `json:"number"`
	Date      string     `json:"date"`
	VATID     string     `json:"vat_id"`
	Position  int        `json:"line"`
	Positions []int      `json:"lines,omitempty"`
}

func (s Source) withLines(lines []models.DocumentLine, rate *numeric.Decimal) Source {
	s.Position, s.Positions = 0, nil
	for idx, l := range lines {
		if l.OutsideVAT || rate != nil && !l.VatRate.Equal(*rate) {
			continue
		}
		s.Positions = append(s.Positions, idx+1)
	}
	if len(s.Positions) == 1 {
		s.Position, s.Positions = s.Positions[0], nil
	}
	return s
}

type StatementKind string

const (
	Delivery   StatementKind = "L"
	B2BService StatementKind = "S"
)

type Statement struct {
	VATID string        `json:"vat_id"`
	Kind  StatementKind `json:"kind"`
	Base  string        `json:"base"`
}

type Issue string

const (
	ReviewStatus   Issue = "review_status"
	ReviewRate     Issue = "review_rate"
	ReviewSupply   Issue = "review_supply"
	ReviewPurchase Issue = "review_purchase"
	ReviewPeriod   Issue = "review_period"
	ReviewVATID    Issue = "review_vat_id"
	ReviewReceipts Issue = "review_receipts"
)

type Report struct {
	Lines    []Line      `json:"lines"`
	ZM       []Statement `json:"zm"`
	Sources  []Source    `json:"sources"`
	Turnover Turnover    `json:"turnover"`
	Issues   []Issue     `json:"issues"`
	Balance  string      `json:"balance"`
}

type Period struct {
	AsOf                                      date.Date
	Year, Month, Months                       int
	Cash, StartYear, Worksheet, SmallBusiness bool
}

func (p Period) Valid() bool {
	return p.Year == Year && p.Month >= 1 && p.Month <= 12 && (p.Months == 1 || p.Months == 3 && (p.Month-1)%3 == 0)
}

func (p Period) contains(d date.Date) bool {
	return d.Year == p.Year && int(d.Month) >= p.Month && int(d.Month) < p.Month+p.Months
}

type Receipt struct {
	InvoiceID int64
	PaidOn    date.Date
	Amount    num.Amount
}

type totals struct{ base, tax num.Amount }

type aggregate struct {
	Report
	period     Period
	boxes      map[Box]totals
	statements map[Statement]num.Amount
	receipts   []Receipt
}

func New(p Period) *aggregate {
	return &aggregate{period: p, Report: Report{Lines: []Line{}, ZM: []Statement{}, Sources: []Source{}, Issues: []Issue{}, Balance: "0.00"}, boxes: map[Box]totals{}, statements: map[Statement]num.Amount{}}
}

func (a *aggregate) Finish() Report {
	if !a.period.Worksheet {
		a.Turnover = Threshold(a.period.Year, a.period.StartYear, a.receipts)
	} else {
		a.finish()
	}
	return a.Report
}

func Threshold(year int, start bool, payments []Receipt) Turnover {
	previous, current := decimal.Zero(), decimal.Zero()
	limit := decimal.Int(100000)
	if start {
		limit = decimal.Int(25000)
	}
	var crossing int64
	sorted := slices.Clone(payments)
	slices.SortStableFunc(sorted, func(a, b Receipt) int {
		return cmp.Or(cmp.Compare(a.PaidOn.String(), b.PaidOn.String()), cmp.Compare(a.InvoiceID, b.InvoiceID))
	})
	for _, p := range sorted {
		switch p.PaidOn.Year {
		case year - 1:
			previous = decimal.Add(previous, p.Amount)
		case year:
			current = decimal.Add(current, p.Amount)
			if crossing == 0 && current.Compare(limit) > 0 {
				crossing = p.InvoiceID
			}
		}
	}
	status := Normal
	switch {
	case previous.Compare(decimal.Int(25000)) > 0:
		status = Ineligible
	case crossing != 0:
		status = Exceeded
	case current.Compare(percent(limit, 90)) >= 0:
		status = Warning
	}
	share := decimal.Proportion(decimal.Share{Amount: decimal.Int(100), Part: decimal.Min(limit, decimal.Max(current, decimal.Zero())), Total: limit})
	return Turnover{euros(share), euros(previous), euros(current), euros(limit), status, crossing}
}

func euros(n num.Amount) string { return n.Rescale(2).String() }

func percent(n num.Amount, p int) num.Amount {
	return decimal.Proportion(decimal.Share{Amount: n, Part: decimal.Int(p), Total: decimal.Int(100)})
}

func whole(n num.Amount) num.Amount { return num.MakeAmount(n.Rescale(2).Value()/100, 0) }

func (a *aggregate) issue(code Issue) {
	if !slices.Contains(a.Issues, code) {
		a.Issues = append(a.Issues, code)
	}
}

func (a *aggregate) add(s Source, on date.Date, box Box, base, tax num.Amount) {
	if !a.period.contains(on) || !a.period.Worksheet {
		return
	}
	s.Date = on.String()
	s.Line = line(box, euros(base), tax)
	a.Sources = append(a.Sources, s)
	if box == Review {
		return
	}
	t := a.boxes[box]
	a.boxes[box] = totals{decimal.Add(t.base, base), decimal.Add(t.tax, tax)}
	if box == Goods || box == Service {
		kind := Delivery
		if box == Service {
			kind = B2BService
		}
		key := Statement{VATID: s.VATID, Kind: kind}
		a.statements[key] = decimal.Add(a.statements[key], base)
	}
}

func (a *aggregate) finish() {
	balance := decimal.Zero()
	for _, box := range []Box{Standard, Reduced, Goods, Export, DomesticRC, Service, Foreign, Acquisition, ReducedAcquisition, ReceivedService, Input, InputAcquisition, InputService} {
		v, ok := a.boxes[box]
		if !ok {
			continue
		}
		base, tax := whole(v.base), v.tax
		switch box {
		case Standard, Acquisition:
			tax = percent(base, 19)
		case Reduced, ReducedAcquisition:
			tax = percent(base, 7)
		}
		if box == Input || box == InputAcquisition || box == InputService {
			balance = decimal.Sub(balance, tax)
		} else {
			balance = decimal.Add(balance, tax)
		}
		a.Lines = append(a.Lines, line(box, base.String(), tax))
	}
	a.Balance = euros(balance)
	for row, base := range a.statements {
		row.Base = whole(base).String()
		a.ZM = append(a.ZM, row)
	}
	slices.SortFunc(a.ZM, func(x, y Statement) int { return cmp.Or(cmp.Compare(x.VATID, y.VATID), cmp.Compare(x.Kind, y.Kind)) })
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func supplyDate(issued date.Date, d *date.Date) date.Date {
	if d != nil {
		return *d
	}
	return issued
}

func (a *aggregate) AddPurchase(e models.Expense, payments []Receipt) {
	on := supplyDate(e.IssuedOn, e.TaxableFulfillmentDue)
	if e.EUPurchase == models.EUGoods {
		on = goodsDate(on, e.IssuedOn)
		payments = nil
	} else if !e.TransferredTaxLiability && e.ReceivedOn != nil && on.Before(*e.ReceivedOn) {
		on = *e.ReceivedOn
	}
	if !a.period.contains(on) && !(e.EUPurchase == models.EUService && slices.ContainsFunc(payments, func(p Receipt) bool { return p.PaidOn.Before(on) && a.period.contains(p.PaidOn) })) {
		return
	}
	if a.period.SmallBusiness && e.VatPayer {
		a.issue(ReviewStatus)
	}
	if a.period.SmallBusiness && !e.TransferredTaxLiability {
		return
	}
	s := Source{ID: e.ID, Kind: Expense, Number: str(e.Number)}.withLines(e.Lines.V, nil)
	tax := money.MustAmount(e.VatTotalLocal)
	share := 100
	if e.VATDeductionPercent != nil {
		share = *e.VATDeductionPercent
	}
	if e.TransferredTaxLiability && e.EUPurchase != models.EUUnclassified && len(e.VatRows.V) > 0 {
		if !e.VatPayer || a.period.SmallBusiness {
			share = 0
		}
		if e.VATDeductionPercent == nil && e.VatPayer && !a.period.SmallBusiness {
			a.issue(ReviewPurchase)
		}
		input := InputAcquisition
		if e.EUPurchase == models.EUService {
			input = InputService
		}
		deductible := decimal.Zero()
		var inputOn date.Date
		for _, r := range e.VatRows.V {
			base, tax := money.MustAmount(r.BaseLocal), money.MustAmount(r.VatLocal)
			rate := money.MustAmount(r.Rate)
			box := Acquisition
			switch {
			case rate.Compare(decimal.Int(7)) == 0:
				box = ReducedAcquisition
			case rate.Compare(decimal.Int(19)) != 0:
				a.issue(ReviewPurchase)
				a.add(s, on, Review, base, tax)
				continue
			}
			if e.EUPurchase == models.EUService {
				box = ReceivedService
			}
			a.recognize(on, r, money.MustAmount(e.Total), payments, e.Currency, false, func(day date.Date, b, t num.Amount) {
				a.add(s.withLines(e.Lines.V, &r.Rate), day, box, b, t)
				inputOn = day
				deductible = decimal.Add(deductible, t)
			})
		}
		if !inputOn.IsZero() && share > 0 {
			a.add(s, inputOn, input, decimal.Zero(), percent(deductible, share))
		}
		return
	}
	if e.TransferredTaxLiability || !tax.IsZero() && (!e.VatPayer || e.Supplier != nil && str(e.Supplier.V.Country) != "" && str(e.Supplier.V.Country) != l10n.DE.String()) {
		a.issue(ReviewPurchase)
		a.add(s, on, Review, money.MustAmount(e.SubtotalLocal), tax)
		return
	}
	if tax.IsZero() {
		return
	}
	if e.ReceivedOn == nil || e.VATDeductionPercent == nil {
		a.issue(ReviewPurchase)
	}
	a.add(s, on, Input, decimal.Zero(), percent(tax, share))
}

func (a *aggregate) zero(i models.Invoice, s Source, on date.Date, base num.Amount) {
	buyer := str(i.Client.V.Country)
	day := cal.DateOf(on.In(time.UTC))
	box := Review
	if i.TransferredTaxLiability {
		switch {
		case buyer == l10n.DE.String():
			box = DomesticRC
		case de.ReverseChargeIDsRequired(day, buyer):
			box = Service
		case buyer != "":
			box = Foreign
		}
	} else {
		for pos, l := range i.Lines.V {
			if !l.VatRate.IsZero() || l.OutsideVAT {
				continue
			}
			if pos >= len(i.LineSummaries.V) {
				break
			}
			part := money.MustAmount(i.LineSummaries.V[pos].Base)
			if i.Currency != "EUR" || i.VatRowsAfterAdvances != nil {
				next := Review
				switch l.VatTreatment {
				case models.VatIntraCommunity:
					next = Goods
				case models.VatExport:
					next = Export
				}
				if next == Review || box != Review && box != next {
					box = Review
					break
				}
				box = next
				continue
			}
			s.Position = pos + 1
			switch l.VatTreatment {
			case models.VatIntraCommunity:
				a.crossBorder(i, s, on, Goods, part)
			case models.VatExport:
				a.add(s, on, Export, part, decimal.Zero())
			default:
				if a.period.contains(on) {
					a.issue(ReviewSupply)
					a.add(s, on, Review, part, decimal.Zero())
				}
			}
			base = decimal.Sub(base, part)
		}
		if base.IsZero() {
			return
		}
	}
	if i.TransferredTaxLiability {
		s = s.withLines(i.Lines.V, nil)
	} else {
		s = s.withLines(i.Lines.V, new(numeric.FromInt(0)))
	}
	a.crossBorder(i, s, on, box, base)
}

func (a *aggregate) crossBorder(i models.Invoice, s Source, on date.Date, box Box, base num.Amount) {
	if box == Goods && i.DocumentType != models.DocumentTypeCorrection {
		on = goodsDate(on, i.IssuedOn)
	}
	if !a.period.contains(on) {
		return
	}
	if box == Review {
		a.issue(ReviewSupply)
	}
	if box == Goods || box == Service {
		day := cal.DateOf(on.In(time.UTC))
		seller := str(i.Supplier.V.VatNo)
		if !de.EUIdentifiers(day, seller, str(i.Client.V.Country), s.VATID) && !(box == Goods && de.NorthernIrelandGoods(day, seller, s.VATID)) {
			a.issue(ReviewVATID)
			box = Review
		}
	}
	a.add(s, on, box, base, decimal.Zero())
}

func goodsDate(on, issued date.Date) date.Date {
	next := date.Date{Year: on.Year, Month: on.Month, Day: 1}.AddMonths(2).AddDays(-1)
	if next.Before(issued) {
		return next
	}
	if issued.Before(on) {
		return on
	}
	return issued
}
