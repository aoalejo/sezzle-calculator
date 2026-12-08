package calc

import (
	"math/big"
	"regexp"
	"strings"
)

// plainDecimal matches the literals accepted for operands: an optional minus
// sign, an integer part without leading zeros, and an optional fraction.
// frontend/src/api/serialize.ts checks the same pattern before sending.
var plainDecimal = regexp.MustCompile(`^-?(0|[1-9]\d*)(\.\d+)?$`)

// minMagnitude and maxMagnitude bound the non-zero magnitudes accepted by inRange.
var (
	minMagnitude = new(big.Rat).SetFrac(big.NewInt(1), pow10(100))
	maxMagnitude = new(big.Rat).SetInt(pow10(100))
)

// ParseNumber converts a plain decimal literal such as "-0.25" into an exact
// rational. It rejects exponent notation and other forms that big.Rat would
// accept, and it rejects values outside the range checked by inRange.
func ParseNumber(literal string) (*big.Rat, error) {
	if !plainDecimal.MatchString(literal) {
		msg := "not a plain decimal number"
		if strings.ContainsAny(literal, "eE") {
			msg = "exponent notation is not supported, write the number in plain decimal"
		}
		return nil, &Error{Kind: InvalidNumber, Msg: msg}
	}
	x, _ := new(big.Rat).SetString(literal) // cannot fail once the literal matches plainDecimal
	if !inRange(x) {
		return nil, &Error{Kind: NumberOutOfRange, Msg: "number must be zero or have a magnitude from 1e-100 up to below 1e100"}
	}
	return x, nil
}

// inRange reports whether x is zero or has a magnitude in [10^-100, 10^100).
func inRange(x *big.Rat) bool {
	if x.Sign() == 0 {
		return true
	}
	abs := new(big.Rat).Abs(x)
	return abs.Cmp(minMagnitude) >= 0 && abs.Cmp(maxMagnitude) < 0
}

func pow10(n int64) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(n), nil)
}
