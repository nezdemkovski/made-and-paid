package statements

import (
	"encoding/xml"
	"fmt"
	"strings"

	"app/support/tax/country"
)

type camtStructured struct {
	CreditorRefs []string `xml:"CdtrRefInf>Ref"`
	Other        []struct {
		XMLName xml.Name
		Number  string `xml:"Nb"`
		Content string `xml:",innerxml"`
	} `xml:",any"`
}

func (d camtDetails) reference() string {
	if len(d.Structured) > 0 {
		if len(d.Messages) == 0 && len(d.Structured) == 1 && len(d.Structured[0].CreditorRefs) == 1 && len(d.Structured[0].Other) == 0 {
			return d.Structured[0].CreditorRefs[0]
		}
		return ""
	}
	if len(d.Messages) == 1 {
		return d.Messages[0]
	}
	if len(d.Messages) == 0 && d.EndToEnd != "NOTPROVIDED" {
		return d.EndToEnd
	}
	return ""
}

func (d camtDetails) party(direction camtDirection) (string, string) {
	party, iban := d.Debtor, d.From
	if direction == camtDebit {
		party, iban = d.Creditor, d.To
	}
	return party.Name + party.PartyName, iban
}

func (d camtDetails) remittance() []string {
	var parts []string
	for _, block := range d.Structured {
		parts = append(parts, block.CreditorRefs...)
		for _, other := range block.Other {
			value := other.Content
			if other.Number != "" {
				value = other.Number
			}
			parts = append(parts, other.XMLName.Local+" "+value)
		}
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

func (e camtEntry) identity(d *camtDetails) (string, string) {
	switch {
	case hasBankID(e.Reference):
		return "camt", e.Reference
	case d != nil && hasBankID(d.BankReference):
		return "camt", d.BankReference
	case hasBankID(e.EntryReference):
		return "camt-entry", e.EntryReference
	case d != nil && hasBankID(d.Transaction):
		return "camt-tx", d.Transaction
	default:
		return "camt", ""
	}
}

func (d camtDetails) matchesEntry(e camtEntry, line *StatementLine) bool {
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
	if d != nil && e.Groups[0].Batch == nil && d.matchesEntry(e, line) {
		name, iban := d.party(e.Direction)
		line.Counterparty = optional(name)
		line.CounterpartyAccount = optional(iban)
		ref := d.reference()
		notes := []string{e.Note}
		notes = append(notes, d.Messages...)
		fits := hasBankID(ref) && len([]rune(FullReference(ref))) <= country.PaymentReferenceMaxLength
		if len(d.Structured) > 0 && (ref == "" || !fits) {
			notes = append(notes, d.remittance()...)
		}
		if hasBankID(e.Reference) && hasBankID(d.BankReference) && e.Reference != d.BankReference {
			notes = append(notes, fmt.Sprintf("AcctSvcrRef=%q", d.BankReference))
		}
		for _, field := range [][2]string{{"TxId", d.Transaction}, {"EndToEndId", d.EndToEnd}} {
			if field[1] != "" {
				notes = append(notes, fmt.Sprintf("%s=%q", field[0], field[1]))
			}
		}
		line.Note = optional(strings.TrimSpace(strings.Join(notes, "\n")))
		if fits {
			line.PaymentReference = optional(strings.TrimSpace(ref))
		}
		return
	}
	var note strings.Builder
	note.WriteString(e.Note)
	e.Aggregate.writeNote(&note)
	for _, group := range e.Groups {
		if batch := group.Batch; batch != nil {
			fmt.Fprintf(&note, "\nBatch count=%q MsgId=%q PmtInfId=%q", batch.Count, batch.Message, batch.Payment)
		}
		for i, d := range group.Details {
			name, iban := d.party(e.Direction)
			fmt.Fprintf(&note, "\n%d.", i+1)
			d.Amounts.writeNote(&note)
			if r := d.Return; r != nil {
				fmt.Fprintf(&note, " Return=%q Proprietary=%q Information=%q", r.Code, r.Proprietary, r.Information)
			}
			for _, field := range [][2]string{{"AcctSvcrRef", d.BankReference}, {"Nm", name}, {"IBAN", iban}, {"Amt", d.Booked.Value}, {"Ccy", d.Booked.Currency}, {"CdtDbtInd", string(d.Direction)}, {"TxId", d.Transaction}, {"EndToEndId", d.EndToEnd}} {
				if field[1] != "" {
					fmt.Fprintf(&note, " %s=%q", field[0], field[1])
				}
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
