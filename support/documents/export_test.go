package documents

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/invopop/gobl/schema"

	"app/support/money"
	taxdocs "app/support/tax/documents"
)

type Request struct {
	Invoice      json.RawMessage `json:"invoice"`
	RoundTotal   bool            `json:"round_total"`
	UnitNames    []string        `json:"unit_names"`
	ExchangeRate string          `json:"exchange_rate"`
	Validate     bool            `json:"validate"`
}

func NewRequest(ctx context.Context, c Calculation) (Request, error) {
	inv, err := toGobl(ctx, c)
	if err != nil {
		return Request{}, err
	}
	data, err := json.Marshal(inv)
	if err != nil {
		return Request{}, fmt.Errorf("documents: gobl invoice: %w", err)
	}
	invoice, err := schema.Insert(schema.Lookup(inv), data)
	if err != nil {
		return Request{}, fmt.Errorf("documents: gobl invoice: %w", err)
	}
	req := Request{
		Invoice:      invoice,
		RoundTotal:   c.RoundTotal,
		UnitNames:    make([]string, 0, len(c.Lines)),
		ExchangeRate: money.Plain(orOne(c.ExchangeRate)),
		Validate:     c.Validate,
	}
	for _, l := range c.Lines {
		req.UnitNames = append(req.UnitNames, l.UnitName)
	}
	return req, nil
}

func PreparedBothWays(ctx context.Context, c Calculation) (fromRequest, direct []byte, err error) {
	req, err := NewRequest(ctx, c)
	if err != nil {
		return nil, nil, err
	}
	opts, err := taxOptions(c)
	if err != nil {
		return nil, nil, err
	}
	decoded, err := taxdocs.Prepare(req.Invoice, opts)
	if err != nil {
		return nil, nil, err
	}
	built, err := toGobl(ctx, c)
	if err != nil {
		return nil, nil, err
	}
	prepared, err := taxdocs.PrepareOwned(built, opts)
	if err != nil {
		return nil, nil, err
	}
	if fromRequest, err = json.Marshal(decoded); err != nil {
		return nil, nil, err
	}
	if direct, err = json.Marshal(prepared); err != nil {
		return nil, nil, err
	}
	return fromRequest, direct, nil
}
