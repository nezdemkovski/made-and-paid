package identity

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrAlreadyInstalled = errors.New("this installation already has users")

func NeedsSetup(ctx context.Context) (bool, error) {
	exists, err := model.Query[models.User]().Exists(ctx)
	return !exists, err
}

func RequireEmptyInstallation(ctx context.Context) error {
	empty, err := NeedsSetup(ctx)
	if err != nil {
		return err
	}
	if !empty {
		return ErrAlreadyInstalled
	}
	return nil
}

func CreateOwner(parent context.Context, form SignUp) (models.User, error) {
	var user models.User
	err := db.Transaction(parent, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "lock table users in share row exclusive mode"); err != nil {
			return err
		}
		if err := RequireEmptyInstallation(ctx); err != nil {
			return err
		}
		var err error
		user, err = RegisterUser(ctx, form)
		return err
	})
	return user, err
}
