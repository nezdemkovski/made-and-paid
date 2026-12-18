package recovery

import (
	"crypto/rand"
	"encoding/hex"
	"slices"
)

const count = 10

func NewCodes() []string {
	codes := make([]string, count)
	for i := range codes {
		b := make([]byte, 6)
		_, _ = rand.Read(b)
		h := hex.EncodeToString(b)
		codes[i] = h[:6] + "-" + h[6:]
	}
	return codes
}

func Redeem(codes []string, given string) ([]string, bool) {
	i := slices.Index(codes, given)
	if i < 0 {
		return codes, false
	}
	return slices.Delete(slices.Clone(codes), i, i+1), true
}
