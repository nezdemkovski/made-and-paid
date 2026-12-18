package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

func DealFlowCountOf(ctx context.Context, accountID int64) (int, error) {
	return model.Query[models.DealFlow]().Scope(models.InAccount[models.DealFlow](accountID)).Count(ctx)
}

func ContactCountOf(ctx context.Context, accountID int64) (int, error) {
	return model.Query[models.Contact]().Scope(models.InAccount[models.Contact](accountID)).Count(ctx)
}
