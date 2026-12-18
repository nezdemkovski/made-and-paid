package totp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	step   = 30 * time.Second
	digits = 6
	skew   = 1
)

var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

func NewSecret() string {
	key := make([]byte, 20)
	_, _ = rand.Read(key)
	return encoding.EncodeToString(key)
}

func URI(issuer, account, secret string) string {
	label := url.PathEscape(issuer + ":" + account)
	q := url.Values{"secret": {secret}, "issuer": {issuer}}
	return "otpauth://totp/" + label + "?" + q.Encode()
}

func Code(secret string, at time.Time) (string, error) {
	key, err := encoding.DecodeString(strings.ToUpper(secret))
	if err != nil {
		return "", err
	}
	return code(key, uint64(at.Unix())/uint64(step.Seconds())), nil
}

func Verify(secret, given string, at time.Time) bool {
	key, err := encoding.DecodeString(strings.ToUpper(secret))
	if err != nil || len(given) != digits {
		return false
	}
	counter := uint64(at.Unix()) / uint64(step.Seconds())
	for d := -skew; d <= skew; d++ {
		want := code(key, counter+uint64(int64(d)))
		if subtle.ConstantTimeCompare([]byte(want), []byte(given)) == 1 {
			return true
		}
	}
	return false
}

func code(key []byte, counter uint64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%0*d", digits, value%1_000_000)
}
