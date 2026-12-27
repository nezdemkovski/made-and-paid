package identity

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/toast"
)

func updateCredentials(opts Options) web.Handler {
	return func(r *web.Request) *web.Response {
		user := r.User[models.User]()
		var form struct {
			Name            validation.Sometimes[string] `json:"name"`
			CurrentPassword string                       `json:"current_password"`
			Email           string                       `json:"email,omitempty" transform:"lowercase"`
			Password        string                       `json:"password,omitempty"`
		}
		err := r.ValidateInto(&form,
			rule.Field(&form.Name, rule.Required, rule.Max(255)),
			rule.Field(&form.CurrentPassword, rule.Required, auth.CurrentPassword),
			rule.Field(&form.Email, rule.Email, model.Unique[models.User]().Ignore(user)),
			rule.Field(&form.Password, rule.Min(MinPasswordLength), hash.Password).Label("validation.fields.new_password"),
		)
		if err != nil {
			return web.Fail(err)
		}
		emailChanges := form.Email != "" && form.Email != user.Email
		if !emailChanges && form.Password == "" {
			return web.Invalid("email", lang.Get(r, "validation.new_email_or_password"))
		}
		err = db.Transaction(r, func(ctx context.Context) error {
			tx := r.WithContext(ctx)
			if name, ok := form.Name.Get(); ok {
				if err := saveProfile(tx, opts, user.ID, name); err != nil {
					return err
				}
			}
			if emailChanges {
				if err := updateUser(tx, user.ID, db.Values{"email": form.Email, "email_verified_at": nil}); err != nil {
					return err
				}
				if opts.ChangedEmail != nil {
					if err := opts.ChangedEmail(ctx, user.ID, form.Email); err != nil {
						return err
					}
				}
				if err := Record(tx, user.ID, EmailChanged, form.Email); err != nil {
					return err
				}
			}
			if form.Password == "" {
				return nil
			}
			if err := Record(tx, user.ID, PasswordChanged, ""); err != nil {
				return err
			}
			return auth.UpdatePassword(tx, form.Password)
		})
		if err != nil {
			return web.Fail(err)
		}
		toast.Flash(r, "LOGIN_DETAILS_SAVED")
		return web.RedirectRoute("user.show")
	}
}
