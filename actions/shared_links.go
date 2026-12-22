package actions

import (
	"context"
	"go.laravel.com/lang"
	"net/url"

	"go.laravel.com/config"
	"go.laravel.com/urls"

	"app/languages"
	"app/models"
	"app/support/network"
)

func publicAddress(ctx context.Context) *url.URL {
	address, err := url.Parse(config.From(ctx).App.URL)
	if err != nil || !network.PublicHost(address.Hostname()) {
		return nil
	}
	return address
}

func LinksWork(ctx context.Context) bool {
	return publicAddress(ctx) != nil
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

func emailedLink(ctx context.Context, language models.Language, name, token string) (string, error) {
	if !LinksWork(ctx) {
		return lang.Get(languages.In(ctx, language.Tag()), "emails.attached_pdf"), nil
	}
	return sharedRoute(ctx, name, "token", token)
}
