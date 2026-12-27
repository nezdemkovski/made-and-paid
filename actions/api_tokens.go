package actions

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/identity"
	"app/models"
	"app/support/apierr"
)

const apiTokenLifetime = 90 * 24 * time.Hour

const (
	APITokenCreated identity.EventKind = "api_token_created"
	APITokenRevoked identity.EventKind = "api_token_revoked"
)

var errAPITokenNotFound = apierr.NotFound("API_TOKEN_NOT_FOUND", "API token not found")

type APITokenForm struct {
	Name   string   `json:"name"`
	Scopes []string `json:"scopes"`
}

func (f *APITokenForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Scopes, rule.Required,
			rule.Each(rule.Required, rule.Distinct, rule.In(models.APIRead, models.APIWrite, models.APIWebhooks))),
	)
}

func CreateAPIToken(ctx context.Context, user *models.User, form APITokenForm) (*auth.NewAccessToken, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*auth.NewAccessToken, error) {
		token, err := auth.CreateToken(ctx, user, form.Name, auth.WithScopes(form.Scopes...), auth.ExpiresIn(apiTokenLifetime))
		if err != nil {
			return nil, err
		}
		return token, identity.Record(ctx, user.ID, APITokenCreated, "")
	})
}

func RevokeAPIToken(ctx context.Context, user *models.User, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Table("personal_access_tokens").WhereEq("user_id", user.ID).
			Select("id").LockForUpdate().Find[int64](ctx, id)
		if db.IsNotFound(err) {
			return errAPITokenNotFound
		}
		if err != nil {
			return err
		}
		token, err := auth.FindToken(ctx, user, id)
		if err != nil {
			return err
		}
		if err := token.Revoke(ctx); err != nil {
			return err
		}
		return identity.Record(ctx, user.ID, APITokenRevoked, "")
	})
}
