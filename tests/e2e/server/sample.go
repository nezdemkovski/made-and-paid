package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/invopop/gobl/currency"
	"golang.org/x/text/unicode/norm"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/statements"
	"app/support/tax/countries/cz/vat"
)

const (
	sampleName   = "Javor & Lípa s.r.o."
	sampleIco    = "99158434"
	sampleMonths = 24

	sampleTaxOffice = "Finanční úřad pro Jihomoravský kraj"
)

type sampleBooks struct {
	ctx       context.Context
	account   int64
	user      int64
	today     date.Date
	rand      *rand.Rand
	customers []sampleContact
	named     map[string]sampleContact
	suppliers map[string]int64
	bank      int64
	eurBank   int64
	cash      int64
	items     map[string]int64
	flow      int64
	stages    []int64
	movements []sampleMovement
	sales     []sampleSale
}

type sampleSale struct {
	on    date.Date
	lines []models.DocumentLine
	sell  func() error
}

type sampleContact struct {
	id       int64
	currency currency.Code
	language models.Language
	reverse  bool
}

type sampleMovement struct {
	bank      int64
	on        date.Date
	amount    numeric.Decimal
	reference *string
	party     string
	note      string
	key       string
	invoice   int64
	expense   int64
	refund    int64
	dismiss   bool
}

func sample(ctx context.Context) error {
	ctx = db.Outside(ctx)
	if err := laravel.CallSeeder(ctx, "demo"); err != nil {
		return err
	}
	user, err := model.Query[models.User]().WhereEq("email", DemoEmail).First(ctx)
	if err != nil {
		return err
	}
	return sampleFor(ctx, user)
}

func sampleFor(ctx context.Context, user models.User) error {
	ctx = event.Muted(ctx)
	seeded, err := model.Query[models.Account]().WhereEq("name", sampleName).
		WhereIn("id", db.Table("memberships").Select("account_id").WhereEq("user_id", user.ID)).Exists(ctx)
	if err != nil || seeded {
		return err
	}
	account, err := actions.CreateOwnAccount(ctx, user, actions.AccountProfile{
		Name: sampleName, Street: new("Kounicova 688/26"), City: new("Brno"), Zip: new("602 00"), Country: "CZ", TimeZone: "Europe/Prague",
		Identities: models.Identities{{Type: "cz-ico", Code: sampleIco}}, VatNo: new("CZ" + sampleIco), VatMode: models.VatModeVatPayer,
	})
	if err != nil {
		return err
	}
	membership, err := model.Query[models.Membership]().WhereEq("account_id", account.ID).WhereEq("user_id", user.ID).First(ctx)
	if err == nil {
		err = fillSample(ctx, user, membership)
	}
	if err != nil {
		if _, closeErr := actions.CloseAccount(ctx, account.ID, user.ID); closeErr != nil {
			return errors.Join(err, closeErr)
		}
		return err
	}
	return actions.MakeDefaultMembership(ctx, user.ID, membership.ID)
}

func fillSample(ctx context.Context, user models.User, membership models.Membership) error {
	ctx, err := actions.WithAccountLocation(models.WithMembership(auth.WithUser(ctx, &user), membership), membership.AccountID)
	if err != nil {
		return err
	}
	b := &sampleBooks{
		ctx: ctx, account: membership.AccountID, user: user.ID, today: models.Today(ctx), rand: rand.New(rand.NewPCG(2026, 12)),
		items: map[string]int64{}, named: map[string]sampleContact{},
	}
	for _, step := range []func() error{
		b.contacts, b.ledgers, b.inventory, b.deals, b.invoices, b.recurring, b.expenses, b.settle, b.statements, b.inbox, b.drafts,
	} {
		if err := step(); err != nil {
			return err
		}
	}
	return actions.ScanTodos(ctx, b.account, b.today)
}

func valid[T any](ctx context.Context, form T) (T, error) {
	return form, validateSampleForm(ctx, &form)
}

func validateSampleForm[T any](ctx context.Context, form *T, rules ...validation.FieldRules) error {
	failures, err := validation.Validate(ctx, form, rules...)
	if err == nil && len(failures) != 0 {
		return &web.InputError{Fields: failures}
	}
	return err
}

func sent[T any](value T) validation.Sometimes[T] {
	return validation.Sometimes[T]{Value: value, Present: true}
}

func dec(s string) numeric.Decimal { return numeric.MustParse(s) }

func line(name, quantity, unit, price, vat string) models.DocumentLine {
	return models.DocumentLine{Name: name, Quantity: dec(quantity), UnitName: unit, UnitPrice: dec(price), VatRate: dec(vat)}
}

func ico(base int) string {
	s := fmt.Sprintf("%07d", base)
	sum := 0
	for i, c := range s {
		sum += int(c-'0') * (8 - i)
	}
	return s + strconv.Itoa((11-sum%11)%10)
}

func (b *sampleBooks) chance(percent int) bool { return b.rand.IntN(100) < percent }

func (b *sampleBooks) between(low, high int) int { return low + b.rand.IntN(high-low+1) }

func (b *sampleBooks) monthStart(ago int) date.Date {
	return date.Date{Year: b.today.Year, Month: b.today.Month, Day: 1}.AddMonths(-ago)
}

