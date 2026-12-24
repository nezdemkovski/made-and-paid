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
	"app/support/tax/country"
	exact "app/support/tax/decimal"
	"go.laravel.com/numeric"
)

var (
	errInvalid     = errors.New("invalid or incompatible statement")
	camtNamespace  = regexp.MustCompile(`^urn:iso:std:iso:20022:tech:xsd:camt\.053\.001\.[0-9]{2}$`)
	unsignedAmount = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)?$`)
	mtBalance      = regexp.MustCompile(`^([CD])([0-9]{6})([A-Z]{3})([0-9]+,[0-9]*)$`)
	mtEntry        = regexp.MustCompile(`^([0-9]{6})([0-9]{4})?(R?[CD])[A-Z]?([0-9]+,[0-9]*)[A-Z][A-Z0-9]{3}(.+)$`)
)

type Destination struct {
	Currency, IBAN string
}

type entries struct {
	lines []StatementLine
	seen  map[string]int
}

func (e *entries) add(format, id string, line StatementLine) {
	if e.seen == nil {
		e.seen = map[string]int{}
	}
	if id != "" && id != "NONREF" && id != "NOTPROVIDED" {
		line.ExternalID = fmt.Sprintf("%s:%x", format, sha256.Sum256([]byte(id)))
	} else {
		key := fmt.Sprintf("%s-row:%x", format, sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%q|%q|%q|%q", line.PaidOn, money.Plain(line.Amount), FullReference(valueOfReference(line)), strValue(line.Counterparty), strValue(line.CounterpartyAccount), strValue(line.Note)))))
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
	CreditorRefs []string  `xml:"RmtInf>Strd>CdtrRefInf>Ref"`
	Messages     []string  `xml:"RmtInf>Ustrd"`
	EndToEnd     string    `xml:"Refs>EndToEndId"`
	Debtor       camtParty `xml:"RltdPties>Dbtr"`
	Creditor     camtParty `xml:"RltdPties>Cdtr"`
	From         string    `xml:"RltdPties>DbtrAcct>Id>IBAN"`
	To           string    `xml:"RltdPties>CdtrAcct>Id>IBAN"`
}
type camtParty struct {
	Name      string `xml:"Nm"`
	PartyName string `xml:"Pty>Nm"`
}
type camtDirection string

const (
	camtCredit camtDirection = "CRDT"
	camtDebit  camtDirection = "DBIT"
)

type camtEntry struct {
	Amount struct {
		Value    string `xml:",chardata"`
		Currency string `xml:"Ccy,attr"`
	} `xml:"Amt"`
	Direction camtDirection `xml:"CdtDbtInd"`
	Reversal  bool          `xml:"RvslInd"`
	Status    struct {
		Code  string `xml:"Cd"`
		Value string `xml:",chardata"`
	} `xml:"Sts"`
	Day       string        `xml:"BookgDt>Dt"`
	Timestamp string        `xml:"BookgDt>DtTm"`
	Reference string        `xml:"AcctSvcrRef"`
	Details   []camtDetails `xml:"NtryDtls>TxDtls"`
	Note      string        `xml:"AddtlNtryInf"`
}

func ParseCAMT(text string, account Destination) ([]StatementLine, error) {
	var doc struct {
		XMLName    xml.Name `xml:"Document"`
		Statements []struct {
			IBAN     string      `xml:"Acct>Id>IBAN"`
			Currency string      `xml:"Acct>Ccy"`
			Entries  []camtEntry `xml:"Ntry"`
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
	for _, entry := range stmt.Entries {
		status := strings.TrimSpace(entry.Status.Code + entry.Status.Value)
		if status != "BOOK" || entry.Amount.Currency != account.Currency || !unsignedAmount.MatchString(entry.Amount.Value) || entry.Direction != camtCredit && entry.Direction != camtDebit {
			return nil, errInvalid
		}
		amount, err := numeric.Parse(entry.Amount.Value)
		if err != nil || amount.IsZero() || !money.FitsCurrency(amount, account.Currency) {
			return nil, errInvalid
		}
		if entry.Direction == camtDebit {
			amount = amount.Neg()
		}
		day := entry.Day
		if day == "" {
			day = entry.Timestamp
		}
		on, ok := ParseDate(day)
		if !ok {
			return nil, errInvalid
		}
		line := StatementLine{PaidOn: on, Amount: amount, Note: optional(entry.Note)}
		if len(entry.Details) == 1 {
			d := entry.Details[0]
			party, iban := d.Debtor, d.From
			if entry.Direction == camtDebit {
				party, iban = d.Creditor, d.To
			}
			line.Counterparty = optional(party.Name + party.PartyName)
			line.CounterpartyAccount = optional(iban)
			if len(d.Messages) > 0 {
				line.Note = optional(strings.Join(d.Messages, " "))
			}
			if len(d.CreditorRefs) > 1 {
				line.Note = optional(strings.TrimSpace(strValue(line.Note) + "\n" + strings.Join(d.CreditorRefs, "\n")))
			}
			var ref string
			switch {
			case len(d.CreditorRefs) == 1:
				ref = d.CreditorRefs[0]
			case len(d.CreditorRefs) == 0 && len(d.Messages) == 1:
				ref = d.Messages[0]
			case len(d.CreditorRefs) == 0 && len(d.Messages) == 0 && d.EndToEnd != "NOTPROVIDED":
				ref = d.EndToEnd
			}
			if !entry.Reversal && len([]rune(FullReference(ref))) <= country.PaymentReferenceMaxLength {
				line.PaymentReference = optional(strings.TrimSpace(ref))
			}
		}
		out.add("camt", entry.Reference, line)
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
	var reference string
	flush := func() {
		if current != nil {
			out.add("mt940", reference, *current)
			current = nil
		}
	}
	for _, raw := range lineBreak.Split(text, -1) {
		tag, value, ok := strings.Cut(strings.TrimPrefix(raw, ":"), ":")
		if !ok || !strings.HasPrefix(raw, ":") {
			continue
		}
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
			amount, err := mtAmount(b[4])
			if err != nil || !money.FitsCurrency(amount, account.Currency) {
				return nil, errInvalid
			}
			if b[1] == "D" {
				amount = amount.Neg()
			}
			if strings.HasPrefix(tag, "60") {
				if opened {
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
			valueDay, err := time.Parse("060102", m[1])
			if err != nil {
				return nil, errInvalid
			}
			if m[2] != "" {
				year := valueDay.Year()
				if m[1][2:4] == "12" && m[2][:2] == "01" {
					year++
				}
				if m[1][2:4] == "01" && m[2][:2] == "12" {
					year--
				}
				valueDay, err = time.Parse("20060102", fmt.Sprint(year)+m[2])
				if err != nil {
					return nil, errInvalid
				}
			}
			on, ok := ParseDate(valueDay.Format("2006-01-02"))
			amount, err := mtAmount(m[4])
			if !ok || err != nil || amount.IsZero() || !money.FitsCurrency(amount, account.Currency) {
				return nil, errInvalid
			}
			if m[3] == "D" || m[3] == "RC" {
				amount = amount.Neg()
			}
			balance = money.FromAmount(exact.Add(money.MustAmount(balance), money.MustAmount(amount)))
			if !money.FitsCurrency(balance, account.Currency) {
				return nil, errInvalid
			}
			ref, id, _ := strings.Cut(m[5], "//")
			reference = id
			if ref == "NONREF" || ref == "NOTPROVIDED" || strings.HasPrefix(m[3], "R") {
				ref = ""
			}
			current = &StatementLine{PaidOn: on, Amount: amount, PaymentReference: optional(ref)}
		case "86":
			if current != nil {
				current.Note = optional(value)
			}
		}
	}
	if !closed {
		return nil, errInvalid
	}
	return out.lines, nil
}
