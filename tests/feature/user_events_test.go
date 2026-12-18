package feature_test

import (
	"strconv"
	"testing"
	"time"

	"go.laravel.com/factory"

	"app/database/factories"
	"app/identity"
	"app/models"
	"app/tests"
)

func TestUserEventsArePaginatedNewestFirst(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	stranger := client.Create(factories.User)
	for i := range 25 {
		client.Create(factories.UserEvent.State(ownedBy(user), at(client.Now().Add(time.Duration(i)*time.Minute))))
	}
	client.Create(factories.UserEvent.State(ownedBy(stranger)))

	as := client.ActingAs(&user)
	var last time.Time
	for i, size := range []int{10, 10, 5} {
		rows := as.Get("/settings/user/events?page="+strconv.Itoa(i+1)).AssertOK().AssertInertia("User/Events").AssertProp("events.total", 25).AssertProp("events.current_page", i+1).Prop[[]identity.Event]("events.data")
		if len(rows) != size {
			t.Fatalf("page %d: %d rows", i+1, len(rows))
		}
		for _, e := range rows {
			if !last.IsZero() && !e.CreatedAt.Before(last) {
				t.Fatalf("event %v out of order after %v", e.CreatedAt, last)
			}
			last = e.CreatedAt
		}
	}
}

func ownedBy(user models.User) func(*factory.Faker, *identity.Event) {
	return func(_ *factory.Faker, e *identity.Event) { e.UserID = user.ID }
}

func at(when time.Time) func(*factory.Faker, *identity.Event) {
	return func(_ *factory.Faker, e *identity.Event) { e.CreatedAt = when }
}
