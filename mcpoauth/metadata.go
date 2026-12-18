package mcpoauth

import (
	"context"

	"authelia.com/provider/oauth2"

	"app/services"
)

type checkDocument struct{}

func (s store) ResolveClientIDMetadataDocumentClient(ctx context.Context, id string) (oauth2.Client, error) {
	check, _ := ctx.Value(checkDocument{}).(bool)
	if check {
		return s.clients.Discover(ctx, id, s.resource, services.From(ctx).FetchClientMetadata)
	}
	return s.clients.Document(ctx, id, s.resource)
}
