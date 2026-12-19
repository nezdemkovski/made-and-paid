package actions

import (
	"cmp"
	"context"
	"crypto/rand"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/models"
	"app/support/apierr"
	"app/support/feeds"
)

const feedSize = 15

var errFeedNotFound = apierr.NotFound("FEED_NOT_FOUND", "Feed not found")

type FeedName string

const (
	FeedEvents FeedName = "events.rss"
	FeedTodos  FeedName = "todos.rss"
)

func Feed(ctx context.Context, name FeedName, token string) (string, error) {
	switch name {
	case FeedEvents:
		return EventsFeed(ctx, token)
	case FeedTodos:
		return TodosFeed(ctx, token)
	}
	return "", errFeedNotFound
}

type FeedLinks struct {
	Events string `json:"events"`
	Todos  string `json:"todos"`
}

func CurrentFeedLinks(ctx context.Context) (FeedLinks, error) {
	m, _ := models.CurrentMembership(ctx)
	return FeedLinksOf(ctx, m)
}

func FeedLinksOf(ctx context.Context, m models.Membership) (FeedLinks, error) {
	feed, _, err := model.FirstOrCreate[models.FeedToken](ctx, db.Values{"membership_id": m.ID}, db.Values{"account_id": m.AccountID, "token": rand.Text()})
	if err != nil {
		return FeedLinks{}, err
	}
	events, err := urls.Route(ctx, "public-feeds.show", "feed", string(FeedEvents), "token", feed.Token)
	if err != nil {
		return FeedLinks{}, err
	}
	todos, err := urls.Route(ctx, "public-feeds.show", "feed", string(FeedTodos), "token", feed.Token)
	return FeedLinks{Events: events, Todos: todos}, err
}

type feedReader struct {
	models.Membership
	Language *models.Language
}

func feedMember(ctx context.Context, token string) (feedReader, error) {
	m, err := db.SelectOne[feedReader](ctx, `select m.*, p.language from feed_tokens f join memberships m on m.id=f.membership_id and m.account_id=f.account_id
		left join user_preferences p on p.user_id=m.user_id
		where f.token=? and m.user_id is not null and m.accepted_at is not null`, token)
	if db.IsNotFound(err) || token == "" {
		return m, errFeedNotFound
	}
	return m, err
}

func EventsFeed(ctx context.Context, token string) (string, error) {
	m, err := feedMember(ctx, token)
	if err != nil {
		return "", err
	}
	if ctx, err = EnterAccount(ctx, m.Membership); err != nil {
		return "", err
	}
	accountID := m.AccountID
	events, err := eventQuery(ctx, accountID, EventFilter{}).Limit(feedSize).Get[models.EventView](ctx)
	if err != nil {
		return "", err
	}
	home, err := urls.Route(ctx, "events.index")
	if err != nil {
		return "", err
	}
	local := CountryCurrency(currentCountry(ctx))
	locale := notificationLocale(ValueOr(m.Language, models.LanguageEnglish))
	items := make([]feeds.Item, 0, len(events))
	for _, e := range events {
		link, err := feedLink(ctx, e.InvoiceID, e.ExpenseID, e.ContactID, "events.index")
		if err != nil {
			return "", err
		}
		description := locale.EventText(e.Name, e.Detail, cmp.Or(ValueOr(e.DocumentCurrency, ""), local))
		if e.ContactName != nil {
			description += " – " + *e.ContactName
		}
		if e.DocumentTotal != nil {
			description += locale.Text(" – na ", " – ", " – ") + locale.Money(*e.DocumentTotal, ValueOr(e.DocumentCurrency, ""))
		}
		items = append(items, feeds.Item{
			Title: cmp.Or(ValueOr(e.InvoiceNumber, ""), ValueOr(e.ExpenseNumber, ""), "Made & Paid"), Description: description,
			Link: link, GUID: home + "#" + strconv.FormatInt(e.ID, 10), At: e.CreatedAt,
		})
	}
	return locale.RSS(home, locale.Text("Poslední události", "Recent events", "Letzte Ereignisse"), items)
}

func TodosFeed(ctx context.Context, token string) (string, error) {
	m, err := feedMember(ctx, token)
	if err != nil {
		return "", err
	}
	accountID := m.AccountID
	if ctx, err = EnterAccount(ctx, m.Membership); err != nil {
		return "", err
	}
	todos, err := TodosOf(ctx, accountID, TodoQuery{})
	if err != nil {
		return "", err
	}
	home, err := urls.Route(ctx, "todos.index")
	if err != nil {
		return "", err
	}
	locale := notificationLocale(ValueOr(m.Language, models.LanguageEnglish))
	items := make([]feeds.Item, 0, feedSize)
	for _, t := range todos[:min(len(todos), feedSize)] {
		link, err := feedLink(ctx, t.InvoiceID, t.ExpenseID, nil, "todos.index")
		if t.DealID != nil {
			link, err = urls.Route(ctx, "deals.show", "deal", *t.DealID)
		}
		if err != nil {
			return "", err
		}
		items = append(items, feeds.Item{
			Title: cmp.Or(ValueOr(t.InvoiceNumber, ""), ValueOr(t.ExpenseNumber, ""), "Made & Paid"), Description: locale.TodoText(feedTodo(t)),
			Link: link, GUID: home + "#" + strconv.FormatInt(t.ID, 10), At: t.CreatedAt,
		})
	}
	return locale.RSS(home, locale.Text("Poslední důležité události", "Recent tasks", "Aktuelle Aufgaben"), items)
}

func feedLink(ctx context.Context, invoiceID, expenseID, contactID *int64, fallback string) (string, error) {
	switch {
	case invoiceID != nil:
		return urls.Route(ctx, "invoices.show", "invoice", *invoiceID)
	case expenseID != nil:
		return urls.Route(ctx, "expenses.show", "expense", *expenseID)
	case contactID != nil:
		return urls.Route(ctx, "contacts.show", "contact", *contactID)
	}
	return urls.Route(ctx, fallback)
}

func feedTodo(t TodoView) feeds.Todo {
	out := feeds.Todo{
		Kind: t.Kind, InvoiceNumber: ValueOr(t.InvoiceNumber, ""), ExpenseNumber: ValueOr(t.ExpenseNumber, ""), Counterparty: ValueOr(t.Counterparty, ""),
		DueOn: t.DueOn, Amount: t.Amount, Currency: ValueOr(t.Currency, ""), ExpenseGeneratorName: ValueOr(t.ExpenseGeneratorName, ""),
		DealName: ValueOr(t.DealName, ""), StepName: ValueOr(t.StepName, ""),
	}
	if t.CreatedAs != nil {
		out.CreatedAs = *t.CreatedAs
	}
	if m := t.Movement; m != nil {
		out.Movement = &feeds.Movement{
			Amount: m.Amount, Currency: m.Currency, Counterparty: ValueOr(m.Counterparty, ""), PaidOn: m.PaidOn, PaymentReference: ValueOr(m.PaymentReference, ""),
		}
	}
	return out
}
