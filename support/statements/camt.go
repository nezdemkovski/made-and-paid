package statements

import (
	"encoding/xml"
	"fmt"
	"strings"

	"app/support/tax/country"
)

type camtReferences struct {
	BankReference string `xml:"AcctSvcrRef"`
	Servicer      string `xml:"AcctSvcrTxId"`
	Owner         string `xml:"AcctOwnrTxId"`
	Market        string `xml:"MktInfrstrctrTxId"`
	Transaction   string `xml:"TxId"`
	EndToEnd      string `xml:"EndToEndId"`
	Clearing      string `xml:"ClrSysRef"`
	UETR          string `xml:"UETR"`
	Other         []struct {
		XMLName   xml.Name
		Value     string `xml:",chardata"`
		Type      string `xml:"Tp"`
		Reference string `xml:"Ref"`
	} `xml:",any"`
}

func (r camtReferences) notes() []string {
	var notes []string
	for _, field := range [][2]string{{"AcctSvcrTxId", r.Servicer}, {"AcctOwnrTxId", r.Owner}, {"MktInfrstrctrTxId", r.Market}, {"TxId", r.Transaction}, {"EndToEndId", r.EndToEnd}, {"ClrSysRef", r.Clearing}, {"UETR", r.UETR}} {
		if field[1] != "" {
			notes = append(notes, fmt.Sprintf("%s=%q", field[0], field[1]))
		}
	}
	for _, other := range r.Other {
		notes = append(notes, fmt.Sprintf("%s=%q %q %q", other.XMLName.Local, strings.TrimSpace(other.Value), other.Type, other.Reference))
	}
	return notes
}

type camtStructured struct {
	CreditorRefs []struct {
		Value       string `xml:"Ref"`
		Code        string `xml:"Tp>CdOrPrtry>Cd"`
		Proprietary string `xml:"Tp>CdOrPrtry>Prtry"`
		Issuer      string `xml:"Tp>Issr"`
	} `xml:"CdtrRefInf"`
	Other camtExtras `xml:",any"`
}

func (d camtDetails) reference() string {
	if len(d.Structured) > 0 {
		if len(d.Messages) == 0 && len(d.Structured) == 1 && len(d.Structured[0].CreditorRefs) == 1 && len(d.Structured[0].Other) == 0 {
			ref := d.Structured[0].CreditorRefs[0]
			if ref.Proprietary == "" && (ref.Code == "" || ref.Code == "SCOR") {
				return ref.Value
			}
		}
		return ""
	}
	if len(d.Messages) == 1 {
		return d.Messages[0]
	}
	if len(d.Messages) == 0 && d.Refs.EndToEnd != "NOTPROVIDED" {
		return d.Refs.EndToEnd
	}
	return ""
}

func (d camtParties) party(direction camtDirection) (string, string) {
	party, iban := d.Debtor, d.From
	if direction == camtDebit {
		party, iban = d.Creditor, d.To
	}
	return party.Name + party.Party.Name, iban
}

func (d camtParties) notes() []string {
	notes := d.Extra.notes()
	for _, party := range []struct {
		role string
		data camtParty
	}{{"Dbtr", d.Debtor}, {"Cdtr", d.Creditor}} {
		for _, info := range append(party.data.Extra.notes(), party.data.Party.Extra.notes()...) {
			notes = append(notes, party.role+"."+info)
		}
	}
	if d.FromLocal != nil {
		notes = append(notes, fmt.Sprintf("DbtrAcct=%q", d.FromLocal.value))
	}
	if d.ToLocal != nil {
		notes = append(notes, fmt.Sprintf("CdtrAcct=%q", d.ToLocal.value))
	}
	return notes
}

func (d camtDetails) remittance() []string {
	var parts []string
	for _, block := range d.Structured {
		for _, ref := range block.CreditorRefs {
			parts = append(parts, strings.TrimSpace(strings.Join([]string{ref.Code, ref.Proprietary, ref.Issuer, ref.Value}, " ")))
		}
		parts = append(parts, block.Other.notes()...)
	}
	return parts
}

type camtGroup struct {
	Batch *struct {
		Count   string `xml:"NbOfTxs"`
		Message string `xml:"MsgId"`
		Payment string `xml:"PmtInfId"`
	} `xml:"Btch"`
	Details []camtDetails `xml:"TxDtls"`
}

func (e camtEntry) singleTransaction() *camtDetails {
	if len(e.Groups) != 1 || len(e.Groups[0].Details) != 1 {
		return nil
	}
	if batch := e.Groups[0].Batch; batch != nil && strings.TrimLeft(batch.Count, "0") != "1" {
		return nil
	}
	return &e.Groups[0].Details[0]
}

