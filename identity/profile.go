package identity

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/toast"
)

type Profile struct {
	Name string `json:"name"`
}

func (f *Profile) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)))
}

func updateProfile(opts Options) web.Handler {
	return func(r *web.Request) *web.Response {
		form, err := r.Validate[Profile]()
		if err != nil {
			return web.Fail(err)
		}
		id := r.User[models.User]().ID
		if err := db.Transaction(r, func(ctx context.Context) error {
			return saveProfile(r.WithContext(ctx), opts, id, form.Name)
		}); err != nil {
			return web.Fail(err)
		}
		return web.RedirectRoute("user.show")
	}
}

func saveProfile(r *web.Request, opts Options, id int64, name string) error {
	if err := updateUser(r, id, db.Values{"name": name}); err != nil {
		return err
	}
	toast.Flash(r, "PROFILE_SAVED")
	if opts.SavedProfile != nil {
		return opts.SavedProfile(r, id)
	}
	return nil
}

func CreateUser(ctx context.Context, name, email, password string) (models.User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.User, error) {
		user := models.User{Name: name, Email: email, Password: hashed}
		if err := model.Create(ctx, &user); err != nil {
			return models.User{}, err
		}
		return user, Record(ctx, user.ID, UserCreated, "")
	})
}

func deleteUser(opts Options) web.Handler {
	return func(r *web.Request) *web.Response {
		id := r.User[models.User]().ID
		err := db.Transaction(r, func(ctx context.Context) error {
			if opts.DeletingUser != nil {
				if err := opts.DeletingUser(ctx, id); err != nil {
					return err
				}
			}
			return DeleteUser(ctx, id)
		})
		if err != nil {
			return web.Fail(err)
		}
		if err := auth.Logout(r); err != nil {
			return web.Fail(err)
		}
		inertia.ClearHistory(r)
		toast.Flash(r, "USER_DELETED")
		return web.RedirectRoute("login")
	}
}

func DeleteUser(ctx context.Context, id int64) error {
	if _, err := db.Table(sessionsTable).WhereEq("user_id", id).Delete(ctx); err != nil {
		return err
	}
	_, err := model.Query[models.User]().WhereEq("id", id).Delete(ctx)
	return err
}
