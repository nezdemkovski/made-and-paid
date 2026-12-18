package mcpserver

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.laravel.com/web"

	"app/actions"
	"app/mcpscope"
	"app/models"
	"app/support/apierr"
)

type changeInput[T any] struct {
	RequestID string `json:"request_id" jsonschema:"Unique stable key per intended operation. Reuse exactly the same key and input on retries."`
	Input     T      `json:"input"`
}

type changeAction[T any] func(context.Context, int64, T) (int64, error)

func confirm[T any](ctx context.Context, s *mcp.Server, name mcpscope.Tool, description string, run changeAction[T]) {
	confirmWithPreview(ctx, s, name, description, run, func(ctx context.Context, id int64, in T) (string, error) { return description, nil })
}

func confirmWithPreview[T, P any](ctx context.Context, s *mcp.Server, name mcpscope.Tool, description string, run changeAction[T], preview func(context.Context, int64, T) (P, error)) {
	description += " Requires human approval in Made & Paid. Open the returned approval URL and retry the same request after approval."
	tool := &mcp.Tool{Name: string(name), Description: description, Annotations: &mcp.ToolAnnotations{IdempotentHint: true, OpenWorldHint: new(true)}}
	addTool(ctx, s, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in changeInput[T]) (*mcp.CallToolResult, actions.MCPResult, error) {
		accountID := models.CurrentAccountID(ctx)
		raw, err := json.Marshal(in.Input)
		if err != nil {
			return nil, actions.MCPResult{}, err
		}
		req := actions.MCPChange{Operation: string(name), Key: in.RequestID, Input: raw, Run: func(ctx context.Context) (int64, error) { return run(ctx, accountID, in.Input) }}

		req.Preview = func(ctx context.Context) (any, error) { return preview(ctx, accountID, in.Input) }
		result, err := actions.ApplyMCPChange(ctx, req)
		if err != nil {
			return nil, actions.MCPResult{}, toolError(err)
		}
		return nil, result, nil
	})
}

func toolError(err error) error {
	if problem, ok := errors.AsType[*apierr.Error](err); ok && problem.Status < 500 {
		return errors.New(problem.Code)
	}
	if invalid, ok := errors.AsType[*web.InputError](err); ok && len(invalid.Fields) > 0 {
		return errors.New("Invalid field: " + invalid.Fields[0].Field)
	}
	return errors.New("Unable to complete company request")
}