func (e camtEntry) identity(d *camtDetails, statement, date string) (string, string) {
	charge := d != nil && (e.BankCode.isCharge() || d.BankCode.isCharge())
	transactionID := func(id string) string {
		if e.Reversal || d.Return != nil || e.BankCode.isReturn() || d.BankCode.isReturn() {
			return "return\x00" + strings.TrimSpace(id)
		}
		return id
	}
	switch {
	case hasBankID(e.Reference):
		return "camt", e.Reference
	case d != nil && hasBankID(d.Refs.BankReference):
		return "camt", d.Refs.BankReference
	case d != nil && hasBankID(d.Refs.Servicer):
		return "camt-servicer", d.Refs.Servicer
	case charge && hasBankID(d.Refs.Transaction):
		return "camt-charge", transactionID(d.Refs.Transaction)
	case !charge && d != nil && hasBankID(d.Refs.UETR):
		return "camt-uetr", transactionID(d.Refs.UETR)
	case d != nil && hasBankID(d.Refs.Transaction):
		id := transactionID(d.Refs.Transaction)
		for _, field := range d.Extra {
			if field.senderBank != "" {
				return "camt-tx", field.senderBank + "\x00" + id
			}
		}
		return "camt-tx", id
	case !charge && d != nil && hasBankID(d.Refs.Clearing):
		return "camt-clearing", transactionID(d.Refs.Clearing)
	case !charge && d != nil && hasBankID(d.Refs.Market):
		return "camt-market", transactionID(d.Refs.Market)
	case !charge && d != nil && hasBankID(d.Refs.Owner):
		return "camt-owner", transactionID(d.Refs.Owner)
	case hasBankID(e.EntryReference):
		if !hasBankID(statement) {
			return "camt-dated-entry", fmt.Sprintf("%q %q", date, e.EntryReference)
		}
		return "camt-entry", fmt.Sprintf("%q %q", statement, e.EntryReference)
	default:
		return "camt", ""
	}
}

func (d camtDetails) matchesEntry(e camtEntry, line *StatementLine) bool {
	if e.Extra.requiresReview() || d.Extra.requiresReview() {
		return false
	}
	if !e.BankCode.permitsMatching(e.Direction) || !d.BankCode.permitsMatching(e.Direction) {
		return false
	}
	if d.Return != nil || e.Aggregate != nil || d.Direction != "" && d.Direction != e.Direction {
		return false
	}
	matches := func(a camtAmount) bool {
		amount, err := a.signed(e.Amount.Currency, e.Direction)
		return err == nil && amount.Equal(line.Amount)
	}
	if d.Booked.Value != "" && !matches(d.Booked) {
		return false
	}
	if d.Amounts != nil {
		for _, item := range d.Amounts.Items {
			if !matches(item.Amount) {
				return false
			}
		}
	}
	return true
}

func (a *camtAmounts) writeNote(note *strings.Builder) {
	if a == nil {
		return
	}
	for _, item := range a.Items {
		fmt.Fprintf(note, " %s=%q %q %q", item.XMLName.Local, item.Amount.Value, item.Amount.Currency, item.Type)
	}
}

