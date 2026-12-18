package bootstrap

import (
	"net/http"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/models"
)

const (
	visitIDLength   = 36
	visitResults    = "visit_results"
	maxVisitResults = 8
	visitLifetime   = 2 * time.Minute
)

type visitResult struct {
	Visit     string
	AccountID int64
	Expires   time.Time
	Values    map[string]any
}

func visitFlash(r *web.Request, next web.Next) *web.Response {
	s := r.Session()
	visit := r.Header.Get("X-Inertia-Visit")
	accountID := models.CurrentAccountID(r)
	if len(visit) != visitIDLength || r.Header.Get("X-Inertia") == "" || accountID == 0 || r.RouteIs("current-account.update", "current-account.destroy", "logout") {
		visit = ""
	}
	now := date.Now(r)
	pending := s.ValueOr(visitResults, []visitResult(nil))
	count := len(pending)
	pending = slices.DeleteFunc(pending, func(result visitResult) bool {
		if !result.Expires.After(now) {
			return true
		}
		if r.Method != http.MethodGet || visit != result.Visit || accountID != result.AccountID {
			return false
		}
		for key, value := range result.Values {
			s.Now(key, value)
		}
		return true
	})
	if len(pending) != count {
		if len(pending) == 0 {
			s.Forget(visitResults)
		} else {
			s.Put(visitResults, pending)
		}
	}
	res := next(r)
	if visit == "" || res.Status < http.StatusMultipleChoices || res.Status >= http.StatusBadRequest || res.Header.Get("Location") == "" {
		return res
	}
	values := map[string]any{}
	for _, key := range []string{"inertia.flash_data", "errors", "_old_input", "status"} {
		if value := s.Get(key); value != nil {
			values[key] = value
			s.Forget(key)
		}
	}
	if len(values) > 0 {
		pending = append(pending, visitResult{Visit: visit, AccountID: accountID, Expires: now.Add(visitLifetime), Values: values})
		s.Put(visitResults, pending[max(0, len(pending)-maxVisitResults):])
	}
	return res
}
