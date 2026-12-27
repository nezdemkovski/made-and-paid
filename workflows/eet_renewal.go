package workflows

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/workflow"

	"app/actions"
)

type RenewEetCertificate actions.EetRenewalTarget

func (RenewEetCertificate) WorkflowName() string { return "eet.renew-certificate" }

func StartDueEetRenewals(ctx context.Context) (int, error) {
	targets, err := actions.DueEetRenewals(ctx)
	if err != nil {
		return 0, err
	}
	started := 0
	var failures []error
	for _, target := range targets {
		account, err := actions.WithAccountLocation(ctx, target.AccountID)
		if db.IsNotFound(err) {
			continue
		}
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if actions.CurrentCapabilities(account).Fiscalization != actions.FiscalizationEET {
			continue
		}
		key := fmt.Sprintf("eet.renew-certificate.%d", target.SettingsID)
		result, err := workflow.StartOnce(ctx, key, RenewEetCertificate(target))
		if err != nil {
			failures = append(failures, fmt.Errorf("start EET renewal for account %d: %w", target.AccountID, err))
		} else if result.Outcome == workflow.StartedNew {
			started++
		}
	}
	return started, errors.Join(failures...)
}

func (w RenewEetCertificate) Handle(run *workflow.Run) error {
	target := actions.EetRenewalTarget(w)
	for cycle := 1; ; cycle++ {
		plan, err := run.Step(fmt.Sprintf("prepare renewal %d", cycle), target.Prepare)
		if err != nil {
			return err
		}
		if plan.Action == actions.EetRenewalAcknowledge {
			return run.Do("recover certificate delivery", target.RecoverAcknowledgement)
		}
		again := plan.Action == actions.EetRenewalWait
		if plan.Action == actions.EetRenewalPoll {
			if !plan.WakeAt.IsZero() {
				if err := run.SleepUntil(plan.WakeAt, workflow.Named(fmt.Sprintf("wait to poll %d", cycle))); err != nil {
					return err
				}
			}
			again, err = run.Step(fmt.Sprintf("poll and claim certificate %d", cycle), target.Poll)
			if err != nil {
				return err
			}
		}
		if err := run.Do(fmt.Sprintf("warn owner if due %d", cycle), target.WarnOwner); err != nil || !again {
			return err
		}
		if plan.Action == actions.EetRenewalWait {
			if err := run.SleepUntil(plan.WakeAt, workflow.Named(fmt.Sprintf("wait to retry %d", cycle))); err != nil {
				return err
			}
		}
	}
}