func (e camtEntry) applyDetails(line *StatementLine, d *camtDetails) {
	if !e.Reversal && d != nil && e.Groups[0].Batch == nil && d.matchesEntry(e, line) {
		name, iban := d.Parties.party(e.Direction)
		line.Counterparty = optional(name)
		line.CounterpartyAccount = optional(iban)
		ref := d.reference()
		notes := []string{e.Note}
		notes = append(notes, e.Extra.notes()...)
		notes = append(notes, d.Extra.notes()...)
		notes = append(notes, d.Parties.notes()...)
		notes = append(notes, d.Messages...)
		fits := hasBankID(ref) && len([]rune(FullReference(ref))) <= country.PaymentReferenceMaxLength
		if len(d.Structured) > 0 && (ref == "" || !fits || len(d.Structured[0].CreditorRefs) > 0 && d.Structured[0].CreditorRefs[0].Issuer != "") {
			notes = append(notes, d.remittance()...)
		}
		if hasBankID(e.Reference) && hasBankID(d.Refs.BankReference) && e.Reference != d.Refs.BankReference {
			notes = append(notes, fmt.Sprintf("AcctSvcrRef=%q", d.Refs.BankReference))
		}
		notes = append(notes, d.Refs.notes()...)
		line.Note = optional(strings.TrimSpace(strings.Join(notes, "\n")))
		if fits {
			line.PaymentReference = optional(strings.TrimSpace(ref))
		}
		return
	}
	var note strings.Builder
	note.WriteString(e.Note)
	for _, extra := range e.Extra.notes() {
		note.WriteByte(' ')
		note.WriteString(extra)
	}
	e.BankCode.writeNote(&note)
	e.Aggregate.writeNote(&note)
	for _, group := range e.Groups {
		if batch := group.Batch; batch != nil {
			fmt.Fprintf(&note, "\nBatch count=%q MsgId=%q PmtInfId=%q", batch.Count, batch.Message, batch.Payment)
		}
		for i, d := range group.Details {
			debtor, from := d.Parties.party(camtCredit)
			creditor, to := d.Parties.party(camtDebit)
			fmt.Fprintf(&note, "\n%d.", i+1)
			d.BankCode.writeNote(&note)
			d.Amounts.writeNote(&note)
			if r := d.Return; r != nil {
				fmt.Fprintf(&note, " Return=%q Proprietary=%q Information=%q", r.Code, r.Proprietary, r.Information)
			}
			for _, field := range [][2]string{{"AcctSvcrRef", d.Refs.BankReference}, {"Dbtr", debtor}, {"DbtrAcct", from}, {"Cdtr", creditor}, {"CdtrAcct", to}, {"Amt", d.Booked.Value}, {"Ccy", d.Booked.Currency}, {"CdtDbtInd", string(d.Direction)}} {
				if field[1] != "" {
					fmt.Fprintf(&note, " %s=%q", field[0], field[1])
				}
			}
			refs := append(d.Refs.notes(), d.Extra.notes()...)
			for _, ref := range append(refs, d.Parties.notes()...) {
				note.WriteByte(' ')
				note.WriteString(ref)
			}
			for _, message := range d.Messages {
				fmt.Fprintf(&note, " Ustrd=%q", message)
			}
			for _, structured := range d.remittance() {
				fmt.Fprintf(&note, " Strd=%q", structured)
			}
		}
	}
	line.Note = optional(strings.TrimSpace(note.String()))
}

type camtBankCode struct {
	Domain      string `xml:"Domn>Cd"`
	Family      string `xml:"Domn>Fmly>Cd"`
	Subfamily   string `xml:"Domn>Fmly>SubFmlyCd"`
	Proprietary string `xml:"Prtry>Cd"`
}

func (code *camtBankCode) isCharge() bool {
	return code != nil && code.Subfamily == "CHRG"
}

func (code *camtBankCode) isReturn() bool {
	return code != nil && (code.Subfamily == "RRTN" || code.Subfamily == "RPCR" || code.Subfamily == "XRTN")
}

func (code *camtBankCode) permitsMatching(direction camtDirection) bool {
	if code == nil {
		return true
	}
	if code.Domain != "PMNT" || direction == camtCredit && code.Family != "RCDT" || direction == camtDebit && code.Family != "ICDT" {
		return false
	}
	switch code.Subfamily {
	case "ESCT", "XBCT", "VCOM":
		return true
	}
	return false
}

func (code *camtBankCode) writeNote(note *strings.Builder) {
	if code != nil {
		fmt.Fprintf(note, " BkTxCd=%q/%q/%q Prtry=%q", code.Domain, code.Family, code.Subfamily, code.Proprietary)
	}
}

type camtExtras []camtExtra

type camtExtra struct {
	name, value, senderBank string
}

func (field *camtExtra) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	field.name = start.Name.Local
	var value strings.Builder
	var debtorAgent bool
	depth := 1
	for depth > 0 {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		switch t := token.(type) {
		case xml.StartElement:
			if field.name == "RltdAgts" && depth == 1 {
				debtorAgent = t.Name.Local == "DbtrAgt"
			}
			if debtorAgent && depth == 3 && (t.Name.Local == "BICFI" || t.Name.Local == "BIC") {
				var bic string
				if err := decoder.DecodeElement(&bic, &t); err != nil {
					return err
				}
				field.senderBank = strings.TrimSpace(bic)
				fmt.Fprintf(&value, " %s:%s", t.Name.Local, field.senderBank)
				continue
			}
			depth++
			fmt.Fprintf(&value, " %s:", t.Name.Local)
			for _, attr := range t.Attr {
				if attr.Name.Local == "Ccy" {
					value.WriteString(attr.Value + " ")
				}
			}
		case xml.CharData:
			value.Write(t)
		case xml.EndElement:
			depth--
		}
	}
	field.value = strings.Join(strings.Fields(value.String()), " ")
	return nil
}

func (extra camtExtras) requiresReview() bool {
	for _, field := range extra {
		switch field.name {
		case "ValDt", "Avlbty", "AddtlTxInf", "RltdAgts", "RltdDts", "TechInptChanl":
		default:
			return true
		}
	}
	return false
}

func (extra camtExtras) notes() []string {
	var notes []string
	for _, field := range extra {
		notes = append(notes, fmt.Sprintf("%s=%q", field.name, field.value))
	}
	return notes
}
