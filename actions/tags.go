package actions

import (
	"context"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
)

const (
	MaxDocumentTags  = 20
	TagNameMaxLength = 50
)

var (
	ErrTagNotFound = apierr.NotFound("TAG_NOT_FOUND", "Tag not found")
	errTagExists   = apierr.Conflict("TAG_EXISTS", "A tag of that name already exists").On("name")
	spaces         = regexp.MustCompile(`\s+`)
)

type TagForm struct {
	Name  string `json:"name"`
	Color string `json:"color,omitempty" transform:"uppercase"`
}

func (f *TagForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(TagNameMaxLength)),
		rule.Field(&f.Color, rule.In(models.TagColors...)),
	)
}

type DocumentTagsForm struct {
	Tags []string `json:"tags"`
}

func (f *DocumentTagsForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Tags, rule.Max(MaxDocumentTags), rule.Each(rule.Max(TagNameMaxLength))))
}

type TagDocuments struct {
	table  string
	column string
}

var (
	invoiceTags  = TagDocuments{"invoice_tag", "invoice_id"}
	estimateTags = TagDocuments{"estimate_tag", "estimate_id"}
	expenseTags  = TagDocuments{"expense_tag", "expense_id"}
)

func TagsOf(ctx context.Context, accountID int64) ([]models.TagRef, error) {
	return accountTags(accountID).Get[models.TagRef](ctx)
}

func TagUsagesOf(ctx context.Context, accountID int64) ([]models.TagUsage, error) {
	return accountTags(accountID).
		SelectSub(taggedCount(invoiceTags), "invoice_count").
		SelectSub(taggedCount(expenseTags), "expense_count").
		Get[models.TagUsage](ctx)
}

func accountTags(accountID int64) *db.Query {
	return db.Table("tags").Select("tags.id", "tags.name", "tags.color").
		WhereEq("tags.account_id", accountID).OrderByRaw("lower(tags.name)").OrderBy("tags.id")
}

func taggedCount(d TagDocuments) *db.Query {
	return db.Table(d.table).SelectRaw("count(*)").WhereColumn(d.table+".tag_id", "=", "tags.id")
}

func StoreTag(ctx context.Context, accountID int64, f TagForm) (models.Tag, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Tag, error) {
		if err := lockTags(ctx, accountID); err != nil {
			return models.Tag{}, err
		}
		name := cleanTagName(f.Name)
		if err := assertFreeTagName(ctx, accountID, name, 0); err != nil {
			return models.Tag{}, err
		}
		color := f.Color
		if color == "" {
			next, err := nextTagColor(ctx, accountID)
			if err != nil {
				return models.Tag{}, err
			}
			color = next
		}
		t := models.Tag{AccountID: accountID, Name: name, Color: color}
		err := model.Create(ctx, &t)
		return t, err
	})
}

func UpdateTag(ctx context.Context, accountID, id int64, f TagForm) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockTags(ctx, accountID); err != nil {
			return err
		}
		t, err := Find[models.Tag](ctx, accountID, id)
		if err != nil {
			return err
		}
		name := cleanTagName(f.Name)
		if err := assertFreeTagName(ctx, accountID, name, t.ID); err != nil {
			return err
		}
		values := db.Values{"name": name}
		if f.Color != "" {
			values["color"] = f.Color
		}
		err = model.Update(ctx, &t, values)
		return err
	})
}

func DeleteTag(ctx context.Context, accountID, id int64) error {
	t, err := Find[models.Tag](ctx, accountID, id)
	if err != nil {
		return err
	}
	err = model.Delete(ctx, &t)
	return err
}

func SetInvoiceTags(ctx context.Context, accountID, id int64, names []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := Find[models.Invoice](ctx, accountID, id); err != nil {
			return err
		}
		if err := setTags(ctx, accountID, invoiceTags, id, &names); err != nil {
			return err
		}
		return LogEvent(ctx, accountID, models.EventInvoiceUpdated, EventRefs{InvoiceID: &id})
	})
}

func SetEstimateTags(ctx context.Context, accountID, id int64, names []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := Find[models.Estimate](ctx, accountID, id); err != nil {
			return err
		}
		return setTags(ctx, accountID, estimateTags, id, &names)
	})
}

