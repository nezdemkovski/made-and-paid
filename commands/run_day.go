package commands

import (
	"flag"

	"go.laravel.com/date"
)

type runDay struct {
	on date.Date
}

func (d *runDay) Flags(flags *flag.FlagSet) {
	flags.TextVar(&d.on, "date", date.Date{}, "Run as on this `day` (YYYY-MM-DD) instead of each account's today")
}

func (d *runDay) day() *date.Date {
	if d.on.IsZero() {
		return nil
	}
	return &d.on
}
