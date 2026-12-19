package registries

import (
	"context"
	"net/http"

	"app/models"
	"app/support/apierr"
)

type RegistryCompany struct {
	LegalForm  *string           `json:"legal_form"`
	Name       string            `json:"name"`
	Street     *string           `json:"street"`
	City       *string           `json:"city"`
	Zip        *string           `json:"zip"`
	Country    string            `json:"country"`
	Identities models.Identities `json:"identities"`
	VatNo      *string           `json:"vat_no"`
	VatPayer   bool              `json:"vat_payer"`
}

type RegistrySuggestion struct {
	Name         string `json:"name"`
	Registration string `json:"registration"`
	Address      string `json:"address"`
}

type Registry interface {
	Search(ctx context.Context, query string) ([]RegistrySuggestion, error)
	Lookup(ctx context.Context, registration string) (RegistryCompany, error)
}

var (
	ErrUnavailable        = apierr.New(http.StatusBadGateway, "REGISTRY_UNAVAILABLE", "The company registry is unavailable right now")
	ErrNotFound           = apierr.NotFound("REGISTRY_NOT_FOUND", "No company with this registration number in the registry")
	ErrInvalidID          = apierr.New(http.StatusUnprocessableEntity, "INVALID_REGISTRATION_NO", "Invalid registration number")
	ErrCountryUnsupported = apierr.New(http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED", "No company registry for this country")
)
