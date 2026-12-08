package calc

import (
	"math"
	"math/big"
)

// Bounds that keep a power cheap whatever the operands are.
const (
	// maxDecimalExponent is the largest estimated base-10 exponent of a result
	// that is worth computing; the accepted range ends at 10^100.
	maxDecimalExponent = 101
	// maxExactExponent and maxExactBits limit the exact computation: the whole
	// exponent, and the estimated size of the result in bits.
	maxExactExponent = 1000
	maxExactBits     = 4096
)

// power computes a ^ b. It is exact for a whole b when the work is small and
// otherwise goes through float64, in which case the bool is true.
func power(a, b *big.Rat) (*big.Rat, bool, error) {
	if a.Sign() == 0 {
		switch b.Sign() {
		case 1:
			return new(big.Rat), false, nil
		case 0:
			return big.NewRat(1, 1), false, nil
		}
		return nil, false, &Error{Kind: DivisionByZero, Op: Power, Msg: "zero cannot be raised to a negative power"}
	}
	if b.Sign() == 0 {
		return big.NewRat(1, 1), false, nil
	}
	whole := b.IsInt()
	if a.Sign() < 0 && !whole {
		return nil, false, &Error{Kind: NoRealResult, Op: Power, Msg: "a negative number has no real power with a fractional exponent"}
	}
	absA := new(big.Rat).Abs(a)
	negative := a.Sign() < 0 && b.Num().Bit(0) == 1 // a whole b: the parity comes from the exact integer
	if absA.Cmp(big.NewRat(1, 1)) == 0 {
		// 1 and -1 raised to any whole power need no work, however large b is.
		if negative {
			return big.NewRat(-1, 1), false, nil
		}
		return big.NewRat(1, 1), false, nil
	}

	bf, _ := b.Float64()
	if est := bf * log10Rat(absA); est > maxDecimalExponent || est < -maxDecimalExponent {
		return nil, false, outOfRange(Power)
	}
	if whole && b.Num().IsInt64() && abs64(b.Num().Int64()) <= maxExactExponent {
		n := abs64(b.Num().Int64())
		if int64(a.Num().BitLen()+a.Denom().BitLen())*n <= maxExactBits {
			return exactPower(a, n, b.Sign() < 0), false, nil
		}
	}
	return floatPower(absA, bf, negative)
}

func exactPower(a *big.Rat, n int64, invert bool) *big.Rat {
	exp := big.NewInt(n)
	num := new(big.Int).Exp(a.Num(), exp, nil)
	den := new(big.Int).Exp(a.Denom(), exp, nil)
	if invert {
		num, den = den, num
	}
	return new(big.Rat).SetFrac(num, den)
}

// floatPower computes |a| ^ b in float64 and applies the sign. Near 1 it uses
// exp(b * log1p(|a|-1)), where math.Pow would lose the small difference.
func floatPower(absA *big.Rat, bf float64, negative bool) (*big.Rat, bool, error) {
	var f float64
	if d, near := nearOne(absA); near {
		f = math.Exp(bf * math.Log1p(d))
	} else {
		af, _ := absA.Float64()
		f = math.Pow(af, bf)
	}
	if negative {
		f = -f
	}
	r := new(big.Rat).SetFloat64(f)
	if r == nil {
		return nil, false, outOfRange(Power)
	}
	return r, true, nil
}

// nearOne returns |a|-1 as a float64 and whether it is below 0.5 in magnitude.
func nearOne(absA *big.Rat) (float64, bool) {
	d, _ := new(big.Rat).Sub(absA, big.NewRat(1, 1)).Float64()
	return d, math.Abs(d) < 0.5
}

// log10Rat estimates log10 of a positive number, accurate near 1.
func log10Rat(absA *big.Rat) float64 {
	if d, near := nearOne(absA); near {
		return math.Log1p(d) / math.Ln10
	}
	af, _ := absA.Float64()
	return math.Log10(af)
}

func abs64(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

func outOfRange(op Op) *Error {
	return &Error{Kind: ResultOutOfRange, Op: op, Msg: "result out of range"}
}
