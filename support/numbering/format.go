package numbering

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/date"
)

type Problem string

const (
	ProblemToken    Problem = "token"
	ProblemLiteral  Problem = "literal"
	ProblemSequence Problem = "sequence"
)

type FormatError struct {
	Problem      Problem
	Message      string
	UnknownToken *string
}

func (e *FormatError) Error() string { return e.Message }

type tokenKind int

const (
	literal tokenKind = iota
	year
	shortYear
	month
	sequence
)

type token struct {
	kind   tokenKind
	text   string
	digits int
}

var (
	literalChars = regexp.MustCompile(`^[-0-9A-Z]*$`)
	sequenceRun  = regexp.MustCompile(`^d{1,10}$`)
)

func parse(format string) ([]token, error) {
	parts := strings.Split(format, "#")
	if len(parts)%2 == 0 {
		return nil, &FormatError{Problem: ProblemToken, Message: "Unclosed # token in the number format"}
	}
	var tokens []token
	sequences := 0
	for i, part := range parts {
		switch {
		case i%2 == 0:
			if !literalChars.MatchString(part) {
				return nil, &FormatError{Problem: ProblemLiteral, Message: "The number format may contain only hyphens, digits and capital letters A–Z"}
			}
			if part != "" {
				tokens = append(tokens, token{kind: literal, text: part})
			}
		case part == "yyyy":
			tokens = append(tokens, token{kind: year, digits: len(part)})
		case part == "yy":
			tokens = append(tokens, token{kind: shortYear, digits: len(part)})
		case part == "mm":
			tokens = append(tokens, token{kind: month, digits: len(part)})
		case sequenceRun.MatchString(part):
			tokens = append(tokens, token{kind: sequence, digits: len(part)})
			sequences++
		default:
			return nil, &FormatError{Problem: ProblemToken, Message: fmt.Sprintf("Unknown token #%s# in the number format", part), UnknownToken: &part}
		}
	}
	if sequences != 1 {
		return nil, &FormatError{Problem: ProblemSequence, Message: "The number format must contain exactly one sequence number #d…#"}
	}
	return tokens, nil
}

func Validate(format string) error {
	_, err := parse(format)
	return err
}

func Render(format string, issuedOn date.Date, seq int) (string, error) {
	tokens, err := parse(format)
	if err != nil {
		return "", err
	}
	day := issuedOn.String()
	var b strings.Builder
	for _, t := range tokens {
		switch t.kind {
		case literal:
			b.WriteString(t.text)
		case year:
			b.WriteString(day[:4])
		case shortYear:
			b.WriteString(day[2:4])
		case month:
			b.WriteString(day[5:7])
		case sequence:
			b.WriteString(fmt.Sprintf("%0*d", t.digits, seq))
		}
	}
	return b.String(), nil
}

func ParseNumber(format, number string, issuedOn date.Date) (period string, seq int, ok bool) {
	tokens, err := parse(format)
	if err != nil {
		return "", 0, false
	}
	var y, m string
	for _, t := range tokens {
		if t.kind == literal {
			number, ok = strings.CutPrefix(number, t.text)
			if !ok {
				return "", 0, false
			}
			continue
		}
		width := t.digits
		if len(number) < width {
			return "", 0, false
		}
		part := number[:width]
		number = number[width:]
		for _, c := range part {
			if c < '0' || c > '9' {
				return "", 0, false
			}
		}
		switch t.kind {
		case year:
			y = part
		case shortYear:
			y = issuedOn.String()[:2] + part
		case month:
			m = part
		case sequence:
			seq, err = strconv.Atoi(part)
		}
	}
	if m != "" {
		if y == "" {
			y = issuedOn.String()[:4]
		}
		y += "-" + m
	}
	return y, seq, number == "" && err == nil
}

func MaxSequence(format string) (int, error) {
	tokens, err := parse(format)
	if err != nil {
		return 0, err
	}
	for _, t := range tokens {
		if t.kind == sequence {
			max := 1
			for range t.digits {
				max *= 10
			}
			return max - 1, nil
		}
	}
	return 0, nil
}

func Period(format string, issuedOn date.Date) (string, error) {
	tokens, err := parse(format)
	if err != nil {
		return "", err
	}
	day := issuedOn.String()
	period := ""
	for _, t := range tokens {
		switch t.kind {
		case month:
			return day[:7], nil
		case year, shortYear:
			period = day[:4]
		}
	}
	return period, nil
}

func PaymentReference(number string) string {
	var digits strings.Builder
	for _, r := range number {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}
	s := digits.String()
	if len(s) > 10 {
		s = s[len(s)-10:]
	}
	return s
}

func Examples(format string, issuedOn date.Date) []string {
	last, err := MaxSequence(format)
	if err != nil {
		return []string{}
	}
	out := make([]string, 0, 3)
	for _, seq := range []int{1, 2, last} {
		n, _ := Render(format, issuedOn, seq)
		out = append(out, n)
	}
	return out
}

type FormatPreview struct {
	Problem  *Problem `json:"problem"`
	Examples []string `json:"examples"`
}

func Preview(format string, issuedOn date.Date) FormatPreview {
	var fe *FormatError
	if errors.As(Validate(format), &fe) {
		return FormatPreview{Problem: &fe.Problem, Examples: []string{}}
	}
	return FormatPreview{Examples: Examples(format, issuedOn)}
}
