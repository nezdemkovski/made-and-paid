package actions

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func EnterAccount(ctx context.Context, membership models.Membership) (context.Context, error) {
	return WithAccountLocation(models.WithMembership(ctx, membership), membership.AccountID)
}

type actorKey struct{ accountID int64 }

func EnterAccountAs(ctx context.Context, m models.Membership, user *models.User) (context.Context, error) {
	kind := models.EventActorMember
	if auth.CurrentToken(ctx) != nil {
		kind = models.EventActorAPI
	}
	actor := models.EventActor{Kind: kind, MembershipID: m.ID, Name: user.Name}
	return EnterAccount(context.WithValue(ctx, actorKey{m.AccountID}, actor), m)
}

func eventActor(ctx context.Context, accountID int64) models.EventActor {
	if actor, ok := ctx.Value(actorKey{accountID}).(models.EventActor); ok {
		return actor
	}
	return models.EventActor{Kind: models.EventActorSystem}
}
