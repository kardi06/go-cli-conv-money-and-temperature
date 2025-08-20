package money

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

// Amount in "cents" (minor units). For currencies without fractional (e.g., IDR),
// we still treat 1 unit = 100 "cents" for exercise consistency.
type Amount int64

// Parse decimal string into cents (minor units) without float.
// Supports up to 2 decimals, optional thousands separators like 1,500.25
var decRe = regexp.MustCompile(`^\s*([0-9]{1,3}(?:,[0-9]{3})*|[0-9]+)(?:\.([0-9]{1,2}))?\s*$`)

func ParseToCents(s string) (Amount, error) {
	m := decRe.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("invalid amount: %q", s)
	}
	intPart := strings.ReplaceAll(m[1], ",", "")
	frac := "00"
	if len(m) >= 3 && m[2] != "" {
		if len(m[2]) == 1 {
			frac = m[2] + "0"
		} else {
			frac = m[2]
		}
	}
	var cents big.Int
	// cents = intPart*100 + frac
	var ip big.Int
	if _, ok := ip.SetString(intPart, 10); !ok {
		return 0, fmt.Errorf("invalid integer part")
	}
	ip.Mul(&ip, big.NewInt(100))
	var fp big.Int
	if _, ok := fp.SetString(frac, 10); !ok {
		return 0, fmt.Errorf("invalid fractional part")
	}
	cents.Add(&ip, &fp)
	if !cents.IsInt64() {
		return 0, fmt.Errorf("amount overflow")
	}
	return Amount(cents.Int64()), nil
}

func FormatCents(a Amount, code string) string {
	sign := ""
	val := int64(a)
	if val < 0 {
		sign = "-"
		val = -val
	}
	intPart := val / 100
	frac := val % 100
	// simple thousands formatting
	s := fmt.Sprintf("%d", intPart)
	var out []byte
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, c)
	}
	return fmt.Sprintf("%s%s %s.%02d", sign, strings.ToUpper(code), string(out), frac)
}

// Rate as rational number to avoid float.
// We store rates as map["FROM->TO"] = *big.Rat (e.g., "IDR->USD")
type Table map[string]*big.Rat

func Key(from, to string) string { return strings.ToUpper(from) + "->" + strings.ToUpper(to) }

// Example rate table (STATIC for exercise; do not use for real money!)
// Adjust as needed. These are dummy-ish and for demonstration only.
func ExampleRates() Table {
	return Table{
		// Suppose: 1 USD = 15000 IDR
		"USD->IDR": big.NewRat(15000, 1),
		"IDR->USD": big.NewRat(1, 15000),

		// Suppose: 1 EUR = 1.1 USD
		"EUR->USD": big.NewRat(11, 10),
		"USD->EUR": big.NewRat(10, 11),
	}
}

// Convert cents using rational rate with half-up rounding.
func ConvertCents(from, to string, amountCents Amount, rates Table) (Amount, error) {
	if strings.EqualFold(from, to) {
		return amountCents, nil
	}
	r := rates[Key(from, to)]
	if r == nil {
		return 0, fmt.Errorf("no rate for %s->%s", from, to)
	}
	// amountCents * rate
	num := new(big.Rat).Mul(new(big.Rat).SetInt64(int64(amountCents)), r)

	// half-up rounding to cents
	f, _ := num.Float64()
	if f >= 0 {
		f = f + 0.5
	} else {
		f = f - 0.5
	}
	res := int64(f)

	return Amount(res), nil
}
