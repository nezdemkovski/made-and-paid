package documents

import (
	"testing"

	"github.com/invopop/gobl/num"
	gobltax "github.com/invopop/gobl/tax"
)

func rateTotal(percent int64, base int64) *gobltax.RateTotal {
	p := num.MakePercentage(percent, 2)
	return &gobltax.RateTotal{Percent: &p, Base: num.MakeAmount(base, 0)}
}

func TestLocalVATRowsAreMatchedByRate(t *testing.T) {
	t.Parallel()
	local := []*gobltax.RateTotal{rateTotal(12, 2441), rateTotal(21, 4882)}
	if l := matching(local, rateTotal(21, 200)); l == nil || l.Base.String() != "4882" {
		t.Fatalf("matched %+v", l)
	}
	if l := matching(local, rateTotal(0, 100)); l != nil {
		t.Fatalf("matched %+v", l)
	}
}
