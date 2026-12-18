package monthlysummary

import (
	"go.laravel.com/web"

	"app/actions"
	"app/support/toast"
)

type MonthlySummaryForm struct {
	MonthlySummary *bool `json:"monthly_summary,omitempty"`
}

func Update(r *web.Request, userID int64) error {
	form, err := r.Bind[MonthlySummaryForm]()
	if err != nil || form.MonthlySummary == nil {
		return err
	}
	changed, err := actions.SetMonthlySummary(r, userID, *form.MonthlySummary)
	if err != nil || !changed {
		return err
	}
	if *form.MonthlySummary {
		toast.Flash(r, "MONTHLY_SUMMARY_ON")
	} else {
		toast.Flash(r, "MONTHLY_SUMMARY_OFF")
	}
	return nil
}
