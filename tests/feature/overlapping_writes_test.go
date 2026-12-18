package feature_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/actions"
	"app/models"
	"app/support/apierr"
)

func overlappingWrites(t *testing.T, base context.Context, first, second func(context.Context) error) error {
	t.Helper()
	done := make(chan error, 1)
	var result error
	var started, finished bool
	err := db.Transaction(base, func(ctx context.Context) error {
		if err := first(ctx); err != nil {
			return err
		}
		started = true
		go func() { done <- second(base) }()
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case result = <-done:
				finished = true
				return nil
			case <-base.Done():
				return base.Err()
			case <-ticker.C:
				waiting, err := db.SelectOne[bool](ctx, "select exists(select 1 from pg_stat_activity where pg_backend_pid() = any(pg_blocking_pids(pid)))")
				if err != nil || waiting {
					return err
				}
			}
		}
	})
	if started && !finished {
		result = <-done
	}
	if err != nil || base.Err() != nil {
		t.Fatalf("first write %v, context %v", err, base.Err())
	}
	return result
}

func hasErrorCode(err error, want string) bool {
	problem, ok := errors.AsType[*apierr.Error](err)
	return ok && problem.Code == want
}

func TestConcurrentOrderedEstimateCannotBeRejected(t *testing.T) {
	c, user := committedClient(t)
	a := memberOf(c, user, models.RoleOwner, "Studio")
	removeCommittedRow(t, c, "accounts", a.ID)
	web := c.ActingAs(&user)
	buyer := asseco(t, web)
	doc := offer(t, web, estimateForm(buyer.ID, nil))
	ctx, cancel := context.WithTimeout(c.Context(), 10*time.Second)
	defer cancel()
	err := overlappingWrites(t, ctx, func(ctx context.Context) error { return actions.OrderEstimate(ctx, a.ID, doc.ID) }, func(ctx context.Context) error { return actions.RejectEstimate(ctx, a.ID, doc.ID) })
	if !hasErrorCode(err, "ESTIMATE_STATE_UNCHANGED") {
		t.Fatalf("RejectEstimate after OrderEstimate: %v", err)
	}
	c.AssertDatabaseHas("estimates", db.Values{"id": doc.ID, "status": models.EstimateOrdered, "rejected_at": nil})
}

func TestConcurrentLockedExpenseCannotBeTrashed(t *testing.T) {
	c, user := committedClient(t)
	a := memberOf(c, user, models.RoleOwner, "Studio")
	removeCommittedRow(t, c, "accounts", a.ID)
	web := c.ActingAs(&user)
	buyer := asseco(t, web)
	doc := record(t, web, expenseForm(buyer.ID, nil))
	ctx, cancel := context.WithTimeout(c.Context(), 10*time.Second)
	defer cancel()
	err := overlappingWrites(t, ctx, func(ctx context.Context) error { return actions.LockExpense(ctx, a.ID, doc.ID) }, func(ctx context.Context) error { return actions.TrashExpense(ctx, a.ID, doc.ID) })
	if !hasErrorCode(err, "EXPENSE_LOCKED") {
		t.Fatalf("TrashExpense after LockExpense: %v", err)
	}
	c.AssertDatabaseHas("expenses", db.Values{"id": doc.ID, "deleted_at": nil})
}