func (b *sampleBooks) contacts() error {
	for i, c := range sampleCustomers {
		form := actions.ContactForm{
			Type: models.ContactCustomer, Name: c.name, Street: new(c.street), City: new(c.city), Zip: new(c.zip), Country: c.country,
			Email: new(c.email), Phone: new(c.phone), Due: new(c.due),
		}
		switch {
		case c.vatNo != "":
			form.VatNo = new(c.vatNo)
		case c.country == "CZ" && !c.person:
			code := ico(2400000 + 7919*i)
			form.Identities, form.VatNo = models.Identities{{Type: "cz-ico", Code: code}}, new("CZ"+code)
		}
		if c.person {
			form.FullName = new(c.name)
		}
		code := cmp.Or(c.currency, currency.CZK)
		if c.language != "" {
			form.Language = &c.language
		}
		if code != currency.CZK {
			form.Currency = new(code.String())
		}
		saved, err := b.saveContact(form)
		if err != nil {
			return err
		}
		contact := sampleContact{id: saved, currency: code, language: cmp.Or(c.language, models.LanguageCzech), reverse: c.vatNo != ""}
		b.customers = append(b.customers, contact)
		if c.key != "" {
			b.named[c.key] = contact
		}
	}
	b.suppliers = map[string]int64{}
	for i, s := range sampleSuppliers {
		code := ico(4600000 + 6151*i)
		id, err := b.saveContact(actions.ContactForm{
			Type: models.ContactSupplier, Name: s.name, Street: new(s.street), City: new(s.city), Zip: new(s.zip), Country: "CZ",
			Identities: models.Identities{{Type: "cz-ico", Code: code}}, VatNo: new("CZ" + code), Email: new(s.email),
		})
		if err != nil {
			return err
		}
		b.suppliers[s.key] = id
	}
	return nil
}

func (b *sampleBooks) saveContact(form actions.ContactForm) (int64, error) {
	if err := validateSampleForm(b.ctx, &form, form.RulesFor(b.ctx)...); err != nil {
		return 0, fmt.Errorf("contact %s: %w", form.Name, err)
	}
	c, err := actions.StoreContact(b.ctx, b.account, form)
	return c.ID, err
}

