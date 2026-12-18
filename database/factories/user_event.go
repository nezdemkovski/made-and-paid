package factories

import (
	"go.laravel.com/factory"

	"app/identity"
)

var UserEvent = factory.New(func(fake *factory.Faker) identity.Event {
	return identity.Event{Kind: identity.SignedIn, CreatedAt: fake.Now()}
})
