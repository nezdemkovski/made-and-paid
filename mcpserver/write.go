package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"time"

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
	policy := policyFor(name)
	description += policy.description
	tool := &mcp.Tool{Name: string(name), Description: description, Annotations: &mcp.ToolAnnotations{IdempotentHint: true, OpenWorldHint: new(true)}}
	addTool(ctx, s, tool, func(ctx context.Context, call *mcp.CallToolRequest, in changeInput[T]) (*mcp.CallToolResult, actions.MCPResult, error) {
		accountID := models.CurrentAccountID(ctx)
		raw, err := json.Marshal(in.Input)
		if err != nil {
			return nil, actions.MCPResult{}, err
		}
		req := actions.MCPChange{RequiresApproval: policy.required, Operation: name, Key: in.RequestID, Input: raw, Run: func(ctx context.Context) (int64, error) { return run(ctx, accountID, in.Input) }}

		req.Preview = func(ctx context.Context) (any, error) { return preview(ctx, accountID, in.Input) }
		result, err := actions.ApplyMCPChange(ctx, req)
		if err == nil && result.ApprovalID != 0 {
			if token := call.Params.GetProgressToken(); token != nil && ctx.Value(progressKey{}) != nil {
				err = call.Session.NotifyProgress(ctx, &mcp.ProgressNotificationParams{ProgressToken: token, Progress: 1, Message: "Review in Made & Paid: " + result.ApprovalURL})
				if err == nil {
					result, err = waitForApproval(ctx, req, result)
				}
			}
		}
		if err != nil {
			return nil, actions.MCPResult{}, toolError(err, true)
		}
		return nil, result, nil
	})
}

func toolError(err error, write bool) error {
	correction := ""
	if write {
		correction = " Use a new request_id for changed input."
	}
	if problem, ok := errors.AsType[*apierr.Error](err); ok && problem.Status < 500 {
		switch actions.MCPErrorCode(problem.Code) {
		case actions.MCPRequestConflict:
			return errors.New(problem.Code + ". Use a new request_id for a different operation.")
		case actions.MCPApprovalDenied, actions.MCPRequestNotFound:
			return errors.New(problem.Code + ". Stop this operation and dependent steps.")
		case actions.MCPDocumentSourceConflict:
			return errors.New(problem.Code + ". Choose a single source." + correction)
		}
		if problem.Field != "" && safeField.MatchString(problem.Field) {
			return errors.New(problem.Code + ". Check " + problem.Field + "." + correction)
		}
		return errors.New(problem.Code)
	}
	if invalid, ok := errors.AsType[*web.InputError](err); ok && len(invalid.Fields) > 0 && safeField.MatchString(invalid.Fields[0].Field) {
		return errors.New("Invalid field: " + invalid.Fields[0].Field + ". Correct the value." + correction)
	}
	if !write {
		return errors.New("Unable to complete company request")
	}
	return errors.New("Unable to confirm outcome. After transport failure reuse the exact request_id and input. Stop dependent steps.")
}

var safeField = regexp.MustCompile(`^[a-z_][a-z0-9_.]{0,80}$`)

type writePolicy struct {
	description string
	required    func(any) bool
}

func policyFor(name mcpscope.Tool) writePolicy {
	switch name {
	case mcpscope.SendDocumentEmail:
		return writePolicy{" Requires browser approval. Success means queued, not delivered.", func(any) bool { return true }}
	case mcpscope.SaveInvoiceTemplate:
		return writePolicy{" Starting or changing automatic invoices requires browser approval, including edits that affect inherited schedules.", func(p any) bool { return p.(actions.MCPTemplatePreview).ChangesAutomation }}
	case mcpscope.SetRecurringInvoiceSchedule:
		return writePolicy{" Resuming requires browser approval.", func(p any) bool { return p.(actions.MCPTemplatePreview).Active }}
	case mcpscope.UpdateContact:
		return writePolicy{" Changing an active automatic invoice recipient requires browser approval.", func(p any) bool { return len(p.(actions.MCPContactEffect).Schedules) > 0 }}
	case mcpscope.CreateExpense, mcpscope.UpdateExpense, mcpscope.RecordExpensePayment, mcpscope.SaveRecurringExpense, mcpscope.SetRecurringExpenseSchedule, mcpscope.UpdateInboxNote, mcpscope.AttachInboxFileToExpense,
		mcpscope.CreateContact, mcpscope.CreateDeal, mcpscope.MoveDeal, mcpscope.AddDealNextStep, mcpscope.CompleteDealNextStep, mcpscope.ResolveTask, mcpscope.ReopenTask, mcpscope.CreateInventoryItem, mcpscope.UpdateInventoryItem, mcpscope.RecordInventoryMove,
		mcpscope.RecordInvoicePayment, mcpscope.IssuePaymentTaxDocument, mcpscope.MarkDocumentSent, mcpscope.SetEstimateOutcome, mcpscope.SaveInvoiceDraft, mcpscope.SaveEstimateDraft, mcpscope.IssueInvoice, mcpscope.IssueEstimate:
		return writePolicy{" Executes directly within granted permissions.", nil}
	default:
		panic("missing MCP write policy for " + name)
	}
}

func waitForApproval(ctx context.Context, change actions.MCPChange, pending actions.MCPResult) (actions.MCPResult, error) {
	timer := time.NewTimer(approvalWait)
	defer timer.Stop()
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return pending, ctx.Err()
		case <-timer.C:
			return actions.ApplyMCPChange(ctx, change)
		case <-ticker.C:
			ready, err := actions.MCPDecisionReady(ctx, pending.ApprovalID)
			if err != nil {
				return pending, err
			}
			if ready {
				return actions.ApplyMCPChange(ctx, change)
			}
		}
	}
}
