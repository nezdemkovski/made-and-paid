package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createMCPGrants(ctx context.Context) error {
	if err := schema.Create(ctx, "mcp_grants", func(t *schema.Blueprint) {
		t.String("id").Primary()
		t.ForeignID("user_id").Constrained().CascadeOnDelete()
		t.String("client_id")
		t.Timestamp("expires_at")
		t.Index("expires_at")
		t.Timestamp("created_at").Default(db.Raw("current_timestamp"))
		t.Index("user_id")
		t.Boolean("multiple").Default(false)
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "mcp_sessions", func(t *schema.Blueprint) {
		t.String("grant_id")
		t.Foreign("grant_id").References("mcp_grants").CascadeOnDelete()
		t.String("kind")
		t.String("digest")
		t.Text("payload")
		t.Boolean("active").Default(true)
		t.Primary("kind", "digest")
		t.Index("grant_id")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "mcp_challenges", func(t *schema.Blueprint) {
		t.String("digest").Primary()
		t.Timestamp("expires_at")
		t.Index("expires_at")
	})
}

func createMCPClients(ctx context.Context) error {
	return schema.Create(ctx, "mcp_clients", func(t *schema.Blueprint) {
		t.String("id").Primary()
		t.String("name")
		t.JSONB("redirect_uris")
		t.JSONB("scopes")
		t.Timestamp("registered_at")
		t.Index("registered_at")
	})
}

func createMCPRequests(ctx context.Context) error {
	return schema.Create(ctx, "mcp_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.ForeignID("membership_id").Constrained().CascadeOnDelete()
		table.String("request_key")
		table.String("operation")
		table.String("digest")
		table.String("version").Nullable()
		table.Text("review").Nullable()
		table.Boolean("approved").Nullable()
		table.BigInteger("result_id").Nullable()
		table.Timestamp("expires_at")
		table.String("grant_id")
		table.Foreign("grant_id").References("mcp_grants").CascadeOnDelete()
		table.Unique("grant_id", "membership_id", "request_key")
		table.Index("expires_at")
	})
}

func createMCPGrantCompanies(ctx context.Context) error {
	if err := schema.Create(ctx, "mcp_grant_companies", func(t *schema.Blueprint) {
		t.String("id").Primary()
		t.String("grant_id")
		t.Foreign("grant_id").References("mcp_grants").CascadeOnDelete()
		t.ForeignID("membership_id").Constrained().CascadeOnDelete()
		t.JSONB("scopes")
		t.JSONB("activity").Default("[]")
		t.Timestamp("last_used_at").Nullable()
		t.Timestamp("expires_at")
		t.Unique("grant_id", "membership_id")
		t.Index("membership_id")
	}); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `create function revoke_empty_mcp_grant() returns trigger language plpgsql as $$
 begin
 delete from mcp_requests where grant_id=old.grant_id and membership_id=old.membership_id;
 delete from mcp_grants where id=old.grant_id and not exists (select 1 from mcp_grant_companies where grant_id=old.grant_id);
 return old;
 end $$`); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `create trigger revoke_empty_mcp_grant after delete on mcp_grant_companies for each row execute function revoke_empty_mcp_grant()`)
	return err
}
