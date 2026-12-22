package languages

import (
	"context"

	"go.laravel.com/lang"
)

func In(ctx context.Context, tag Tag) context.Context {
	return lang.WithLocale(ctx, string(tag.Language().Tag))
}

func Of(ctx context.Context) Tag {
	return Tag(lang.Locale(ctx))
}

func Has(ctx context.Context, key string) bool {
	return lang.Get(ctx, key) != key
}

func ForCountry(ctx context.Context, key, country string, pairs ...any) string {
	if specific := key + "_" + country; Has(ctx, specific) {
		return lang.Get(ctx, specific, pairs...)
	}
	return lang.Get(ctx, key, pairs...)
}
