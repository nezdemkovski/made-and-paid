package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/support/apierr"
)

type MCPPageQuery struct {
	Page int `json:"page,omitempty" jsonschema:"Page number starting at 1. Up to 25 rows per page."`
}

type MCPIDQuery struct {
	ID int64 `json:"id" jsonschema:"Record ID returned by the corresponding list tool."`
}

const (
	mcpPageSize = 25
	mcpMaxPage  = 10000
)

func mcpPage(number int) (pagination.Page, error) {
	if number < 0 || number > mcpMaxPage {
		return pagination.Page{}, apierr.BadRequest("INVALID_PAGE", "Page must be between 1 and 10000").On("page")
	}
	return pagination.Page{Number: max(1, number), Size: mcpPageSize}, nil
}

type MCPPage[T any] struct {
	Items   []T  `json:"items"`
	Page    int  `json:"page"`
	HasMore bool `json:"has_more"`
}

func mcpRows[T any](ctx context.Context, q *db.Query, number int) (MCPPage[T], error) {
	page, err := mcpPage(number)
	if err != nil {
		return MCPPage[T]{}, err
	}
	rows, err := q.SimplePaginate[T](ctx, page)
	if err != nil {
		return MCPPage[T]{}, err
	}
	return MCPPage[T]{Items: rows.Items(), Page: page.Number, HasMore: page.Number < mcpMaxPage && rows.HasMorePages()}, nil
}

func mcpMapPage[In, Out any](rows MCPPage[In], project func(In) Out) MCPPage[Out] {
	items := make([]Out, len(rows.Items))
	for i, r := range rows.Items {
		items[i] = project(r)
	}
	return MCPPage[Out]{Items: items, Page: rows.Page, HasMore: rows.HasMore}
}
