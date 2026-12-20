package feature_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"app/mcpoauth"
	"app/mcpserver"
	"app/models"
	"app/services"
)

var mcpWriteTools = []string{"save_invoice_draft", "save_estimate_draft", "issue_invoice", "issue_estimate", "record_invoice_payment", "issue_payment_tax_document", "send_document_email", "mark_document_sent", "set_estimate_outcome", "save_invoice_template", "set_recurring_invoice_schedule", "create_expense", "update_expense", "record_expense_payment", "save_recurring_expense", "set_recurring_expense_schedule", "update_inbox_note", "attach_inbox_file_to_expense", "create_inventory_item", "update_inventory_item", "record_inventory_move", "create_contact", "update_contact", "create_deal", "move_deal", "add_deal_next_step", "complete_deal_next_step", "resolve_task", "reopen_task"}

func connectMCP(t *testing.T, api *laraveltest.Client) *mcp.ClientSession {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := api.Do(r)
		for key, values := range response.Header {
			w.Header()[key] = values
		}
		w.WriteHeader(response.Status)
		io.WriteString(w, response.Body)
	}))
	t.Cleanup(server.Close)
	client := mcp.NewClient(&mcp.Implementation{Name: "bookkeeping-client", Version: "1.0.0"}, nil)
	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: server.URL + "/mcp", DisableStandaloneSSE: true, MaxRetries: -1}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

func TestMCPClientCanDiscoverAndReadCompanyDataAcrossStatelessRequests(t *testing.T) {
	o := newAPIOwner(t)
	api := mcpClient(t, o.web, o.account)
	session := connectMCP(t, api)
	tools, err := session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	expected := append(expectedMCPTools("CZ", models.AllSections...), mcpWriteTools...)
	slices.Sort(expected)
	var actual []string
	for _, tool := range tools.Tools {
		actual = append(actual, tool.Name)
	}
	slices.Sort(actual)
	if !slices.Equal(actual, expected) {
		t.Fatalf("unexpected tool catalog %v", actual)
	}
	for _, tool := range tools.Tools {
		if tool.Annotations == nil || tool.Annotations.ReadOnlyHint == slices.Contains(mcpWriteTools, tool.Name) || !tool.Annotations.ReadOnlyHint && !tool.Annotations.IdempotentHint || tool.InputSchema == nil || tool.OutputSchema == nil {
			t.Fatalf("invalid tool contract for %s", tool.Name)
		}
	}
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_company_context", Arguments: map[string]any{}})
	if err != nil {
		t.Fatal(err)
	}
	company, ok := result.StructuredContent.(map[string]any)
	if result.IsError || !ok || company["name"] != o.account.Name {
		t.Fatalf("unexpected company result %+v", result)
	}
}

func TestMCPTransportRejectsCrossOriginAndMalformedRequests(t *testing.T) {
	o := newAPIOwner(t)
	api := mcpClient(t, o.web, o.account).WithHeader("Accept", "application/json, text/event-stream")
	path := "/mcp"
	body := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	api.WithHeader("Origin", "https://other.example").PostBody(path, "application/json", body).AssertForbidden()
	api.WithHeader("MCP-Protocol-Version", "unsupported").PostBody(path, "application/json", body).AssertBadRequest()
	api.PostBody(path, "text/plain", body).AssertStatus(http.StatusUnsupportedMediaType)
	api.PostBody(path, "application/json", []byte(strings.Repeat(" ", 33<<10))).AssertStatus(http.StatusRequestEntityTooLarge)
	api.PostBody(path, "application/json", body).AssertOK().AssertHeader("Cache-Control", "no-store").AssertJSONPath("result.cacheScope", "private")
}

func expectedMCPTools(country string, sections ...models.Section) []string {
	tools := []string{"get_company_context", "find_contacts", "get_contact", "list_deals", "get_deal", "list_events", "list_tasks", "list_payment_accounts", "list_number_series", "list_tags", "list_exchange_rates"}
	if slices.Contains(sections, models.SectionInvoices) {
		tools = append(tools, "preview_invoice", "preview_estimate", "get_document_pdf", "list_invoices", "get_invoice", "list_estimates", "get_estimate", "list_invoice_templates", "get_invoice_template", "list_document_drafts", "list_scheduled_emails", "list_inventory_items", "get_inventory_item", "list_inventory_moves", "get_inventory_move", "list_lately_uninvoiced_contacts")
	}
	if slices.Contains(sections, models.SectionExpenses) {
		tools = append(tools, "preview_expense", "list_expenses", "get_expense", "list_recurring_expenses", "get_recurring_expense", "list_inbox_files", "list_ledger_accounts", "get_ledger_account", "list_bank_movements", "get_bank_movement")
	}
	if slices.Contains(sections, models.SectionInvoices) || slices.Contains(sections, models.SectionExpenses) {
		tools = append(tools, "get_document_attachment")
	}
	if slices.Contains(sections, models.SectionReports) {
		tools = append(tools, "get_financial_summary", "get_report_rankings", "get_goal_progress", "get_tag_breakdown", "list_exports")
		if country == "CZ" {
			tools = append(tools, "get_vat_threshold", "get_vat_summary", "get_income_tax_estimate")
		}
	}
	slices.Sort(tools)
	return tools
}

