package mcpscope

import (
	"context"

	"app/models"
)

type Company struct {
	Membership models.Membership
	Name       string
	Country    string
	Scopes     []string
}

type companiesKey struct{}
type scopesKey struct{}

func WithCompanies(ctx context.Context, companies []Company) context.Context {
	return context.WithValue(ctx, companiesKey{}, companies)
}

func Companies(ctx context.Context) []Company {
	companies, _ := ctx.Value(companiesKey{}).([]Company)
	return companies
}

func WithScopes(ctx context.Context, scopes []string) context.Context {
	return context.WithValue(ctx, scopesKey{}, scopes)
}
