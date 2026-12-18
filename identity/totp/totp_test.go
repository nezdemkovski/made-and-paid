package totp

import (
	"testing"
	"time"
)

func TestRFC6238Vectors(t *testing.T) {
	t.Parallel()
	secret := encoding.EncodeToString([]byte("12345678901234567890"))
	for _, tc := range []struct {
		unix int64
		want string
	}{
		{59, "287082"},
		{1111111109, "081804"},
		{1234567890, "005924"},
		{2000000000, "279037"},
	} {
		got, err := Code(secret, time.Unix(tc.unix, 0))
		if err != nil || got != tc.want {
			t.Errorf("at %d: %s, want %s (%v)", tc.unix, got, tc.want, err)
		}
	}
}

func TestVerifyAllowsOneStepOfClockSkew(t *testing.T) {
	t.Parallel()
	secret := encoding.EncodeToString([]byte("12345678901234567890"))
	now := time.Unix(1_800_000_000, 0)
	previous, _ := Code(secret, now.Add(-step))
	stale, _ := Code(secret, now.Add(-3*step))
	if !Verify(secret, previous, now) || Verify(secret, stale, now) || Verify(secret, "12345", now) {
		t.Fatal("skew window")
	}
}
