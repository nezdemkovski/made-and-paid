package identity

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

var ErrAlreadyInstalled = errors.New("this installation already has users")

func RequireEmptyInstallation(ctx context.Context) error {
	exists, err := model.Query[models.User]().Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		return ErrAlreadyInstalled
	}
	return nil
}

func NeedsSetup(ctx context.Context) (bool, error) {
	s := services.From(ctx)
	if s.SetupPassword == "" || s.AllowSignUp {
		return false, nil
	}
	err := RequireEmptyInstallation(ctx)
	if errors.Is(err, ErrAlreadyInstalled) {
		return false, nil
	}
	return err == nil, err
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
