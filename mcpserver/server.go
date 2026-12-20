package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"app/actions"
	"app/mcpscope"
	"app/models"
)

type rpcMethod string

const (
	methodCallTool        rpcMethod = "tools/call"
	maxRequestBytes                 = 32 << 10
	maxConcurrentRequests           = 16
	approvalWait                    = 90 * time.Second
	requestTimeout                  = 10 * time.Second
)

type privateResponse struct{ http.ResponseWriter }

func (w privateResponse) WriteHeader(status int) {
	w.Header().Set("Cache-Control", "no-store")
	w.ResponseWriter.WriteHeader(status)
}

func (w privateResponse) Write(b []byte) (int, error) {
	w.Header().Set("Cache-Control", "no-store")
	return w.ResponseWriter.Write(b)
}

func (w privateResponse) Unwrap() http.ResponseWriter { return w.ResponseWriter }

type progressKey struct{}

func wantsProgress(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRequestBytes+1))
	r.Body = io.NopCloser(bytes.NewReader(body))
	if err != nil {
		return false
	}
	var envelope struct {
		Method rpcMethod `json:"method"`
		Params struct {
			Meta struct {
				Token any `json:"progressToken"`
			} `json:"_meta"`
		} `json:"params"`
	}
	return json.Unmarshal(body, &envelope) == nil && envelope.Method == methodCallTool && envelope.Params.Meta.Token != nil
}

func Handler() http.Handler {
	return streamableHandler(serverFor)
}

func streamableHandler(build func(*http.Request) *mcp.Server) http.Handler {
	handler := func(jsonResponse bool) http.Handler {
		transport := mcp.NewStreamableHTTPHandler(build, &mcp.StreamableHTTPOptions{
			Stateless:                    true,
			JSONResponse:                 jsonResponse,
			PropagateRequestCancellation: true,
			MaxRequestBodyBytes:          maxRequestBytes,
		})
		return http.NewCrossOriginProtection().Handler(transport)
	}
	standard, stream := handler(true), handler(false)
	slots := make(chan struct{}, maxConcurrentRequests)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if models.CurrentAccountID(r.Context()) == 0 && len(mcpscope.Companies(r.Context())) == 0 {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "Too many requests", http.StatusTooManyRequests)
			return
		}
		protected, timeout := standard, requestTimeout
		if wantsProgress(w, r) {
			protected, timeout = stream, requestTimeout+approvalWait
			r = r.WithContext(context.WithValue(r.Context(), progressKey{}, true))
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		protected.ServeHTTP(privateResponse{w}, r.WithContext(ctx))
	})
}

func serverFor(r *http.Request) *mcp.Server {
	ctx := r.Context()
	server := mcp.NewServer(&mcp.Implementation{Name: "made-and-paid", Version: "0.1.0"}, &mcp.ServerOptions{Instructions: "Proceed on clear requests. Ask one focused question for ambiguous intent, company, recipient or document, grouping batch uncertainties. Draft, issue and send require distinct user intent. Before fiscalised issuance tell the user data goes to the tax authority. Never infer delivery from queuing. Stop dependent actions on failure or pending approval. Never retry a denial."})
	server.AddReceivingMiddleware(privateCatalog)
	companies := mcpscope.Companies(ctx)
	if len(companies) == 0 {
		registerTools(ctx, server)
	} else {
		registerCompanyTools(ctx, server, companies)
	}
	return server
}

func registerTools(ctx context.Context, server *mcp.Server) {
	read(ctx, server, mcpscope.GetCompanyContext, "Get the selected company's identity, country, currency, time zone and business date.", func(ctx context.Context, accountID int64, _ struct{}) (actions.MCPCompanyContext, error) {
		return actions.MCPCompany(ctx, accountID)
	})
	if models.Can(ctx, models.ViewSection(models.SectionInvoices)) {
		read(ctx, server, mcpscope.ListInvoices, "List issued invoices by contact_id, exact number, status and inclusive issue and due dates (YYYY-MM-DD). Pages start at 1. Amounts are decimal strings in the document currency.", actions.MCPInvoices)
		read(ctx, server, mcpscope.GetInvoice, "Get one issued invoice including payments, advances and the outstanding balance in its currency.", actions.MCPInvoice)
	}
	if models.Can(ctx, models.ViewSection(models.SectionContacts)) {
		read(ctx, server, mcpscope.FindContacts, "Find active contacts by business name, full name, registration or VAT number. Pages start at 1.", actions.MCPContacts)
	}
	registerWorkspace(ctx, server)
	registerSales(ctx, server)
	registerSpend(ctx, server)
	registerReports(ctx, server)
	registerChanges(ctx, server)
	registerExpenses(ctx, server)
	registerDocuments(ctx, server)
	registerFiles(ctx, server)
	registerDelivery(ctx, server)
}

func addTool[In, Out any](request context.Context, server *mcp.Server, tool *mcp.Tool, run mcp.ToolHandlerFor[In, Out]) {
	if !mcpscope.Allowed(request, tool.Name) {
		return
	}
	execute := func(ctx context.Context, req *mcp.CallToolRequest, input In) (*mcp.CallToolResult, Out, error) {
		if !mcpscope.Allowed(ctx, tool.Name) {
			var zero Out
			return nil, zero, errors.New("Tool unavailable")
		}
		if _, bound := ctx.Deadline(); !bound {
			if deadline, ok := request.Deadline(); ok {
				scoped, cancel := context.WithDeadline(ctx, deadline)
				defer cancel()
				stop := context.AfterFunc(request, cancel)
				defer stop()
				ctx = scoped
			}
		}
		result, out, err := run(ctx, req, input)
		if change, ok := any(out).(actions.MCPResult); ok && change.Pending {
			return result, out, err
		}
		info := mcpauth.TokenInfoFromContext(ctx)
		if grant, ok := info.Extra["grant"].(string); ok {
			success := err == nil && (result == nil || !result.IsError)
			if activityErr := actions.RecordMCPActivity(ctx, grant, mcpscope.Tool(tool.Name), success); activityErr != nil {
				slog.ErrorContext(ctx, "Record assistant activity", "error", activityErr)
			}
			slog.InfoContext(ctx, "mcp.tool", "operation", tool.Name, "success", success, "user_id", models.CurrentUser(ctx).ID, "account_id", models.CurrentAccountID(ctx), "client_id", info.Extra["client"])
		}
		return result, out, err
	}
	if reg, ok := request.Value(catalogKey{}).(registration); ok {
		addCompanyTool(server, reg, tool, execute)
	} else {
		mcp.AddTool(server, tool, execute)
	}
}

func read[In, Out any](ctx context.Context, server *mcp.Server, name mcpscope.Tool, description string, action func(context.Context, int64, In) (Out, error)) {
	addTool(ctx, server, &mcp.Tool{Name: string(name), Description: description, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)}}, func(ctx context.Context, _ *mcp.CallToolRequest, input In) (*mcp.CallToolResult, Out, error) {
		output, err := action(ctx, models.CurrentAccountID(ctx), input)
		if err == nil {
			return nil, output, nil
		}
		var zero Out
		return nil, zero, toolError(err, false)
	})
}

func privateCatalog(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		result, err := next(ctx, method, req)
		if list, ok := result.(*mcp.ListToolsResult); ok && list != nil {
			list.CacheScope = "private"
		}
		return result, err
	}
}
