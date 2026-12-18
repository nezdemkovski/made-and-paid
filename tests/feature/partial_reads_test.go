package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestReloadingTodaySkipsUnrequestedReportAndBoardQueries(t *testing.T) {
	var reads tests.QueryCounter
	client := tests.New(t, &reads)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Example")
	client = client.ActingAs(&user)
	for _, p := range []struct{ path, component, table string }{
		{"/reports", "Reports/Index", "invoices"},
		{"/reports/rankings", "Reports/Rankings", "invoices"},
		{"/reports/rankings/customers", "Reports/Ranking", "invoices"},
		{"/deal-board", "Deals/Board", "deal_flows"},
	} {
		t.Run(p.component, func(t *testing.T) {
			before := reads.CountFrom(p.table)
			page := client.Get(p.path).AssertOK()
			full := reads.CountFrom(p.table)
			if full == before {
				t.Fatalf("full page did not read %s", p.table)
			}
			page.ReloadOnly("today").AssertOK()
			if n := reads.CountFrom(p.table) - full; n != 0 {
				t.Errorf("partial reload read %s %d times", p.table, n)
			}
		})
	}
}
