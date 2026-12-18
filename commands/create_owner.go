package commands

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/identity"
	"app/models"
)

type CreateOwner struct{}

func (*CreateOwner) Name() string { return "owner:create" }
func (*CreateOwner) Description() string {
	return "Create the first user and their company on an empty installation"
}

func requireEmptyInstallation(ctx context.Context) error {
	exists, err := model.Query[models.User]().Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("this installation already has users")
	}
	return nil
}

func (*CreateOwner) Run(ctx context.Context, out *console.Console) error {
	if err := requireEmptyInstallation(ctx); err != nil {
		return err
	}
	var form identity.SignUp
	var err error
	form.Name, err = out.Ask(ctx, "Full name", console.Required())
	if err != nil {
		return err
	}
	form.Name = strings.TrimSpace(form.Name)
	form.Email, err = out.Ask(ctx, "Email", console.Required())
	if err != nil {
		return err
	}
	form.Email = strings.ToLower(strings.TrimSpace(form.Email))
	form.Country, err = out.Ask(ctx, "Company country code", console.Required())
	if err != nil {
		return err
	}
	form.Country = strings.ToUpper(strings.TrimSpace(form.Country))
	defaults, ok := models.CompanyDefaults[form.Country]
	if !ok {
		return errors.New("enter a two-letter company country code")
	}
	if defaults.ConfirmCurrency {
		form.LocalCurrency, err = out.Ask(ctx, "Confirm accounting currency by typing "+defaults.LocalCurrency, console.Required())
		if err != nil {
			return err
		}
		form.LocalCurrency = strings.ToUpper(strings.TrimSpace(form.LocalCurrency))
	}
	form.Password, err = out.Secret(ctx, "Password", console.Required())
	if err != nil {
		return err
	}
	failed, err := validation.Validate(ctx, &form)
	if err != nil {
		return err
	}
	for field, messages := range failed.All() {
		return fmt.Errorf("%s: %s", field, strings.Join(messages, " "))
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "lock table users in share row exclusive mode"); err != nil {
			return err
		}
		if err := requireEmptyInstallation(ctx); err != nil {
			return err
		}
		_, err := identity.RegisterUser(ctx, form)
		return err
	})
	if err != nil {
		return err
	}
	out.Success("Owner created. Sign in with your email and password.")
	return nil
}
