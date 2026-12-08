package calc

import (
	"fmt"
	"math/big"
)

// Eval computes the exact value of e. Operands are evaluated left to right and
// every intermediate result must be in range. A failed operation returns a
// *Error; an unknown expression or operation is a programming error and returns
// a plain error.
//
// The bool is true when the value went through a float64 step, in which case
// the digits are approximate; any approximate operand makes the result
// approximate.
//
// The returned value may be the same pointer as a Number's Value, so callers
// must not mutate it.
func Eval(e Expr) (*big.Rat, bool, error) {
	switch e := e.(type) {
	case Number:
		return e.Value, false, nil
	case Operation:
		a, aApprox, err := Eval(e.A)
		if err != nil {
			return nil, false, err
		}
		b, bApprox, err := Eval(e.B)
		if err != nil {
			return nil, false, err
		}
		r, approx, err := apply(e.Op, a, b)
		return r, aApprox || bApprox || approx, err
	}
	return nil, false, fmt.Errorf("calc: unknown expression %T", e)
}

// apply computes one operation. The bool is true when the result itself went
// through a float64 step.
func apply(op Op, a, b *big.Rat) (*big.Rat, bool, error) {
	r := new(big.Rat)
	approx := false
	switch op {
	case Add:
		r.Add(a, b)
	case Subtract:
		r.Sub(a, b)
	case Multiply:
		r.Mul(a, b)
	case Divide:
		if b.Sign() == 0 {
			return nil, false, &Error{Kind: DivisionByZero, Op: Divide, Msg: "division by zero"}
		}
		r.Quo(a, b)
	case Percentage:
		r.Mul(a, b)
		r.Quo(r, big.NewRat(100, 1))
	case Power:
		var err error
		if r, approx, err = power(a, b); err != nil {
			return nil, false, err
		}
	case Root:
		var err error
		if r, approx, err = root(a, b); err != nil {
			return nil, false, err
		}
	default:
		return nil, false, fmt.Errorf("calc: unknown operation %q", op)
	}
	if r.Num().BitLen()+r.Denom().BitLen() > maxExactBits {
		r, approx = approximate(r), true
	}
	if !inRange(r) {
		return nil, false, outOfRange(op)
	}
	return r, approx, nil
}

// approxBits is the precision kept once a value outgrows maxExactBits: about 77
// significant digits, far more than the 10 shown, and cheap to operate on.
const approxBits = 256

// approximate rounds x to approxBits of binary precision. Without it, a chain of
// exact operations inside one request could grow its operands without bound.
func approximate(x *big.Rat) *big.Rat {
	r, _ := new(big.Float).SetPrec(approxBits).SetRat(x).Rat(nil)
	return r
}
