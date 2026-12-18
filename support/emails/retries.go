package emails

import "time"

var RetryAfter = []time.Duration{5 * time.Minute, 30 * time.Minute}

func Retries(attempts int) (time.Duration, bool) {
	if attempts < 1 || attempts > len(RetryAfter) {
		return 0, false
	}
	return RetryAfter[attempts-1], true
}
