package emails

import (
	"errors"
	"regexp"
	"strings"
)

const MaxCopies = 3

var (
	ErrTooManyAddresses = errors.New("too many addresses")
	address             = regexp.MustCompile(`^[^\s@,;]+@[^\s@,;]+\.[^\s@,;]+$`)
	separators          = regexp.MustCompile(`[,;\s]+`)
)

type InvalidAddressError struct {
	Address string
}

func (e *InvalidAddressError) Error() string { return "invalid email address " + e.Address }

func ParseAddresses(value string, max int) ([]string, error) {
	list := []string{}
	for _, part := range separators.Split(strings.TrimSpace(value), -1) {
		if part != "" {
			list = append(list, part)
		}
	}
	if len(list) > max {
		return nil, ErrTooManyAddresses
	}
	for _, a := range list {
		if !address.MatchString(a) {
			return nil, &InvalidAddressError{Address: a}
		}
	}
	return list, nil
}
