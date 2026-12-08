package calc

import (
	"math/big"
	"strings"
)

// significantDigits is the precision of values that do not terminate.
const significantDigits = 10

// Format renders x as the decimal text returned by the API. A terminating
// decimal is written in full. Any other value is rounded to 10 significant
// digits; a rounded value of 10^100 or more is a ResultOutOfRange error.
func Format(x *big.Rat) (string, error) {
	if n, exact := x.FloatPrec(); exact {
		return x.FloatString(n), nil
	}
	s := roundSig(x, significantDigits)
	rounded, _ := new(big.Rat).SetString(s) // roundSig always writes plain decimal text
	if new(big.Rat).Abs(rounded).Cmp(maxMagnitude) >= 0 {
		return "", &Error{Kind: ResultOutOfRange, Msg: "result out of range"}
	}
	return s, nil
}

// roundSig rounds x to the given number of significant digits, halves away
// from zero, and drops trailing zeros after the decimal point.
func roundSig(x *big.Rat, digits int) string {
	places := max(0, digits-1-decimalExponent(new(big.Rat).Abs(x)))
	s := x.FloatString(places)
	if strings.Contains(s, ".") {
		s = strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
	}
	return s
}

// decimalExponent returns floor(log10(x)) for a non-negative x. The estimate
// comes from the digit counts of the numerator and denominator, which is off by
// at most one, so one comparison corrects it.
func decimalExponent(x *big.Rat) int {
	e := len(x.Num().String()) - len(x.Denom().String())
	if x.Cmp(pow10Rat(e)) < 0 {
		e--
	}
	return e
}

func pow10Rat(e int) *big.Rat {
	if e >= 0 {
		return new(big.Rat).SetInt(pow10(int64(e)))
	}
	return new(big.Rat).SetFrac(big.NewInt(1), pow10(int64(-e)))
}
