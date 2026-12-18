package emails

import (
	"regexp"
	"strings"

	"app/models"
)

type Template struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

var (
	invoicePlaceholders  = []string{"no", "link", "payment_reference", "price", "due", "overdue", "bank", "note"}
	estimatePlaceholders = []string{"no", "link", "expiration", "note"}
)

func PlaceholdersFor(kind models.EmailKind) []string {
	if kind == models.EmailEstimate {
		return estimatePlaceholders
	}
	return invoicePlaceholders
}

var placeholder = regexp.MustCompile(`#(no|link|payment_reference|price|due|overdue|bank|note|expiration)#`)

func Fill(text string, vars map[string]string) string {
	return placeholder.ReplaceAllStringFunc(text, func(match string) string {
		if v, ok := vars[match[1:len(match)-1]]; ok {
			return v
		}
		return match
	})
}

func DefaultTemplate(kind models.EmailKind, language models.Language, accountName string) Template {
	t, ok := defaults[language][kind]
	if !ok {
		t = defaults[models.LanguageEnglish][kind]
	}
	t.Body = strings.ReplaceAll(t.Body, "{name}", accountName)
	return t
}

var defaults = map[models.Language]map[models.EmailKind]Template{
	models.LanguageCzech: {
		models.EmailInvoice:             {"Faktura č. #no#", "Dobrý den,\n\nna tomto odkazu najdete fakturu i údaje k platbě.\n\n#link#\n\nDěkujeme za spolupráci.\n{name}"},
		models.EmailProforma:            {"Zálohová faktura č. #no#", "Dobrý den,\n\nzálohovou fakturu a platební údaje najdete zde.\n\n#link#\n\nDěkujeme.\n{name}"},
		models.EmailDueDateReminder:     {"Blíží se splatnost faktury č. #no#", "Dobrý den,\n\nprosíme o úhradu faktury č. #no# do #due#.\n\n#link#\n\nDěkujeme.\n{name}"},
		models.EmailReminder:            {"[PO SPLATNOSTI] Faktura č. #no#", "Dobrý den,\n\nfaktura č. #no# je po splatnosti. Prosíme o úhradu zbývající částky.\n\n#link#\n\nPokud jste už zaplatili, můžete tuto upomínku ignorovat.\n\n{name}"},
		models.EmailInvoiceFromProforma: {"[Zaplacena] Konečná faktura č. #no#", "Dobrý den,\n\nděkujeme za úhradu zálohy. Posíláme vám konečnou fakturu. Nic už nedoplácíte.\n\n#link#\n\n{name}"},
		models.EmailThankYou:            {"[Zaplacena] Faktura č. #no#", "Dobrý den,\n\nplatba za fakturu č. #no# dorazila. Děkujeme!\n\n#link#\n\n{name}"},
		models.EmailTaxDocument:         {"Daňový doklad k přijaté platbě č. #no#", "Dobrý den,\n\nděkujeme za úhradu zálohy. Zde najdete daňový doklad k přijaté platbě.\n\n#link#\n\n{name}"},
		models.EmailEstimate:            {"Nabídka č. #no#", "Dobrý den,\n\nposíláme vám nabídku.\n\n#link#\n\nMáte dotaz nebo chcete něco upravit? Stačí odpovědět na tento email.\n\n{name}"},
	},
	models.LanguageSlovak: {
		models.EmailInvoice:             {"Faktúra č. #no#", "Dobrý deň,\n\nna tomto odkaze nájdete faktúru aj platobné údaje.\n\n#link#\n\nĎakujeme za spoluprácu.\n{name}"},
		models.EmailProforma:            {"Zálohová faktúra č. #no#", "Dobrý deň,\n\nzálohovú faktúru a platobné údaje nájdete tu.\n\n#link#\n\nĎakujeme.\n{name}"},
		models.EmailDueDateReminder:     {"Blíži sa splatnosť faktúry č. #no#", "Dobrý deň,\n\nprosíme o úhradu faktúry č. #no# do #due#.\n\n#link#\n\nĎakujeme.\n{name}"},
		models.EmailReminder:            {"[PO SPLATNOSTI] Faktúra č. #no#", "Dobrý deň,\n\nfaktúra č. #no# je po splatnosti. Prosíme o úhradu zvyšnej sumy.\n\n#link#\n\nAk ste už zaplatili, túto správu môžete ignorovať.\n\n{name}"},
		models.EmailInvoiceFromProforma: {"[Zaplatená] Konečná faktúra č. #no#", "Dobrý deň,\n\nďakujeme za úhradu zálohy. Posielame vám konečnú faktúru. Nič už nedoplácate.\n\n#link#\n\n{name}"},
		models.EmailThankYou:            {"[Zaplatená] Faktúra č. #no#", "Dobrý deň,\n\nplatbu za faktúru č. #no# sme prijali. Ďakujeme!\n\n#link#\n\n{name}"},
		models.EmailTaxDocument:         {"Daňový doklad k prijatej platbe č. #no#", "Dobrý deň,\n\nďakujeme za úhradu zálohy. Tu nájdete daňový doklad k prijatej platbe.\n\n#link#\n\n{name}"},
		models.EmailEstimate:            {"Ponuka č. #no#", "Dobrý deň,\n\nposielame vám ponuku.\n\n#link#\n\nMáte otázku alebo chcete niečo upraviť? Stačí odpovedať na tento email.\n\n{name}"},
	},
	models.LanguageEnglish: {
		models.EmailInvoice:             {"Invoice No. #no#", "Hello,\n\nHere’s your invoice with payment details.\n\n#link#\n\nThank you for your business.\n{name}"},
		models.EmailProforma:            {"Proforma invoice No. #no#", "Hello,\n\nHere’s your proforma invoice with payment details.\n\n#link#\n\nThank you,\n{name}"},
		models.EmailDueDateReminder:     {"Invoice No. #no# is due soon", "Hello,\n\nPlease pay invoice #no# by #due#.\n\n#link#\n\nThank you,\n{name}"},
		models.EmailReminder:            {"[OVERDUE] Invoice No. #no#", "Hello,\n\nInvoice #no# is overdue. Please pay the outstanding balance.\n\n#link#\n\nIf you’ve already paid, please disregard this reminder.\n\n{name}"},
		models.EmailInvoiceFromProforma: {"[Paid] Final invoice No. #no#", "Hello,\n\nThank you for your advance payment. Here’s the final invoice for your records. No further payment is due.\n\n#link#\n\n{name}"},
		models.EmailThankYou:            {"[Paid] Invoice No. #no#", "Hello,\n\nThank you for paying invoice #no#.\n\n#link#\n\n{name}"},
		models.EmailTaxDocument:         {"Tax document No. #no# for your advance payment", "Hello,\n\nThank you for your advance payment. Here’s your tax document.\n\n#link#\n\n{name}"},
		models.EmailEstimate:            {"Estimate No. #no#", "Hello,\n\nHere’s your estimate.\n\n#link#\n\nFor questions or changes, just reply to this email.\n\n{name}"},
	},
	models.LanguageGerman: {
		models.EmailInvoice:             {"Rechnung Nr. #no#", "Guten Tag,\n\nunter diesem Link finden Sie Ihre Rechnung mit den Zahlungsdaten.\n\n#link#\n\nVielen Dank für die Zusammenarbeit.\n{name}"},
		models.EmailProforma:            {"Vorauszahlungsrechnung Nr. #no#", "Guten Tag,\n\nhier finden Sie Ihre Vorauszahlungsrechnung mit den Zahlungsdaten.\n\n#link#\n\nVielen Dank\n{name}"},
		models.EmailDueDateReminder:     {"Die Rechnung Nr. #no# wird bald fällig", "Guten Tag,\n\nbitte begleichen Sie die Rechnung Nr. #no# bis zum #due#.\n\n#link#\n\nVielen Dank\n{name}"},
		models.EmailReminder:            {"[ÜBERFÄLLIG] Rechnung Nr. #no#", "Guten Tag,\n\ndie Rechnung Nr. #no# ist überfällig. Bitte begleichen Sie den offenen Betrag.\n\n#link#\n\nFalls Sie bereits bezahlt haben, hat sich diese Erinnerung erledigt.\n\n{name}"},
		models.EmailInvoiceFromProforma: {"[Bezahlt] Schlussrechnung Nr. #no#", "Guten Tag,\n\nvielen Dank für Ihre Vorauszahlung. Hier finden Sie die Schlussrechnung für Ihre Unterlagen. Sie ist bereits vollständig bezahlt.\n\n#link#\n\n{name}"},
		models.EmailThankYou:            {"[Bezahlt] Rechnung Nr. #no#", "Guten Tag,\n\nIhre Zahlung für die Rechnung Nr. #no# ist eingegangen. Vielen Dank!\n\n#link#\n\n{name}"},
		models.EmailTaxDocument:         {"Steuerbeleg Nr. #no# zu Ihrer Vorauszahlung", "Guten Tag,\n\nvielen Dank für Ihre Vorauszahlung. Hier finden Sie den zugehörigen Steuerbeleg.\n\n#link#\n\n{name}"},
		models.EmailEstimate:            {"Angebot Nr. #no#", "Guten Tag,\n\nhier finden Sie unser Angebot.\n\n#link#\n\nBei Fragen oder Änderungswünschen antworten Sie einfach auf diese Nachricht.\n\n{name}"},
	},
}
