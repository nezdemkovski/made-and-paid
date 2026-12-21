package actions

import (
	"context"
	"net/url"

	"go.laravel.com/config"
	"go.laravel.com/urls"

	"app/support/network"
)

func publicAddress(ctx context.Context) *url.URL {
	address, err := url.Parse(config.From(ctx).App.URL)
	if err != nil || !network.PublicHost(address.Hostname()) {
		return nil
	}
	return address
}

func sharedRoute(ctx context.Context, name string, params ...any) (string, error) {
	link, err := urls.Route(ctx, name, params...)
	address := publicAddress(ctx)
	if err != nil || address == nil {
		return link, err
	}
	shared, err := url.Parse(link)
	if err != nil {
		return "", err
	}
	shared.Scheme, shared.Host = address.Scheme, address.Host
	return shared.String(), nil
}
