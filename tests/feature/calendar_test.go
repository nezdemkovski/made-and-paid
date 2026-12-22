package feature_test

import (
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func TestBusinessDayAcrossClockChanges(t *testing.T) {
	for _, zone := range []struct {
		country, name string
		days, changes []string
	}{
		{"CZ", "Europe/Prague", []string{"2026-03-29", "2026-03-30", "2026-10-25", "2026-10-26"}, []string{"2026-03-29T01:00:00Z", "2026-10-25T01:00:00Z"}},
		{"US", "America/Los_Angeles", []string{"2026-03-08", "2026-03-09", "2026-11-01", "2026-11-02"}, []string{"2026-03-08T10:00:00Z", "2026-11-01T09:00:00Z"}},
		{"NZ", "Pacific/Auckland", []string{"2026-04-05", "2026-04-06", "2026-09-27", "2026-09-28"}, []string{"2026-04-04T14:00:00Z", "2026-09-26T14:00:00Z"}},
	} {
		t.Run(zone.country, func(t *testing.T) {
			loc, err := time.LoadLocation(zone.name)
			if err != nil {
				t.Fatal(err)
			}
			o := newAPIOwner(t)
			if _, err := model.Query[models.Company]().WhereEq("account_id", o.account.ID).Update(o.guest.Context(), db.Values{"country": zone.country, "time_zone": zone.name}); err != nil {
				t.Fatal(err)
			}
			o.guest.TravelTo(moment(t, "2024-01-01T00:00:00Z"))
			credentials := issueCredential(t, o.web, "Calendar")
			buyer := apiContact(o, "Buyer")
			var boundaries []time.Time
			for _, date := range append([]string{"2024-02-29", "2024-03-01", "2027-01-01"}, zone.days...) {
				midnight, err := time.ParseInLocation(time.DateOnly, date, loc)
				if err != nil {
					t.Fatal(err)
				}
				boundaries = append(boundaries, midnight.UTC())
			}
			for _, stamp := range zone.changes {
				boundaries = append(boundaries, moment(t, stamp))
			}
			slices.SortFunc(boundaries, time.Time.Compare)
			for _, boundary := range boundaries {
				o.guest.TravelTo(boundary.Add(-time.Second))
				api := o.guest.WithToken(accessToken(t, o.guest, credentials))
				for _, at := range []time.Time{boundary.Add(-time.Second), boundary} {
					t.Run(at.Format(time.RFC3339), func(t *testing.T) {
						o.guest.TravelTo(at)
						today := at.In(loc).Format(time.DateOnly)
						due := at.In(loc).AddDate(0, 0, 14).Format(time.DateOnly)
						for _, path := range []string{"/invoices/create", "/estimates/create", "/expenses/create"} {
							page := o.web.Get(path).AssertOK().AssertProp("today", today).AssertProp("values.issued_on", today)
							if path == "/expenses/create" {
								page.AssertProp("values.due_on", due).AssertProp("values.received_on", today)
							} else {
								api.Get(accountPath(o.account, path)).AssertOK().AssertJSONPath("issued_on", today)
							}
						}
						if zone.country == "CZ" {
							for _, path := range []string{"/invoices", "/expenses"} {
								form := invoiceForm(buyer.ID, map[string]any{"issued_on": today})
								if path == "/expenses" {
									form = expenseForm(buyer.ID, map[string]any{"issued_on": today, "received_on": today})
								}
								list := accountPath(o.account, path)
								id := idOfJSON(api.PostJSON(list, form).AssertCreated())
								saved := list + "/" + itoa(id)
								api.PostJSON(saved+"/payments", map[string]any{}).AssertCreated().AssertJSONPath("paid_on", today)
								api.Get(saved).AssertOK().AssertJSONPath("paid_on", today).AssertJSONPath("status", "paid")
							}
						}
					})
				}
			}
		})
	}
}
