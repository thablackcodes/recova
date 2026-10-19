package money

import (
	"errors"
	"fmt"
	"strings"
)

type Currency string

const (
	NGN Currency = "NGN"
)

func (c Currency) MinorUnitsPerMajor() int64 {
	switch c {
	case "JPY", "KRW":
		return 1
	default:
		return 100
	}
}

type Money struct {
	amountMinor int64
	currency    Currency
}

var ErrCurrencyMismatch = errors.New("money: currency mismatch")

func New(amountMinor int64, currency Currency) Money {
	return Money{amountMinor: amountMinor, currency: currency}
}

func FromMajor(major string, currency Currency) (Money, error) {
	major = strings.TrimSpace(major)
	if major == "" {
		return Money{}, errors.New("money: empty amount")
	}

	neg := false
	if strings.HasPrefix(major, "-") {
		neg = true
		major = major[1:]
	}

	whole, frac, _ := strings.Cut(major, ".")
	scale := currency.MinorUnitsPerMajor()

	wholeVal, err := parseDigits(whole)
	if err != nil {
		return Money{}, err
	}
	if int64(len(frac)) > digitsFor(scale) {
		frac = frac[:digitsFor(scale)]
	}
	for int64(len(frac)) < digitsFor(scale) {
		frac += "0"
	}
	fracVal := int64(0)
	if frac != "" {
		fracVal, err = parseDigits(frac)
		if err != nil {
			return Money{}, err
		}
	}

	minor := wholeVal*scale + fracVal
	if neg {
		minor = -minor
	}
	return New(minor, currency), nil
}

func digitsFor(scale int64) int64 {
	switch scale {
	case 1:
		return 0
	case 100:
		return 2
	case 1000:
		return 3
	default:
		return 2
	}
}

func parseDigits(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	var v int64
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("money: invalid digit %q", r)
		}
		v = v*10 + int64(r-'0')
	}
	return v, nil
}

func (m Money) AmountMinor() int64 { return m.amountMinor }

func (m Money) Currency() Currency { return m.currency }

func (m Money) Add(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrencyMismatch
	}
	return New(m.amountMinor+other.amountMinor, m.currency), nil
}

func (m Money) String() string {
	scale := m.currency.MinorUnitsPerMajor()
	if scale == 1 {
		return fmt.Sprintf("%d %s", m.amountMinor, m.currency)
	}
	neg := m.amountMinor < 0
	abs := m.amountMinor
	if neg {
		abs = -abs
	}
	sign := ""
	if neg {
		sign = "-"
	}
	return fmt.Sprintf("%s%d.%02d %s", sign, abs/scale, abs%scale, m.currency)
}
