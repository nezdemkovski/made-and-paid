package statements

import (
	"crypto/sha256"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"app/support/money"
	exact "app/support/tax/decimal"
	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

var (
	errInvalid     = errors.New("invalid or incompatible statement")
	camtNamespace  = regexp.MustCompile(`^urn:iso:std:iso:20022:tech:xsd:camt\.053\.001\.[0-9]{2}$`)
	unsignedAmount = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)?$`)
	mtBalance      = regexp.MustCompile(`^([CD])([0-9]{6})([A-Z]{3})([0-9]+,[0-9]*)$`)
	mtEntry        = regexp.MustCompile(`^([0-9]{6})([0-9]{4})?(R?[CD])[A-Z]?([0-9]+,[0-9]*)([A-Z][A-Z0-9]{3})(.+)$`)
)

type Destination struct {
	Currency, IBAN string
}

type entries struct {
	lines []StatementLine
	seen  map[string]int
}

func hasBankID(id string) bool {
	id = FullReference(id)
	return id != "" && id != "NONREF" && id != "NOTPROVIDED"
}

func (e *entries) add(format, id, detail string, line StatementLine, reversal bool) {
	if reversal {
		line.Note = optional(strings.TrimSpace(fmt.Sprintf("%s\nReversal=%q", strValue(line.Note), strValue(line.PaymentReference))))
		line.PaymentReference = nil
	}
	if e.seen == nil {
		e.seen = map[string]int{}
	}
	id = strings.TrimSpace(id)
	if hasBankID(id) {
		line.ExternalID = fmt.Sprintf("%s:%x", format, sha256.Sum256([]byte(id)))
	} else {
		key := fmt.Sprintf("%s-row:%x", format, sha256.Sum256([]byte(fmt.Sprintf("%q|%s|%s|%q|%q|%q|%q", detail, line.PaidOn, money.Plain(line.Amount), FullReference(valueOfReference(line)), strValue(line.Counterparty), strValue(line.CounterpartyAccount), strValue(line.Note)))))
		e.seen[key]++
		line.ExternalID = fmt.Sprintf("%s:%d", key, e.seen[key])
	}
	e.lines = append(e.lines, line)
}

func strValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

type camtDetails struct {
	Extra    camtExtras    `xml:",any"`
	BankCode *camtBankCode `xml:"BkTxCd"`
	Return   *struct {
		Code        string   `xml:"Rsn>Cd"`
		Proprietary string   `xml:"Rsn>Prtry"`
		Information []string `xml:"AddtlInf"`
	} `xml:"RtrInf"`
	Structured []camtStructured `xml:"RmtInf>Strd"`
	Refs       camtReferences   `xml:"Refs"`
	Amounts    *camtAmounts     `xml:"AmtDtls"`
	Booked     camtAmount       `xml:"Amt"`
	Direction  camtDirection    `xml:"CdtDbtInd"`
	Messages   []string         `xml:"RmtInf>Ustrd"`
	Parties    camtParties      `xml:"RltdPties"`
}
type camtParties struct {
	Extra     camtExtras `xml:",any"`
	Debtor    camtParty  `xml:"Dbtr"`
	Creditor  camtParty  `xml:"Cdtr"`
	FromLocal *camtExtra `xml:"DbtrAcct>Id>Othr"`
	ToLocal   *camtExtra `xml:"CdtrAcct>Id>Othr"`
	From      string     `xml:"DbtrAcct>Id>IBAN"`
	To        string     `xml:"CdtrAcct>Id>IBAN"`
}
type camtParty struct {
	Name  string     `xml:"Nm"`
	Extra camtExtras `xml:",any"`
	Party struct {
		Name  string     `xml:"Nm"`
		Extra camtExtras `xml:",any"`
	} `xml:"Pty"`
}
type camtDirection string

const (
	camtCredit camtDirection = "CRDT"
	camtDebit  camtDirection = "DBIT"
)

type camtAmount struct {
	Value    string `xml:",chardata"`
	Currency string `xml:"Ccy,attr"`
}

type camtAmounts struct {
	Items []struct {
		XMLName xml.Name
		Amount  camtAmount `xml:"Amt"`
		Type    string     `xml:"Tp"`
	} `xml:",any"`
}

type camtEntry struct {
	Extra          camtExtras    `xml:",any"`
	BankCode       *camtBankCode `xml:"BkTxCd"`
	EntryReference string        `xml:"NtryRef"`
	Aggregate      *camtAmounts  `xml:"AmtDtls"`
	Amount         camtAmount    `xml:"Amt"`
	Direction      camtDirection `xml:"CdtDbtInd"`
	Reversal       bool          `xml:"RvslInd"`
	Status         struct {
		Code  string `xml:"Cd"`
		Value string `xml:",chardata"`
	} `xml:"Sts"`
	Day       string      `xml:"BookgDt>Dt"`
	Timestamp string      `xml:"BookgDt>DtTm"`
	Reference string      `xml:"AcctSvcrRef"`
	Groups    []camtGroup `xml:"NtryDtls"`
	Note      string      `xml:"AddtlNtryInf"`
}

func ParseCAMT(text string, account Destination) ([]StatementLine, error) {
	var doc struct {
		XMLName    xml.Name `xml:"Document"`
		Statements []struct {
			ID       string        `xml:"Id"`
			IBAN     string        `xml:"Acct>Id>IBAN"`
			Currency string        `xml:"Acct>Ccy"`
			Balances []camtBalance `xml:"Bal"`
			Entries  []camtEntry   `xml:"Ntry"`
		} `xml:"BkToCstmrStmt>Stmt"`
	}
	decoder := xml.NewDecoder(strings.NewReader(text))
	if decoder.Decode(&doc) != nil || !camtNamespace.MatchString(doc.XMLName.Space) || len(doc.Statements) != 1 {
		return nil, errInvalid
	}
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		data, ok := token.(xml.CharData)
		if err != nil || !ok || strings.TrimSpace(string(data)) != "" {
			return nil, errInvalid
		}
	}
	stmt := doc.Statements[0]
	if stmt.Currency != "" && stmt.Currency != account.Currency || account.IBAN != "" && FullReference(stmt.IBAN) != FullReference(account.IBAN) {
		return nil, errInvalid
	}
	var out entries
	opening, closing, err := bookedBalances(stmt.Balances, account.Currency)
	if err != nil {
		return nil, err
	}
	for _, entry := range stmt.Entries {
		status := strings.TrimSpace(entry.Status.Code + entry.Status.Value)
		amount, err := entry.Amount.signed(account.Currency, entry.Direction)
		if status != "BOOK" || err != nil || amount.IsZero() {
			return nil, errInvalid
		}
		if opening != nil {
			sum := money.FromAmount(exact.Add(money.MustAmount(*opening), money.MustAmount(amount)))
			if !money.FitsCurrency(sum, account.Currency) {
				return nil, errInvalid
			}
			opening = &sum
		}
		on, err := entry.bookingDate()
		if err != nil {
			return nil, errInvalid
		}
		line := StatementLine{PaidOn: on, Amount: amount, Note: optional(entry.Note)}
		detail := entry.singleTransaction()
		entry.applyDetails(&line, detail)
		format, id := entry.identity(detail, stmt.ID, on.String())
		out.add(format, id, entry.Timestamp, line, entry.Reversal)
	}
	if opening != nil && !opening.Equal(*closing) {
		return nil, errInvalid
	}
	return out.lines, nil
}

func IsMT940(text string) bool {
	return strings.HasPrefix(strings.TrimSpace(text), ":20:") || strings.Contains(text, "\n:60F:") || strings.Contains(text, "\n:60M:")
}

func mtAmount(raw string) (numeric.Decimal, error) {
	return numeric.Parse(strings.Replace(strings.TrimSuffix(raw, ","), ",", ".", 1))
}

func ParseMT940(text string, account Destination) ([]StatementLine, error) {
	var out entries
	var iban string
	var opened, closed bool
	var balance numeric.Decimal
	var current *StatementLine
	var reference, valueDate string
	var reversal, continuing bool
	var notes strings.Builder
	flush := func() {
		if current != nil {
			if ref := current.PaymentReference; ref != nil && !reversal {
				marker := strings.TrimSuffix(*ref, "+")
				if notes.Len() > 0 || marker == "EREF" || marker == "KREF" || marker == "MARF" {
					fmt.Fprintf(&notes, "\nNTRF=%q", *ref)
					current.PaymentReference = nil
				}
			}
			current.Note = optional(strings.TrimSpace(notes.String()))
			notes.Reset()
			out.add("mt940", reference, valueDate, *current, reversal)
			current = nil
		}
	}
	rows := lineBreak.Split(text, -1)
	var openingDate, closingDate time.Time
	for _, raw := range rows {
		if len(raw) >= 12 && (strings.HasPrefix(raw, ":62F:") || strings.HasPrefix(raw, ":62M:")) {
			value := raw[5:]
			closingDate, _ = time.Parse("060102", value[1:7])
			break
		}
	}
	for _, raw := range rows {
		tag, value, ok := strings.Cut(strings.TrimPrefix(raw, ":"), ":")
		if !ok || !strings.HasPrefix(raw, ":") {
			if continuing && raw != "" && raw != "-" {
				notes.WriteByte('\n')
				notes.WriteString(raw)
			}
			continue
		}
		continuing = false
		switch tag {
		case "25":
			if iban != "" || opened {
				return nil, errInvalid
			}
			iban = FullReference(value)
		case "60F", "60M", "62F", "62M":
			b := mtBalance.FindStringSubmatch(value)
			if b == nil || b[3] != account.Currency || iban == "" || account.IBAN != "" && FullReference(account.IBAN) != iban || closed {
				return nil, errInvalid
			}
			balanceDate, err := time.Parse("060102", b[2])
			if err != nil {
				return nil, errInvalid
			}
			amount, err := mtAmount(b[4])
			if err != nil || !fitsStatement(amount, account.Currency) {
				return nil, errInvalid
			}
			if b[1] == "D" {
				amount = amount.Neg()
			}
			if strings.HasPrefix(tag, "60") {
				if opened {
					return nil, errInvalid
				}
				openingDate = balanceDate
				if closingDate.Before(openingDate) {
					return nil, errInvalid
				}
				balance = amount
				opened = true
			} else {
				if !opened || !balance.Equal(amount) {
					return nil, errInvalid
				}
				flush()
				closed = true
			}
		case "61":
			flush()
			m := mtEntry.FindStringSubmatch(value)
			if !opened || closed || m == nil {
				return nil, errInvalid
			}
			if _, err := time.Parse("060102", m[1]); err != nil {
				return nil, errInvalid
			}
			booked := closingDate
			if m[2] != "" {
				booked = time.Time{}
				for year := openingDate.Year(); year <= closingDate.Year(); year++ {
					candidate, err := time.Parse("20060102", fmt.Sprint(year)+m[2])
					if err != nil || candidate.Before(openingDate) || candidate.After(closingDate) {
						continue
					}
					if !booked.IsZero() {
						return nil, errInvalid
					}
					booked = candidate
				}
				if booked.IsZero() {
					return nil, errInvalid
				}
			}
			on := date.Of(booked)
			amount, err := mtAmount(m[4])
			if err != nil || amount.IsZero() || !fitsStatement(amount, account.Currency) {
				return nil, errInvalid
			}
			if m[3] == "D" || m[3] == "RC" {
				amount = amount.Neg()
			}
			balance = money.FromAmount(exact.Add(money.MustAmount(balance), money.MustAmount(amount)))
			if !money.FitsCurrency(balance, account.Currency) {
				return nil, errInvalid
			}
			ref, id, _ := strings.Cut(m[6], "//")
			continuing = true
			if m[5] != "NTRF" {
				fmt.Fprintf(&notes, "%s=%q", m[5], ref)
				ref = ""
			}
			reference = id
			valueDate = m[1]
			reversal = strings.HasPrefix(m[3], "R")
			if !hasBankID(ref) {
				ref = ""
			}
			current = &StatementLine{PaidOn: on, Amount: amount, PaymentReference: optional(strings.TrimSpace(ref))}
		case "86":
			if current != nil {
				continuing = true
				notes.WriteByte('\n')
				notes.WriteString(value)
			}
		}
	}
	if !closed {
		return nil, errInvalid
	}
	return out.lines, nil
}

func fitsStatement(amount numeric.Decimal, currency string) bool {
	return amount.Scale() <= int(money.Precision(currency)) && money.FitsCurrency(amount, currency)
}

func (a camtAmount) signed(currency string, direction camtDirection) (numeric.Decimal, error) {
	if a.Currency != currency || !unsignedAmount.MatchString(a.Value) || direction != camtCredit && direction != camtDebit {
		return numeric.Decimal{}, errInvalid
	}
	amount, err := numeric.Parse(a.Value)
	if err != nil || !fitsStatement(amount, currency) {
		return numeric.Decimal{}, errInvalid
	}
	if direction == camtDebit {
		amount = amount.Neg()
	}
	return amount, nil
}

type camtBalance struct {
	Code      string        `xml:"Tp>CdOrPrtry>Cd"`
	Amount    camtAmount    `xml:"Amt"`
	Direction camtDirection `xml:"CdtDbtInd"`
}

func bookedBalances(balances []camtBalance, currency string) (*numeric.Decimal, *numeric.Decimal, error) {
	var opening, closing *numeric.Decimal
	for _, b := range balances {
		if b.Code != "OPBD" && b.Code != "CLBD" {
			continue
		}
		amount, err := b.Amount.signed(currency, b.Direction)
		if err != nil {
			return nil, nil, err
		}
		switch b.Code {
		case "OPBD":
			if opening != nil {
				return nil, nil, errInvalid
			}
			opening = &amount
		case "CLBD":
			if closing != nil {
				return nil, nil, errInvalid
			}
			closing = &amount
		}
	}
	if (opening == nil) != (closing == nil) {
		return nil, nil, errInvalid
	}
	return opening, closing, nil
}

func (e camtEntry) bookingDate() (date.Date, error) {
	if e.Timestamp == "" {
		return date.Parse(e.Day)
	}
	if e.Day != "" {
		return date.Date{}, errInvalid
	}
	t, err := time.Parse(time.RFC3339, e.Timestamp)
	if err != nil {
		t, err = time.Parse("2006-01-02T15:04:05", e.Timestamp)
	}
	return date.Of(t), err
}
