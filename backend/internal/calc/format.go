package calc

import (
	"math/big"
	"strings"
)

// significantDigits is the precision of values that do not terminate.
const significantDigits = 10

// Format renders x as the decimal text returned by the API. A terminating
// decimal is written in full unless approx is true. Any other value, and every
// approximate one (whose digits are float64 noise), is rounded to 10
// significant digits. Format expects x to be in range, which Eval guarantees; the only
// range check it makes is on a rounded result whose magnitude reaches 10^100,
// which is a ResultOutOfRange error.
func Format(x *big.Rat, approx bool) (string, error) {
	if n, exact := x.FloatPrec(); exact && !approx {
		return x.FloatString(n), nil
	}
	s := roundSig(x, significantDigits, approx)
	rounded, _ := new(big.Rat).SetString(s) // roundSig always writes plain decimal text
	if new(big.Rat).Abs(rounded).Cmp(maxMagnitude) >= 0 {
		return "", &Error{Kind: ResultOutOfRange, Msg: "result out of range"}
	}
	return s, nil
}

// roundSig rounds x to the given number of significant digits, halves away
// from zero, and drops trailing zeros after the decimal point. An exact value
// keeps all its integer digits; an approximate one (approx) is also rounded
// in the integer part, padding with zeros.
func roundSig(x *big.Rat, digits int, approx bool) string {
	exp := decimalExponent(new(big.Rat).Abs(x))
	if approx && exp >= digits {
		return roundInteger(x, exp-digits+1)
	}
	places := max(0, digits-1-exp)
	s := x.FloatString(places)
	if strings.Contains(s, ".") {
		s = strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
	}
	return s
}

// decimalExponent returns floor(log10(x)) for a non-negative x. With e the
// difference of the numerator and denominator digit counts, the true exponent
// is e or e-1, so one comparison against 10^e corrects the estimate.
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

// roundInteger rounds x to a multiple of 10^shift, halves away from zero.
func roundInteger(x *big.Rat, shift int) string {
	den := new(big.Int).Mul(x.Denom(), pow10(int64(shift)))
	num := new(big.Int).Abs(x.Num())
	q := new(big.Int).Quo(new(big.Int).Add(new(big.Int).Lsh(num, 1), den), new(big.Int).Lsh(den, 1))
	s := q.String() + strings.Repeat("0", shift)
	if x.Sign() < 0 {
		s = "-" + s
	}
	return s
}
