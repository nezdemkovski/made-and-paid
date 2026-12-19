package actions

import (
	"app/lang"

	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/identity"
	"app/models"
	"app/support/feeds"
)

const (
	MonthlySummaryOn  identity.EventKind = "monthly_summary_on"
	MonthlySummaryOff identity.EventKind = "monthly_summary_off"
)

type UserPreferences struct {
	InterfaceLanguage *models.InterfaceLanguage `json:"interface_language"`
	Language          models.Language           `json:"language"`
	AppTheme          models.AppTheme           `json:"app_theme"`
	MonthlySummary    bool                      `json:"monthly_summary"`
}

func PreferencesOf(ctx context.Context, userID int64) (models.Preferences, error) {
	row, _, err := model.FirstOrCreate[models.Preferences](ctx, db.Values{"user_id": userID}, db.Values{"app_theme": models.AppThemeAuto, "monthly_summary": true})
	return row, err
}

func SetMonthlySummary(ctx context.Context, userID int64, on bool) (bool, error) {
	p, err := PreferencesOf(ctx, userID)
	if err != nil || p.MonthlySummary == on {
		return false, err
	}
	kind := MonthlySummaryOff
	if on {
		kind = MonthlySummaryOn
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, &p, db.Values{"monthly_summary": on}); err != nil {
			return err
		}
		return identity.Record(ctx, userID, kind, "")
	})
	return err == nil, err
}

func PreferencesView(p models.Preferences) UserPreferences {
	return UserPreferences{InterfaceLanguage: p.InterfaceLanguage, Language: p.Language, AppTheme: p.AppTheme, MonthlySummary: p.MonthlySummary}
}

func CurrentPreferences(ctx context.Context) (*UserPreferences, error) {
	user := models.CurrentUser(ctx)
	if user == nil {
		return nil, nil
	}
	p, err := PreferencesOf(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	view := PreferencesView(p)
	return &view, nil
}

type PreferencesForm struct {
	InterfaceLanguage validation.Sometimes[models.InterfaceLanguage] `json:"interface_language"`
	Language          validation.Sometimes[models.Language]          `json:"language"`
	AppTheme          validation.Sometimes[models.AppTheme]          `json:"app_theme"`
}

func (f *PreferencesForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.InterfaceLanguage, rule.Required, rule.In(models.InterfaceLanguages...)),
		rule.Field(&f.Language, rule.Required, rule.In(communicationLanguages()...)),
		rule.Field(&f.AppTheme, rule.Required, rule.In(models.AppThemes...)),
	)
}

func UpdatePreferences(ctx context.Context, userID int64, form PreferencesForm) error {
	p, err := PreferencesOf(ctx, userID)
	if err != nil {
		return err
	}
	return model.Update(ctx, &p, db.Values{"app_theme": form.AppTheme, "language": form.Language, "interface_language": form.InterfaceLanguage})
}

type noticeLanguageKey struct{}

func WithNoticeLanguage(ctx context.Context, language models.Language) context.Context {
	return context.WithValue(ctx, noticeLanguageKey{}, language)
}

func communicationLanguages() []models.Language {
	var out []models.Language
	for _, tag := range lang.Communication() {
		out = append(out, models.Language(tag))
	}
	return out
}

func noticeLanguage(ctx context.Context) lang.Tag {
	language, _ := ctx.Value(noticeLanguageKey{}).(models.Language)
	return readerLanguage(language)
}

func readerLanguage(language models.Language) lang.Tag {
	if _, ok := lang.Lookup(language.Tag()); ok {
		return language.Tag()
	}
	return lang.English
}

func noticeLocale(ctx context.Context) feeds.Locale {
	language, _ := ctx.Value(noticeLanguageKey{}).(models.Language)
	return notificationLocale(language)
}

func notificationLocale(language models.Language) feeds.Locale {
	switch language {
	case models.LanguageCzech:
		return feeds.Czech
	case models.LanguageGerman:
		return feeds.German
	}
	return feeds.English
}

func withPersonalLanguage(ctx context.Context) (context.Context, error) {
	p, err := CurrentPreferences(ctx)
	if err != nil || p == nil {
		return ctx, err
	}
	return WithNoticeLanguage(ctx, p.Language), nil
}