func (b *sampleBooks) ledgers() error {
	for _, l := range []struct {
		target *int64
		form   actions.BankAccountForm
	}{
		{&b.bank, actions.BankAccountForm{Name: "Fio běžný účet", Number: new("2801234578/2010"), Currency: currency.CZK.String(), IsDefault: true, InitialBalance: new(dec("184250.00"))}},
		{&b.eurBank, actions.BankAccountForm{Name: "Fio eurový účet", Number: new("2901234567/2010"), Currency: currency.EUR.String(), InitialBalance: new(dec("3120.00"))}},
	} {
		form, err := valid(b.ctx, l.form)
		if err != nil {
			return err
		}
		created, err := actions.CreateBankAccount(b.ctx, b.account, form)
		if err != nil {
			return err
		}
		*l.target = created.ID
	}
	company, err := actions.CompanyOf(b.ctx, b.account)
	if err != nil {
		return err
	}
	if err := actions.OpenCashRegister(b.ctx, company); err != nil {
		return err
	}
	cash, err := model.Query[models.BankAccount]().WhereEq("account_id", b.account).WhereEq("kind", models.BankAccountKindCash).First(b.ctx)
	if err != nil {
		return err
	}
	b.cash = cash.ID
	for _, id := range []int64{b.bank, b.eurBank, b.cash} {
		err := actions.UpdateLedgerAccount(b.ctx, b.account, id, actions.LedgerAccountForm{
			BalanceVisibility: validation.Sometimes[models.BalanceVisibility]{Value: models.BalanceEveryone, Present: true},
			ExpensePairing:    validation.Sometimes[bool]{Value: id != b.cash, Present: true},
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (b *sampleBooks) inventory() error {
	start := b.monthStart(sampleMonths)
	for _, item := range sampleItems {
		form := actions.InventoryItemForm{
			Kind: models.InventoryPriceList, Name: item.name, Sku: new(item.sku), UnitName: new(item.unit),
			RetailPrice: new(dec(item.price)), SupplyType: models.SupplyService, SuggestFor: models.SuggestForInvoices,
		}
		if item.stock != "" {
			form.Kind, form.SupplyType, form.SuggestFor = models.InventoryStock, models.SupplyGoods, models.SuggestForBoth
			form.PurchasePrice, form.MinQuantity, form.Quantity = new(dec(item.cost)), new(dec(item.min)), new(numeric.Decimal{})
		}
		if err := validateSampleForm(b.ctx, &form, form.RulesFor(b.account)...); err != nil {
			return fmt.Errorf("item %s: %w", item.name, err)
		}
		id, err := actions.StoreInventoryItem(b.ctx, b.account, form)
		if err != nil {
			return fmt.Errorf("item %s: %w", item.name, err)
		}
		b.items[item.sku] = id
		if item.stock == "" {
			continue
		}
		if err := b.move(id, start, item.stock, item.cost); err != nil {
			return err
		}
	}
	return nil
}

func (b *sampleBooks) restock(on date.Date, lines []models.DocumentLine) error {
	for _, l := range lines {
		if l.InventoryItemID == nil {
			continue
		}
		stock, err := db.Table("inventory_moves").WhereEq("inventory_item_id", *l.InventoryItemID).Sum[numeric.Decimal](b.ctx, "quantity")
		if err != nil {
			return err
		}
		for _, item := range sampleItems {
			if item.stock == "" || b.items[item.sku] != *l.InventoryItemID {
				continue
			}
			for lot := dec(item.stock); stock.Cmp(l.Quantity) < 0; stock = stock.Add(lot) {
				if err := b.move(*l.InventoryItemID, on.AddDays(-2), item.stock, item.cost); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (b *sampleBooks) move(item int64, on date.Date, quantity, price string) error {
	form, err := valid(b.ctx, actions.InventoryMoveForm{Direction: models.MoveIn, MovedOn: on, Quantity: dec(quantity), Price: sent(new(dec(price))), PrivateNote: sent(new("Naskladnění od dodavatele"))})
	if err != nil {
		return err
	}
	_, err = actions.StoreInventoryMove(b.ctx, b.account, item, form)
	return err
}

func (b *sampleBooks) itemLine(sku, quantity string) models.DocumentLine {
	for _, item := range sampleItems {
		if item.sku == sku {
			l := line(item.name, quantity, item.unit, item.price, item.vat)
			l.InventoryItemID = new(b.items[sku])
			return l
		}
	}
	panic("unknown item " + sku)
}

func (b *sampleBooks) deals() error {
	stages := []actions.DealStageForm{{Name: "Poptávka"}, {Name: "Nabídka odeslána"}, {Name: "Jednání"}, {Name: "Objednáno"}}
	form, err := valid(b.ctx, actions.DealFlowForm{Name: "Zakázky", Stages: stages})
	if err != nil {
		return err
	}
	if b.flow, err = actions.StoreDealFlow(b.ctx, b.account, form); err != nil {
		return err
	}
	if b.stages, err = db.Table("deal_stages").WhereEq("deal_flow_id", b.flow).OrderBy("position").Pluck[int64](b.ctx, "id"); err != nil {
		return err
	}
	for i, d := range sampleDeals {
		customer := b.customers[(i*7)%len(b.customers)]
		started := b.today.AddDays(-d.age)
		form, err := valid(b.ctx, actions.DealForm{
			ContactID: customer.id, Name: d.name, DealFlowID: b.flow, Amount: new(dec(d.amount)), StartDate: &started, Note: new(d.note),
		})
		if err != nil {
			return err
		}
		id, err := actions.StoreDeal(b.ctx, b.account, b.user, form)
		if err != nil {
			return fmt.Errorf("deal %s: %w", d.name, err)
		}
		if d.stage > 0 {
			if err := actions.MoveDealToStage(b.ctx, b.account, id, b.stages[d.stage]); err != nil {
				return err
			}
		}
		if err := b.estimate(customer, id, d, started); err != nil {
			return err
		}
		if d.status != models.DealOpen {
			if err := actions.CloseDeal(b.ctx, b.account, id, d.status); err != nil {
				return err
			}
			continue
		}
		step, err := valid(b.ctx, actions.DealStepForm{Name: "Zavolat a probrat připomínky k nabídce", DueOn: b.today.AddDays(5 - d.age%11), AssigneeID: &b.user})
		if err != nil {
			return err
		}
		if err := actions.StoreDealStep(b.ctx, b.account, b.user, id, step); err != nil {
			return err
		}
		note, err := valid(b.ctx, actions.DealNoteForm{Text: "Klient chce mít hotovo do konce čtvrtletí, rozpočet je pevný."})
		if err != nil {
			return err
		}
		if err := actions.StoreDealNote(b.ctx, b.account, id, note); err != nil {
			return err
		}
	}
	return nil
}

func (b *sampleBooks) estimate(customer sampleContact, deal int64, d sampleDeal, issued date.Date) error {
	expires := issued.AddDays(30)
	lines := []models.DocumentLine{b.itemLine("SVC-DESIGN", strconv.Itoa(8+len(d.name)%12)), b.itemLine("SVC-WEB", "1")}
	form, err := valid(b.ctx, actions.EstimateForm{
		Lines: priced(lines, customer.currency), IssuedOn: issued, ExpiresOn: validation.Sometimes[*date.Date]{Value: &expires, Present: true},
		ContactID: validation.Sometimes[*int64]{Value: &customer.id, Present: true}, Currency: customer.currency.String(), Language: customer.language,
		ExchangeRate: b.rate(customer.currency, issued), DealID: validation.Sometimes[*int64]{Value: &deal, Present: true},
		Note: validation.Sometimes[*string]{Value: new("Cena platí 30 dní od vystavení nabídky."), Present: true},
	})
	if err != nil {
		return err
	}
	id, err := actions.StoreEstimate(b.ctx, b.account, form)
	if err != nil {
		return fmt.Errorf("estimate for %s: %w", d.name, err)
	}
	if d.stage >= 1 || d.status != models.DealOpen {
		if err := actions.MarkEstimateSent(b.ctx, b.account, id); err != nil {
			return err
		}
	}
	switch {
	case d.status == models.DealLost:
		return actions.RejectEstimate(b.ctx, b.account, id)
	case d.status == models.DealWon && d.age > 45:
		on := issued.AddDays(20)
		b.sales = append(b.sales, sampleSale{on, lines, func() error {
			_, err := b.invoice(customer, on, lines, func(f *actions.InvoiceForm) { f.EstimateID = &id })
			return err
		}})
		return nil
	case d.status == models.DealWon || d.stage == 3:
		return actions.OrderEstimate(b.ctx, b.account, id)
	}
	return nil
}

func (b *sampleBooks) rate(code currency.Code, on date.Date) *numeric.Decimal {
	if code == currency.CZK {
		return nil
	}
	return new(dec("24.2").Add(numeric.FromInt(int64((on.Year*12 + int(on.Month)) % 9)).Mul(dec("0.115"))))
}

func priced(lines []models.DocumentLine, code currency.Code) []models.DocumentLine {
	lines = slices.Clone(lines)
	if code != currency.CZK {
		for i := range lines {
			lines[i].UnitPrice = lines[i].UnitPrice.Div(numeric.FromInt(25), 2)
		}
	}
	return lines
}

func (b *sampleBooks) invoice(customer sampleContact, issued date.Date, lines []models.DocumentLine, adjust func(*actions.InvoiceForm)) (int64, error) {
	form := actions.InvoiceForm{
		Lines: priced(lines, customer.currency), IssuedOn: issued, ContactID: validation.Sometimes[*int64]{Value: &customer.id, Present: true},
		Currency: customer.currency.String(), Language: customer.language, ExchangeRate: b.rate(customer.currency, issued),
	}
	if customer.currency == currency.EUR {
		form.BankAccountID = validation.Sometimes[*int64]{Value: &b.eurBank, Present: true}
	}
	if customer.reverse {
		form.TransferredTaxLiability, form.ReverseChargeCode = new(true), new(string(b.supplyCode(lines)))
		for i := range form.Lines {
			form.Lines[i].VatRate = numeric.Decimal{}
		}
	}
	if adjust != nil {
		adjust(&form)
	}
	form, err := valid(b.ctx, form)
	if err != nil {
		return 0, fmt.Errorf("invoice on %s: %w", issued, err)
	}
	id, err := actions.StoreInvoice(b.ctx, b.account, form)
	if err != nil {
		return 0, fmt.Errorf("invoice on %s: %w", issued, err)
	}
	return id, nil
}

func (b *sampleBooks) supplyCode(lines []models.DocumentLine) vat.SupplyCode {
	for _, l := range lines {
		for _, item := range sampleItems {
			if item.stock != "" && l.InventoryItemID != nil && b.items[item.sku] == *l.InventoryItemID {
				return vat.SupplyGoods
			}
		}
	}
	return vat.SupplyServices
}

func (b *sampleBooks) orderLines() []models.DocumentLine {
	var lines []models.DocumentLine
	switch b.rand.IntN(6) {
	case 0:
		lines = append(lines, b.itemLine("SVC-DESIGN", strconv.Itoa(b.between(4, 30))))
	case 1:
		lines = append(lines, b.itemLine("SVC-WEB", "1"), b.itemLine("SVC-DESIGN", strconv.Itoa(b.between(6, 16))))
	case 2:
		lines = append(lines, b.itemLine("SVC-PHOTO", strconv.Itoa(b.between(1, 3))), b.itemLine("SVC-RETOUCH", strconv.Itoa(b.between(10, 60))))
	case 3:
		lines = append(lines, b.itemLine("TSK-CARDS", strconv.Itoa(b.between(1, 6))), b.itemLine("TSK-FLYER", strconv.Itoa(b.between(2, 10)*100)))
	case 4:
		lines = append(lines, b.itemLine("TSK-POSTER", strconv.Itoa(b.between(5, 40))), b.itemLine("TSK-CALENDAR", strconv.Itoa(b.between(10, 80))))
	default:
		lines = append(lines, b.itemLine("SVC-CONSULT", strconv.Itoa(b.between(1, 6))), line("Workshop pro tým klienta včetně občerstvení", "1", "akce", strconv.Itoa(b.between(9, 18)*500), "21"))
	}
	if b.chance(20) {
		lines = append(lines, line("Doprava a instalace", "1", "", strconv.Itoa(b.between(4, 12)*100), "21"))
	}
	return lines
}

func (b *sampleBooks) invoices() error {
	for ago := sampleMonths - 1; ago >= 0; ago-- {
		start := b.monthStart(ago)
		count := b.between(5, 8)
		for range count {
			on := start.AddDays(b.rand.IntN(28))
			if on.After(b.today) {
				continue
			}
			customer := b.customers[b.rand.IntN(len(b.customers))]
			lines := b.orderLines()
			var adjust []func(*actions.InvoiceForm)
			if customer.currency == currency.CZK && b.chance(6) {
				lines = []models.DocumentLine{b.itemLine("SVC-WEB", "1"), b.itemLine("SVC-DESIGN", strconv.Itoa(b.between(4, 12)))}
				adjust = append(adjust, func(f *actions.InvoiceForm) { f.DocumentType = models.DocumentTypeProforma })
			}
			if b.chance(30) {
				tag := []string{"web", "tisk", "foto", "workshop"}[b.rand.IntN(4)]
				adjust = append(adjust, func(f *actions.InvoiceForm) { f.Tags = &[]string{tag} })
			}
			if customer.currency == currency.CZK && b.chance(8) {
				adjust = append(adjust, func(f *actions.InvoiceForm) { f.PaymentMethod = models.PaymentMethodCash })
			}
			b.sales = append(b.sales, sampleSale{on, lines, func() error {
				_, err := b.invoice(customer, on, lines, func(f *actions.InvoiceForm) {
					for _, a := range adjust {
						a(f)
					}
				})
				return err
			}})
		}
	}
	return nil
}

func (b *sampleBooks) recurring() error {
	for _, r := range sampleRetainers {
		customer := b.named[r.customer]
		form := actions.GeneratorForm{
			Name: r.name, Lines: []models.DocumentLine{line(r.line, "1", "měsíc", r.price, "21")}, ContactID: &customer.id,
			Recurring: new(true), StartOn: new(b.today.AddDays(1)), PeriodUnit: models.RecurrenceMonth, PeriodCount: new(cmp.Or(r.every, 1)), Due: new(14),
			SendEmail: new(false), Currency: currency.CZK.String(),
		}
		form, err := valid(b.ctx, form)
		if err != nil {
			return fmt.Errorf("generator %s: %w", r.name, err)
		}
		id, err := actions.StoreGenerator(b.ctx, b.account, form)
		if err != nil {
			return fmt.Errorf("generator %s: %w", r.name, err)
		}
		var end *date.Date
		if r.ended > 0 {
			end = new(b.monthStart(r.ended).AddDays(-1))
		}
		if err := b.backdate("generators", id, b.monthStart(r.started), end); err != nil {
			return err
		}
	}
	template, err := valid(b.ctx, actions.GeneratorForm{
		Name: "Šablona: tisk letáků A5", Lines: []models.DocumentLine{b.itemLine("TSK-FLYER", "500")}, Currency: currency.CZK.String(), Due: new(14),
	})
	if err != nil {
		return err
	}
	if _, err := actions.StoreGenerator(b.ctx, b.account, template); err != nil {
		return err
	}
	slices.SortStableFunc(b.sales, func(x, y sampleSale) int { return strings.Compare(x.on.String(), y.on.String()) })
	for _, sale := range b.sales {
		if _, err := actions.IssueDueInvoices(b.ctx, &sale.on); err != nil {
			return err
		}
		if err := b.restock(sale.on, sale.lines); err != nil {
			return err
		}
		if err := sale.sell(); err != nil {
			return err
		}
	}
	_, err = actions.IssueDueInvoices(b.ctx, &b.today)
	return err
}

func (b *sampleBooks) backdate(table string, id int64, start date.Date, end *date.Date) error {
	_, err := db.Table(table).WhereEq("id", id).Update(b.ctx, db.Values{"start_on": start, "next_occurrence_on": start, "end_on": end})
	return err
}

func (b *sampleBooks) expenses() error {
	for _, r := range sampleCosts {
		form := actions.ExpenseGeneratorForm{
			Name: r.name, ContactID: b.suppliers[r.supplier], StartOn: b.today.AddDays(1),
			Lines: []models.DocumentLine{line(r.line, "1", "měsíc", r.price, r.vat)}, Draft: new(false), PeriodUnit: models.RecurrenceMonth,
			PeriodCount: new(1), Due: new(10), Currency: currency.CZK.String(), Description: validation.Sometimes[*string]{Value: new(r.line), Present: true},
			Tags: []string{"provoz"},
		}
		form, err := valid(b.ctx, form)
		if err != nil {
			return fmt.Errorf("recurring expense %s: %w", r.name, err)
		}
		id, err := actions.StoreExpenseGenerator(b.ctx, b.account, form)
		if err != nil {
			return fmt.Errorf("recurring expense %s: %w", r.name, err)
		}
		if err := b.backdate("expense_generators", id, b.monthStart(sampleMonths-1).AddDays(r.day), nil); err != nil {
			return err
		}
	}
	number := 0
	var purchases []actions.ExpenseForm
	for ago := sampleMonths - 1; ago >= 0; ago-- {
		start := b.monthStart(ago)
		for _, p := range samplePurchases {
			if !b.chance(p.chance) {
				continue
			}
			on := start.AddDays(b.rand.IntN(27))
			if on.After(b.today) {
				continue
			}
			number++
			price := strconv.Itoa(b.between(p.low, p.high))
			form := actions.ExpenseForm{
				Lines: []models.DocumentLine{line(p.line, "1", "", price, p.vat)}, IssuedOn: on, ContactID: new(b.suppliers[p.supplier]),
				DocumentType: models.ExpenseTypeInvoice, TaxableFulfillmentDue: &on, DueOn: new(on.AddDays(14)), Currency: currency.CZK.String(),
				Description: validation.Sometimes[*string]{Value: new(p.line), Present: true}, Tags: new([]string{p.tag}),
				OriginalNumber:   validation.Sometimes[*string]{Value: new(fmt.Sprintf("FV%d%04d", on.Year, 311+number*7)), Present: true},
				PaymentReference: validation.Sometimes[*string]{Value: new(fmt.Sprintf("%d%04d", on.Year, 311+number*7)), Present: true},
				ReceivedOn:       validation.Sometimes[*date.Date]{Value: new(on.AddDays(2)), Present: true},
			}
			if p.cash {
				form.DocumentType, form.PaymentMethod, form.DueOn = models.ExpenseTypeBill, models.PaymentMethodCash, &on
				form.OriginalNumber, form.PaymentReference = validation.Sometimes[*string]{}, validation.Sometimes[*string]{}
			}
			purchases = append(purchases, form)
		}
	}
	slices.SortStableFunc(purchases, func(x, y actions.ExpenseForm) int { return strings.Compare(x.IssuedOn.String(), y.IssuedOn.String()) })
	for _, form := range purchases {
		if _, err := actions.CreateDueExpenses(b.ctx, &form.IssuedOn); err != nil {
			return err
		}
		form, err := valid(b.ctx, form)
		if err != nil {
			return fmt.Errorf("expense on %s: %w", form.IssuedOn, err)
		}
		if _, err := actions.StoreExpense(b.ctx, b.account, &b.user, form); err != nil {
			return fmt.Errorf("expense on %s: %w", form.IssuedOn, err)
		}
	}
	_, err := actions.CreateDueExpenses(b.ctx, &b.today)
	return err
}

func (b *sampleBooks) settle() error {
	invoices, err := model.Query[models.Invoice]().WhereEq("account_id", b.account).WhereEq("draft", false).OrderBy("issued_on").OrderBy("id").Get(b.ctx)
	if err != nil {
		return err
	}
	for _, i := range invoices {
		age := i.IssuedOn.DaysUntil(b.today)
		if age > 3 && b.chance(85) {
			if err := actions.MarkInvoiceSent(b.ctx, b.account, i.ID); err != nil {
				return fmt.Errorf("send %s: %w", *i.Number, err)
			}
		}
		fate := b.rand.IntN(100)
		switch {
		case age > 120 && fate < 3 && i.DocumentType == models.DocumentTypeProforma:
			if err := actions.CancelInvoice(b.ctx, b.account, i.ID); err != nil {
				return fmt.Errorf("cancel %s: %w", *i.Number, err)
			}
			continue
		case age > 150 && fate < 4:
			if err := actions.MarkInvoiceUncollectible(b.ctx, b.account, i.ID); err != nil {
				return fmt.Errorf("write off %s: %w", *i.Number, err)
			}
			continue
		case age > 60 && fate < 4, age <= 60 && fate < 25:
			continue
		}
		paid := i.DueOn.AddDays(b.between(-10, 9))
		if paid.Before(i.IssuedOn) {
			paid = i.IssuedOn.AddDays(1)
		}
		if !paid.Before(b.today) {
			continue
		}
		party := i.Client.V.Name
		if i.PaymentMethod == models.PaymentMethodCash {
			err := actions.RecordInvoicePayment(b.ctx, b.account, i.ID, actions.InvoicePaymentForm{
				PaidOn: validation.Sometimes[date.Date]{Value: i.IssuedOn, Present: true}, Amount: validation.Sometimes[numeric.Decimal]{Value: i.Remaining, Present: true},
				MarkAsPaid: new(true), BankAccountID: &b.cash,
			})
			if err != nil {
				return fmt.Errorf("cash for %s: %w", *i.Number, err)
			}
			continue
		}
		bank := b.bank
		if i.Currency == currency.EUR.String() {
			bank = b.eurBank
		}
		amount := i.Remaining
		if fate >= 90 && i.Currency == currency.CZK.String() && age > 20 {
			first := amount.Div(numeric.FromInt(2), 0).Round(-2)
			b.movements = append(b.movements, sampleMovement{bank: bank, on: paid, amount: first, reference: i.PaymentReference, party: party, note: "Částečná úhrada " + *i.Number, key: "inv-part-" + *i.Number, invoice: i.ID})
			if fate >= 96 || !paid.AddDays(21).Before(b.today) {
				continue
			}
			amount, paid = amount.Sub(first), paid.AddDays(21)
		}
		b.movements = append(b.movements, sampleMovement{bank: bank, on: paid, amount: amount, reference: i.PaymentReference, party: party, note: "Úhrada faktury " + *i.Number, key: "inv-" + *i.Number, invoice: i.ID})
		if age > 120 && fate >= 7 && fate < 10 && i.Currency == currency.CZK.String() && i.DocumentType == models.DocumentTypeInvoice {
			if err := b.complaint(i, paid.AddDays(14)); err != nil {
				return fmt.Errorf("complaint about %s: %w", *i.Number, err)
			}
		}
	}
	expenses, err := model.Query[models.Expense]().WhereEq("account_id", b.account).WhereEq("draft", false).OrderBy("issued_on").OrderBy("id").Get(b.ctx)
	if err != nil {
		return err
	}
	for _, e := range expenses {
		due := *e.DueOn
		if e.PaymentMethod == models.PaymentMethodCash {
			_, err := actions.RecordExpensePayment(b.ctx, b.account, e.ID, actions.ExpensePaymentForm{
				PaidOn: validation.Sometimes[date.Date]{Value: e.IssuedOn, Present: true}, Amount: validation.Sometimes[numeric.Decimal]{Value: e.Remaining, Present: true},
				MarkAsPaid: new(true), BankAccountID: &b.cash,
			})
			if err != nil {
				return fmt.Errorf("cash expense %d: %w", e.ID, err)
			}
			continue
		}
		paid := due.AddDays(-b.between(0, 6))
		if !paid.Before(b.today) || (due.DaysUntil(b.today) < 30 && b.chance(15)) {
			continue
		}
		name := ""
		if e.Supplier != nil {
			name = e.Supplier.V.Name
		}
		var reference *string
		if e.GeneratorID == nil {
			reference = e.PaymentReference
		}
		b.movements = append(b.movements, sampleMovement{bank: b.bank, on: paid, amount: e.Remaining.Neg(), reference: reference, party: name, note: actions.ValueOr(e.Description, "Platba dodavateli"), key: "exp-" + strconv.FormatInt(e.ID, 10), expense: e.ID})
	}
	for ago := sampleMonths - 1; ago >= 0; ago-- {
		on := b.monthStart(ago).AddMonths(1).AddDays(-1)
		if !on.Before(b.today) {
			on = b.today.AddDays(-1)
		}
		key := on.Format("2006-01")
		b.movements = append(b.movements,
			sampleMovement{bank: b.bank, on: on, amount: dec("-189.00"), party: "Fio banka", note: "Poplatek za vedení účtu", key: "fee-" + key, dismiss: ago > 1},
			sampleMovement{bank: b.bank, on: on.AddDays(-18), amount: dec("-78000.00"), party: "Zaměstnanci", note: "Výplata mezd a odvody", key: "pay-" + key, dismiss: true},
		)
		if on.Month%3 == 0 {
			b.movements = append(b.movements, sampleMovement{bank: b.bank, on: on.AddDays(-15), amount: dec("-18000.00"), reference: new(sampleIco), party: sampleTaxOffice, note: "Záloha na daň z příjmů", key: "tax-" + key, dismiss: ago > 0})
		}
	}
	if err := b.deposits(); err != nil {
		return err
	}
	b.movements = append(b.movements, sampleMovement{bank: b.bank, on: b.today.AddDays(-2), amount: dec("4840.00"), reference: new("777"), party: "Neznámý plátce", note: "Platba bez správného VS", key: "unknown-1"})
	return nil
}

func (b *sampleBooks) vatPayment(period date.Date) ([]sampleMovement, error) {
	paid := period.AddMonths(1).AddDays(21)
	if period.Before(b.monthStart(sampleMonths-1)) || !paid.Before(b.today) {
		return nil, nil
	}
	year, err := actions.VatYearOf(b.ctx, b.account, period.Year)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(year.Periods, func(p actions.VatPeriodSummary) bool { return p.Month != nil && *p.Month == int(period.Month) })
	if i < 0 {
		return nil, fmt.Errorf("no VAT period for %s", period)
	}
	key, summary := period.Format("2006-01"), year.Periods[i]
	var out []sampleMovement
	if summary.OwnTax.Sign() > 0 {
		out = append(out, sampleMovement{bank: b.bank, on: paid, amount: summary.OwnTax.Neg(), reference: new(sampleIco), party: sampleTaxOffice, note: "DPH za " + key, key: "vat-" + key, dismiss: period.Before(b.monthStart(1))})
	}
	if summary.ExcessDeduction.Sign() > 0 {
		out = append(out, sampleMovement{bank: b.bank, on: paid.AddDays(30), amount: summary.ExcessDeduction, reference: new(sampleIco), party: sampleTaxOffice, note: "Vrácení nadměrného odpočtu DPH za " + key, key: "vat-refund-" + key, dismiss: true})
	}
	return out, nil
}

func (b *sampleBooks) deposits() error {
	for ago := sampleMonths - 1; ago >= 0; ago-- {
		on := b.monthStart(ago).AddMonths(1).AddDays(-1)
		if !on.Before(b.today) {
			on = b.today.AddDays(-1)
		}
		balance, err := db.Table("bank_movements").WhereEq("bank_account_id", b.cash).WhereLe("paid_on", on).Sum[numeric.Decimal](b.ctx, "amount")
		if err != nil {
			return err
		}
		deposit := balance.Sub(numeric.FromInt(5000)).Div(numeric.FromInt(1000), 0).Mul(numeric.FromInt(1000))
		if deposit.Cmp(numeric.FromInt(10000)) < 0 {
			continue
		}
		form, err := valid(b.ctx, actions.MovementForm{PaidOn: on, Amount: deposit.Neg(), Note: new("Vklad hotovosti na běžný účet")})
		if err != nil {
			return err
		}
		if _, err := actions.StoreMovement(b.ctx, b.account, b.cash, form); err != nil {
			return err
		}
		b.movements = append(b.movements, sampleMovement{bank: b.bank, on: on, amount: deposit, party: sampleName, note: "Vklad hotovosti", key: "deposit-" + on.Format("2006-01"), dismiss: true})
	}
	return nil
}

func (b *sampleBooks) complaint(i models.Invoice, on date.Date) error {
	returned := i.Lines.V[0]
	returned.ID, returned.Quantity, returned.InventoryItemID = "", returned.Quantity.Neg(), nil
	form, err := valid(b.ctx, actions.InvoiceForm{
		DocumentType: models.DocumentTypeCorrection, CorrectedInvoiceID: &i.ID, IssuedOn: on, Lines: []models.DocumentLine{returned},
		Currency: i.Currency, Language: i.Language, ContactID: validation.Sometimes[*int64]{Value: i.ContactID, Present: true},
		TaxableFulfillmentDue: validation.Sometimes[*date.Date]{Value: &on, Present: true},
		Note:                  validation.Sometimes[*string]{Value: new("Dobropis na základě uznané reklamace."), Present: true},
	})
	if err != nil {
		return err
	}
	id, err := actions.StoreInvoice(b.ctx, b.account, form)
	if err != nil {
		return err
	}
	correction, err := actions.Find[models.Invoice](b.ctx, b.account, id)
	if err != nil {
		return err
	}
	b.movements = append(b.movements, sampleMovement{bank: b.bank, on: on.AddDays(5), amount: correction.Remaining, reference: correction.PaymentReference, party: i.Client.V.Name, note: "Vrácení peněz za reklamaci", key: "refund-" + *correction.Number, refund: id})
	return nil
}

func (b *sampleBooks) statements() error {
	slices.SortStableFunc(b.movements, func(x, y sampleMovement) int { return strings.Compare(x.on.String(), y.on.String()) })
	for _, bank := range []int64{b.bank, b.eurBank} {
		months := map[date.Date][]sampleMovement{}
		var order []date.Date
		add := func(m sampleMovement) {
			if m.bank != bank || m.on.After(b.today) {
				return
			}
			month := date.Date{Year: m.on.Year, Month: m.on.Month, Day: 1}
			if _, ok := months[month]; !ok {
				order = append(order, month)
			}
			months[month] = append(months[month], m)
		}
		for _, m := range b.movements {
			add(m)
		}
		for _, month := range order {
			if bank == b.bank {
				taxes, err := b.vatPayment(month.AddMonths(-1))
				if err != nil {
					return err
				}
				for _, m := range taxes {
					add(m)
				}
			}
			var csv strings.Builder
			csv.WriteString("Datum;Částka;VS;Protistrana;Zpráva;ID pohybu\n")
			for _, m := range months[month] {
				fmt.Fprintf(&csv, "%s;%s;%s;%s;%s;%s\n", m.on, m.amount, actions.ValueOr(m.reference, ""), m.party, m.note, m.key)
			}
			headers, _, err := statements.ParseCSV(csv.String())
			if err != nil {
				return err
			}
			name := "vypis-" + month.Format("2006-01") + ".csv"
			if _, err := actions.ImportStatementData(b.ctx, b.account, bank, name, []byte(csv.String()), statements.SuggestColumns(headers)); err != nil {
				return fmt.Errorf("statement %s: %w", name, err)
			}
			if err := b.pair(bank, months[month]); err != nil {
				return err
			}
		}
	}
	return nil
}

func (b *sampleBooks) pair(bank int64, movements []sampleMovement) error {
	for _, m := range movements {
		row, err := model.Query[models.BankMovement]().WhereEq("bank_account_id", bank).WhereEq("external_id", "csv:"+m.key).First(b.ctx)
		if err != nil {
			return fmt.Errorf("movement %s: %w", m.key, err)
		}
		if !row.Unpaired() {
			continue
		}
		switch {
		case m.invoice != 0:
			err = actions.PairMovement(b.ctx, b.account, row.ID, actions.PairingForm{InvoiceID: &m.invoice})
		case m.expense != 0:
			err = actions.PairMovement(b.ctx, b.account, row.ID, actions.PairingForm{ExpenseID: &m.expense})
		case m.refund != 0:
			err = actions.RecordInvoicePayment(b.ctx, b.account, m.refund, actions.InvoicePaymentForm{
				PaidOn: validation.Sometimes[date.Date]{Value: row.PaidOn, Present: true}, Amount: validation.Sometimes[numeric.Decimal]{Value: row.Amount, Present: true},
				MarkAsPaid: new(true), BankAccountID: &bank, BankMovementID: &row.ID,
			})
		case m.dismiss:
			err = actions.DismissMovement(b.ctx, b.account, row.ID)
		}
		if err != nil {
			return fmt.Errorf("pair %s: %w", m.key, err)
		}
	}
	return nil
}

func (b *sampleBooks) inbox() error {
	for i, name := range []string{"faktura-tiskarny-morava.pdf", "uctenka-kancelarske-potreby.pdf", "dobropis-papirnictvi-archa.pdf"} {
		id, err := actions.StoreInboxData(b.ctx, b.account, name, samplePDF(fmt.Sprintf("Doklad %d k zaúčtování", i+1)))
		if err != nil {
			return err
		}
		if i == 0 {
			if err := actions.UpdateInboxNote(b.ctx, b.account, id, validation.Sometimes[*string]{Value: new("Zkontrolovat počet kusů před zaúčtováním"), Present: true}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (b *sampleBooks) drafts() error {
	for _, pair := range [][2]string{{"garage", "optician"}, {"patisserie", "restaurant"}} {
		customer, prospect := b.named[pair[0]], b.named[pair[1]]
		if _, err := b.invoice(customer, b.today, b.orderLines(), func(f *actions.InvoiceForm) { f.Draft = new(true) }); err != nil {
			return err
		}
		expires := b.today.AddDays(30)
		form, err := valid(b.ctx, actions.EstimateForm{
			Lines: []models.DocumentLine{b.itemLine("SVC-WEB", "1")}, IssuedOn: b.today, Draft: new(true), Currency: currency.CZK.String(),
			ExpiresOn: validation.Sometimes[*date.Date]{Value: &expires, Present: true},
			ContactID: validation.Sometimes[*int64]{Value: &prospect.id, Present: true},
		})
		if err != nil {
			return err
		}
		if _, err := actions.StoreEstimate(b.ctx, b.account, form); err != nil {
			return err
		}
	}
	return nil
}

func pdfText(text string) string {
	var out strings.Builder
	for _, r := range norm.NFD.String(text) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case r == '(' || r == ')' || r == '\\':
			out.WriteRune('\\')
			out.WriteRune(r)
		case r > unicode.MaxASCII:
			out.WriteRune('?')
		default:
			out.WriteRune(r)
		}
	}
	return out.String()
}

func samplePDF(text string) []byte {
	stream := fmt.Sprintf("BT /F1 18 Tf 72 720 Td (%s) Tj ET", pdfText(text))
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	var pdf strings.Builder
	pdf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects))
	for i, o := range objects {
		offsets[i] = pdf.Len()
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, o := range offsets {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&pdf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return []byte(pdf.String())
}
