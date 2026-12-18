package bootstrap

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"sync"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/session"
)

const databaseSessions = "database"

type quietSessions struct {
	once     sync.Once
	database *session.DatabaseStore
	table    string
	read     func(context.Context, string) ([]byte, error)
}

func (s *quietSessions) store(ctx context.Context) *session.DatabaseStore {
	s.once.Do(func() {
		cfg := config.From(ctx)
		s.table = cfg.Session.Table
		s.database = session.NewDatabaseStore(db.From(ctx), cfg.Session.Table, cfg.Session.Lifetime)
		s.read = laravel.OnceFor(s.database.Read)
	})
	return s.database
}

func (s *quietSessions) Read(ctx context.Context, id string) ([]byte, error) {
	s.store(ctx)
	return s.read(ctx, id)
}

func (s *quietSessions) Write(ctx context.Context, id string, payload []byte, write session.Write) error {
	store := s.store(ctx)
	if !write.Existing {
		return store.Write(ctx, id, payload, write)
	}
	before, err := s.read(ctx, id)
	if err != nil {
		return err
	}
	if !sameSession(before, payload) {
		return store.Write(ctx, id, payload, write)
	}
	_, err = db.Table(s.table).On(db.From(ctx).Writer()).Where("id", "=", id).Update(ctx, db.Values{
		"last_activity": date.Now(ctx),
		"ip_address":    write.IP,
		"user_agent":    write.UserAgent,
	})
	return err
}

func sameSession(before, after jsontext.Value) bool {
	if bytes.Equal(before, after) {
		return true
	}
	order := jsontext.ReorderRawObjects(true)
	after = after.Clone()
	return before.Format(order) == nil && after.Format(order) == nil && bytes.Equal(before, after)
}

func (s *quietSessions) Destroy(ctx context.Context, id string) error {
	return s.store(ctx).Destroy(ctx, id)
}

func (s *quietSessions) DestroyOthers(ctx context.Context, userID, except string) error {
	return s.store(ctx).DestroyOthers(ctx, userID, except)
}

func (s *quietSessions) CollectGarbage(ctx context.Context) error {
	return s.store(ctx).CollectGarbage(ctx)
}
