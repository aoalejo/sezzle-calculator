package calc

import (
	"math"
	"math/big"
	"strconv"
)

// maxExactRootDegree is the largest degree for which an exact root is looked
// for; above it the check c^degree would cost more than it is worth.
const maxExactRootDegree = 64

// root computes the degree-th root of b. The degree must be a whole number of
// 2 or more. An odd root of a negative number is the negative of the root of its
// magnitude. The result is exact when it is a short decimal whose power equals
// the radicand, such as 4 for the square root of 16, and otherwise approximate.
func root(degree, b *big.Rat) (*big.Rat, bool, error) {
	if !degree.IsInt() || degree.Cmp(big.NewRat(2, 1)) < 0 {
		return nil, false, &Error{Kind: InvalidRootDegree, Op: Root, Msg: "the root degree must be a whole number of 2 or more"}
	}
	if b.Sign() == 0 {
		return new(big.Rat), false, nil
	}
	odd := degree.Num().Bit(0) == 1
	if b.Sign() < 0 && !odd {
		return nil, false, &Error{Kind: NoRealResult, Op: Root, Msg: "an even root of a negative number has no real result"}
	}

	absB := new(big.Rat).Abs(b)
	bf, _ := absB.Float64()
	var f float64
	switch {
	case degree.Num().Cmp(big.NewInt(2)) == 0:
		f = math.Sqrt(bf)
	case degree.Num().Cmp(big.NewInt(3)) == 0:
		f = math.Cbrt(bf)
	default:
		df, _ := degree.Float64()
		f = math.Pow(bf, 1/df)
	}

	result, approx := new(big.Rat).SetFloat64(f), true
	if degree.Num().IsInt64() && degree.Num().Int64() <= maxExactRootDegree {
		if c := exactRoot(f, degree.Num().Int64(), absB); c != nil {
			result, approx = c, false
		}
	}
	if b.Sign() < 0 {
		result.Neg(result)
	}
	return result, approx, nil
}

// exactRoot reads f at 15 significant digits and returns that decimal if its
// power of the given degree equals absB exactly, or nil if it does not.
func exactRoot(f float64, degree int64, absB *big.Rat) *big.Rat {
	if degree == 2 {
		// Square roots of rationals whose numerator and denominator are perfect
		// squares are exact at any length, not only within float64's 15 digits.
		num, den := new(big.Int).Sqrt(absB.Num()), new(big.Int).Sqrt(absB.Denom())
		if new(big.Int).Mul(num, num).Cmp(absB.Num()) == 0 && new(big.Int).Mul(den, den).Cmp(absB.Denom()) == 0 {
			return new(big.Rat).SetFrac(num, den)
		}
	}
	c, ok := new(big.Rat).SetString(strconv.FormatFloat(f, 'g', 15, 64))
	if !ok {
		return nil
	}
	exp := big.NewInt(degree)
	num := new(big.Int).Exp(c.Num(), exp, nil)
	den := new(big.Int).Exp(c.Denom(), exp, nil)
	if new(big.Rat).SetFrac(num, den).Cmp(absB) != 0 {
		return nil
	}
	return c
}
