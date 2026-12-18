package recovery

import (
	"regexp"
	"slices"
	"testing"
)

func TestTenUniqueCodesOfTwoHexGroups(t *testing.T) {
	t.Parallel()
	codes := NewCodes()
	format := regexp.MustCompile(`^[0-9a-f]{6}-[0-9a-f]{6}$`)
	if len(codes) != 10 || len(slices.Compact(slices.Sorted(slices.Values(codes)))) != 10 {
		t.Fatalf("codes %v", codes)
	}
	for _, c := range codes {
		if !format.MatchString(c) {
			t.Errorf("code %q", c)
		}
	}
}

func TestRedeemUsesACodeOnce(t *testing.T) {
	t.Parallel()
	codes := []string{"aaaaaa-000001", "bbbbbb-000002"}
	left, ok := Redeem(codes, "bbbbbb-000002")
	if !ok || !slices.Equal(left, []string{"aaaaaa-000001"}) || len(codes) != 2 {
		t.Fatalf("left %v, ok %v, original %v", left, ok, codes)
	}
	if _, ok := Redeem(left, "bbbbbb-000002"); ok {
		t.Fatal("redeemed twice")
	}
}