func SetExpenseTags(ctx context.Context, accountID, id int64, names []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := Find[models.Expense](ctx, accountID, id); err != nil {
			return err
		}
		if err := setTags(ctx, accountID, expenseTags, id, &names); err != nil {
			return err
		}
		return LogEvent(ctx, accountID, models.EventExpenseUpdated, EventRefs{ExpenseID: &id})
	})
}

const (
	InvoiceTagged  = "exists (select 1 from invoice_tag dt where dt.invoice_id = invoices.id and dt.tag_id in (?))"
	EstimateTagged = "exists (select 1 from estimate_tag dt where dt.estimate_id = estimates.id and dt.tag_id in (?))"
	ExpenseTagged  = "exists (select 1 from expense_tag dt where dt.expense_id = expenses.id and dt.tag_id in (?))"
)

func tagRefs(tags []models.Tag) []models.TagRef {
	refs := make([]models.TagRef, len(tags))
	for i, tag := range tags {
		refs[i] = tag.Ref()
	}
	return refs
}

func tagNames(tags []models.TagRef) []string {
	names := make([]string, 0, len(tags))
	for _, t := range tags {
		names = append(names, t.Name)
	}
	return names
}

func CleanTagNames(names []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, n := range names {
		n = cleanTagName(n)
		key := strings.ToLower(n)
		if n == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, n)
	}
	return out
}

func setTags(ctx context.Context, accountID int64, d TagDocuments, id int64, names *[]string) error {
	if names == nil {
		return nil
	}
	tags, err := resolveTags(ctx, accountID, *names)
	if err != nil {
		return err
	}
	if _, err := db.Table(d.table).WhereEq(d.column, id).Delete(ctx); err != nil {
		return err
	}
	rows := make([]db.Values, len(tags))
	for position, t := range tags {
		rows[position] = db.Values{d.column: id, "tag_id": t.ID, "position": position}
	}
	return db.Table(d.table).Insert(ctx, rows...)
}

func resolveTags(ctx context.Context, accountID int64, names []string) ([]models.Tag, error) {
	wanted := CleanTagNames(names)
	if len(wanted) == 0 {
		return nil, nil
	}
	if err := lockTags(ctx, accountID); err != nil {
		return nil, err
	}
	lower := make([]string, 0, len(wanted))
	for _, n := range wanted {
		lower = append(lower, strings.ToLower(n))
	}
	existing, err := model.Query[models.Tag]().WhereEq("account_id", accountID).WhereRaw("lower(name) = any(?)", lower).Get(ctx)
	if err != nil {
		return nil, err
	}
	byName := map[string]models.Tag{}
	for _, t := range existing {
		byName[strings.ToLower(t.Name)] = t
	}
	out := make([]models.Tag, 0, len(wanted))
	for _, name := range wanted {
		t, ok := byName[strings.ToLower(name)]
		if !ok {
			color, err := nextTagColor(ctx, accountID)
			if err != nil {
				return nil, err
			}
			t = models.Tag{AccountID: accountID, Name: name, Color: color}
			if err := model.Create(ctx, &t); err != nil {
				return nil, err
			}
		}
		out = append(out, t)
	}
	return out, nil
}

func lockTags(ctx context.Context, accountID int64) error {
	_, err := model.Query[models.Account]().WhereEq("id", accountID).LockForUpdate().First(ctx)
	return err
}

func assertFreeTagName(ctx context.Context, accountID int64, name string, except int64) error {
	taken, err := model.Query[models.Tag]().WhereEq("account_id", accountID).WhereRaw("lower(name) = lower(?)", name).WhereNe("id", except).Exists(ctx)
	return errIf(err, taken, errTagExists)
}

func nextTagColor(ctx context.Context, accountID int64) (string, error) {
	n, err := model.Query[models.Tag]().WhereEq("account_id", accountID).Count(ctx)
	return models.TagColors[n%len(models.TagColors)], err
}

func cleanTagName(name string) string {
	return spaces.ReplaceAllString(strings.TrimSpace(name), " ")
}
