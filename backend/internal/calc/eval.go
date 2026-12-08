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
// The returned value may be the same pointer as a Number's Value, so callers
// must not mutate it.
func Eval(e Expr) (*big.Rat, error) {
	switch e := e.(type) {
	case Number:
		return e.Value, nil
	case Operation:
		a, err := Eval(e.A)
		if err != nil {
			return nil, err
		}
		b, err := Eval(e.B)
		if err != nil {
			return nil, err
		}
		return apply(e.Op, a, b)
	}
	return nil, fmt.Errorf("calc: unknown expression %T", e)
}

func apply(op Op, a, b *big.Rat) (*big.Rat, error) {
	r := new(big.Rat)
	switch op {
	case Add:
		r.Add(a, b)
	case Subtract:
		r.Sub(a, b)
	case Multiply:
		r.Mul(a, b)
	case Divide:
		if b.Sign() == 0 {
			return nil, &Error{Kind: DivisionByZero, Op: Divide, Msg: "division by zero"}
		}
		r.Quo(a, b)
	case Percentage:
		r.Mul(a, b)
		r.Quo(r, big.NewRat(100, 1))
	default:
		return nil, fmt.Errorf("calc: unknown operation %q", op)
	}
	if !InRange(r) {
		return nil, &Error{Kind: ResultOutOfRange, Op: op, Msg: "result out of range"}
	}
	return r, nil
}
