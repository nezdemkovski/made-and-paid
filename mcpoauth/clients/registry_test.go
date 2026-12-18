package clients

import (
	"slices"
	"strings"
	"testing"
)

func TestMCPClientRegistryRequiresValidRegistrations(t *testing.T) {
	t.Parallel()
	const valid = `[{"client_id":"assistant","name":"Assistant","redirect_uris":["https://assistant.example/oauth"],"scopes":["company:read"]}]`
	for _, raw := range []string{"[]", "null", valid + "[]", strings.Replace(valid, "assistant", "bad id", 1),
		strings.Replace(valid, "company:read", "offline_access", 1),
		strings.Replace(valid, "company:read", "invoices:*", 1),
		strings.Replace(valid, "company:read", "company:read\",\"company:read", 1),
		strings.Replace(valid, "client_id", "client_secret", 1),
		strings.Replace(valid, "{", `{"secret_hash":null,`, 1),
		strings.Replace(valid, "{", `{"secret_hash":"sensitive",`, 1),
		valid[:len(valid)-1] + "," + valid[1:]} {
		if _, err := Parse(raw); err == nil || strings.Contains(err.Error(), "sensitive") {
			t.Fatal("invalid configuration must fail without revealing its contents")
		}
	}
	for _, callback := range []string{"http://assistant.example/oauth", "https://user@assistant.example/oauth", "https://*.example/oauth", "https://assistant.example/oauth#secret", "https://assistant.example/oauth?state=attacker", "http://localhost/oauth", "http://localhost:0/oauth", "https://assistant.example:80000/oauth", "file:///tmp/redirect"} {
		if _, err := Parse(strings.Replace(valid, "https://assistant.example/oauth", callback, 1)); err == nil {
			t.Errorf("accepted %q", callback)
		}
	}
}

func TestDefaultMCPClientsHaveSeparateCallbacks(t *testing.T) {
	t.Parallel()
	registry, err := Parse("")
	if err != nil {
		t.Fatal(err)
	}
	for id, callback := range map[string]string{"made-and-paid-inspector": "http://localhost:6274/oauth/callback", "claude-code": "http://localhost:39877/callback"} {
		client, err := registry.Client(id, "https://example.com/mcp")
		if err != nil || !client.IsPublic() || !slices.Equal(client.GetRedirectURIs(), []string{callback}) || !slices.Contains(client.GetScopes(), "contacts:write") {
			t.Fatal(id, err)
		}
	}
}
