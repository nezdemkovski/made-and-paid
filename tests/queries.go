package tests

import (
	"context"
	"strings"
	"sync"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
)

type QueryCounter struct {
	mu    sync.Mutex
	reads []string
}

func (c *QueryCounter) Install(_ testing.TB, options *laravel.Options) {
	options.QueryListener = func(_ context.Context, query db.ExecutedQuery) {
		sql := strings.ToLower(strings.TrimSpace(query.SQL))
		if !strings.HasPrefix(sql, "select ") && !strings.HasPrefix(sql, "with ") {
			return
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		c.reads = append(c.reads, sql)
	}
}

func (c *QueryCounter) Count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.reads)
}

func (c *QueryCounter) CountFrom(table string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, sql := range c.reads {
		fields := strings.Fields(sql)
		for i, word := range fields {
			if i > 0 && fields[i-1] == "from" && strings.Trim(word, `"`) == table {
				n++
				break
			}
		}
	}
	return n
}
