package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"app/mcpscope"
	"app/models"
)

func TestToolChecksExecutionScopeAfterRegistration(t *testing.T) {
	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	guard := func(scope mcpscope.Scope) func(http.Handler) http.Handler {
		return mcpauth.RequireBearerToken(func(context.Context, string, *http.Request) (*mcpauth.TokenInfo, error) {
			return &mcpauth.TokenInfo{Scopes: []string{string(scope)}, Expiration: time.Now().Add(time.Minute)}, nil
		}, nil)
	}
	transport := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	register := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		addTool(r.Context(), server, &mcp.Tool{Name: "create_contact"}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, struct{}, error) {
			t.Error("executed a write using a read token")
			return nil, struct{}{}, nil
		})
		guard(mcpscope.ContactsRead)(transport).ServeHTTP(w, r)
	})
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"create_contact","arguments":{}}}`))
	request.Header.Set("Accept", "application/json, text/event-stream")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer test")
	response := httptest.NewRecorder()
	guard(mcpscope.ContactsWrite)(register).ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Tool unavailable") {
		t.Fatalf("unexpected tool response %d %s", response.Code, response.Body)
	}
}

func TestStatelessToolsStopWithTheirHTTPRequest(t *testing.T) {
	for _, version := range []string{"2025-11-25", "2026-07-28"} {
		for _, disconnect := range []bool{false, true} {
			name := "timeout"
			if disconnect {
				name = "disconnect"
			}
			t.Run(version+"/"+name, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					ctx, cancel := context.WithCancel(models.WithMembership(t.Context(), models.Membership{AccountID: 1}))
					defer cancel()
					stopped := make(chan time.Duration, 1)
					handler := streamableHandler(func(r *http.Request) *mcp.Server {
						server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1"}, nil)
						read(r.Context(), server, "get_company_context", "Test", func(tool context.Context, _ int64, _ struct{}) (struct{}, error) {
							start := time.Now()
							if disconnect {
								cancel()
							}
							select {
							case <-tool.Done():
							case <-time.After(requestTimeout + time.Second):
							}
							stopped <- time.Since(start)
							return struct{}{}, nil
						})
						return server
					})
					guard := mcpauth.RequireBearerToken(func(context.Context, string, *http.Request) (*mcpauth.TokenInfo, error) {
						return &mcpauth.TokenInfo{Scopes: []string{string(mcpscope.CompanyRead)}, Expiration: time.Now().Add(time.Minute)}, nil
					}, nil)
					params := map[string]any{"name": "get_company_context", "arguments": struct{}{}}
					if version == "2026-07-28" {
						params["_meta"] = map[string]any{mcp.MetaKeyProtocolVersion: version, mcp.MetaKeyClientInfo: map[string]string{"name": "test", "version": "1"}, mcp.MetaKeyClientCapabilities: struct{}{}}
					}
					body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": params})
					if err != nil {
						t.Fatal(err)
					}
					req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/mcp", bytes.NewReader(body))
					req.Header.Set("Accept", "application/json, text/event-stream")
					req.Header.Set("Content-Type", "application/json")
					req.Header.Set("Authorization", "Bearer read")
					req.Header.Set("MCP-Protocol-Version", version)
					req.Header.Set("MCP-Method", "tools/call")
					req.Header.Set("MCP-Name", "get_company_context")
					rec := httptest.NewRecorder()
					guard(handler).ServeHTTP(rec, req)
					select {
					case elapsed := <-stopped:
						expected := requestTimeout
						if disconnect {
							expected = 0
						}
						if elapsed != expected {
							t.Fatalf("tool stopped after %v, want %v", elapsed, expected)
						}
					default:
						t.Fatalf("tool never ran: %d %s", rec.Code, rec.Body.String())
					}
				})
			})
		}
	}
}