func TestMCPReaderCatalogMatchesDirectCallsForEverySection(t *testing.T) {
	all := append(expectedMCPTools("CZ", models.AllSections...), mcpWriteTools...)
	for _, country := range []string{"CZ", "DE"} {
		t.Run(country, func(t *testing.T) {
			o := newAPIOwner(t)
			companyIn(t, o.web, o.account, country)
			for _, section := range []models.Section{models.SectionInvoices, models.SectionExpenses, models.SectionReports} {
				t.Run(string(section), func(t *testing.T) {
					_, reader := mcpMember(t, o, models.RoleRead, section)
					empty := map[string]any{}
					expected := expectedMCPTools(country, section)
					discovery := mcpRequest(t, reader, "tools/list", empty).AssertOK().AssertJSONCount("result.tools", len(expected))
					for _, name := range all {
						if slices.Contains(expected, name) {
							discovery.AssertJSONFragment(map[string]any{"name": name})
							continue
						}
						discovery.AssertDontSee(name)
						mcpCall(t, reader, name, empty).AssertJSONPath("error.code", -32602).AssertJSONMissingPath("result")
					}
				})
			}
		})
	}
}

func TestMCPQuotaFollowsTheClientAndMembershipAcrossTokens(t *testing.T) {
	a := startMCPAuthorization(t)
	a.guest.Travel(time.Second)
	first := a.grant(t, "company:read")
	second := a.grant(t, "company:read")
	api := a.guest.WithToken(first.Access).WithHeader("Accept", "application/json, text/event-stream")
	for range 120 {
		api.PostBody("/mcp", "application/json", []byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}`)).AssertOK()
	}
	a.call(second.Access, "get_company_context").AssertTooManyRequests().AssertHeader("Retry-After", "1")
	a.account = memberOf(a.guest, a.user, models.RoleRead, "Different company")
	other := a.grant(t, "company:read")
	a.call(other.Access, "get_company_context").AssertOK()
	a.guest.Travel(time.Minute)
	a.call(first.Access, "get_company_context").AssertOK()
}

func TestMCPUsesCanonicalOriginBehindIngress(t *testing.T) {
	a := startMCPAuthorization(t)
	pair := a.grant(t, "company:read")
	origin := strings.TrimSuffix(a.resource, "/mcp")
	post := func(origin string) int {
		r := httptest.NewRequest(http.MethodPost, a.resource, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
		r.TLS = nil
		r.Header.Set("Accept", "application/json, text/event-stream")
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		return a.guest.WithToken(pair.Access).Do(r).Status
	}
	if post(origin) != http.StatusOK || post(origin+".invalid") != http.StatusForbidden || post("null") != http.StatusForbidden {
		t.Fatal("incorrect origin handling")
	}
}

func TestMCPProgressResumesOriginalEmailCallAfterBrowserApproval(t *testing.T) {
	a := startMCPAuthorization(t)
	inv := issue(t, a.web, invoiceForm(asseco(t, a.web).ID, nil))
	pair := a.grant(t, "invoices:read mail:send")
	other := memberOf(a.guest, a.user, models.RoleWrite, "Different company")
	submit(t, a.web.From("/settings/accounts"), http.MethodPut, "/settings/current-account", map[string]any{"account_id": other.ID}).AssertRedirect("/settings/accounts")
	ctx := a.guest.Context()
	handler := mcpoauth.New(config.From(ctx).App, services.From(ctx).MCPClients).Protect(mcpserver.Handler())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer "+pair.Access)
		handler.ServeHTTP(w, r.WithContext(ctx))
	}))
	defer server.Close()
	links := make(chan string, 1)
	client := mcp.NewClient(&mcp.Implementation{Name: "assistant", Version: "1"}, &mcp.ClientOptions{ProgressNotificationHandler: func(_ context.Context, r *mcp.ProgressNotificationClientRequest) {
		links <- r.Params.Message
	}})
	deadline, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	session, err := client.Connect(deadline, &mcp.StreamableClientTransport{Endpoint: server.URL + "/mcp", DisableStandaloneSSE: true, MaxRetries: -1}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	args := map[string]any{"request_id": "send-once", "input": map[string]any{"invoice_id": inv.ID, "to": "buyer@example.com", "subject": "Services", "body": "Your invoice", "attach_pdf": false}}
	params := &mcp.CallToolParams{Name: "send_document_email", Arguments: args}
	params.SetProgressToken("send")
	result := make(chan *mcp.CallToolResult, 1)
	failures := make(chan error, 1)
	go func() {
		r, e := session.CallTool(deadline, params)
		if e != nil {
			failures <- e
			return
		}
		result <- r
	}()
	select {
	case msg := <-links:
		_, path, ok := strings.Cut(msg, "/mcp/approvals/")
		if !ok {
			t.Fatal(msg)
		}
		path = "/mcp/approvals/" + path
		a.web.Get(path).AssertOK().AssertProp("approval.company", a.account.Name)
		a.guest.AssertDatabaseEmpty("email_messages")
		submit(t, a.web, http.MethodPatch, path, map[string]any{"approve": true}).AssertRedirect(path)
		submit(t, a.web, http.MethodPatch, path, map[string]any{"approve": true}).AssertNotFound()
	case e := <-failures:
		t.Fatal(e)
	case r := <-result:
		t.Fatalf("returned before approval: %+v", r.Content)
	case <-deadline.Done():
		t.Fatal("missing progress")
	}
	select {
	case r := <-result:
		if r.IsError {
			t.Fatal(r.Content)
		}
		id := r.StructuredContent.(map[string]any)["id"]
		if id == nil {
			t.Fatal("no queued email")
		}
		a.invoke(t, pair.Access, params.Name, args).AssertJSONPath("result.structuredContent.id", id)
		a.guest.AssertDatabaseCount("email_messages", 1)
		a.guest.AssertDatabaseHas("email_messages", map[string]any{"account_id": a.account.ID, "id": id})
	case e := <-failures:
		t.Fatal(e)
	case <-deadline.Done():
		t.Fatal("approval did not resume")
	}
}
