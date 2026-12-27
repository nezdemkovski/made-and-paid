package actions

import (
	"context"

	"app/models"
)

func EnterAccount(ctx context.Context, membership models.Membership) (context.Context, error) {
	return WithAccountLocation(models.WithMembership(ctx, membership), membership.AccountID)
}

type apiCredentialKey struct{}

func WithAPICredential(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, apiCredentialKey{}, id)
}

func APICredentialID(ctx context.Context) int64 {
	id, _ := ctx.Value(apiCredentialKey{}).(int64)
	return id
}

type actorKey struct{ accountID int64 }

func EnterAccountAs(ctx context.Context, m models.Membership, user *models.User) (context.Context, error) {
	kind := models.EventActorMember
	if APICredentialID(ctx) != 0 {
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
