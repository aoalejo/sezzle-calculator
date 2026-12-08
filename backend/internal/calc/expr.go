// Package calc holds the exact arithmetic behind the calculator API. It has no
// knowledge of HTTP.
package calc

import "math/big"

// Expr is a number or an operation applied to two expressions.
type Expr interface{ isExpr() }

// Number is a literal operand. Value is never nil: the decoder builds it with
// ParseNumber. Number and Operation implement Expr with value receivers, so
// build and type-switch on values, not pointers.
type Number struct {
	Value *big.Rat
}

// Operation applies Op to the operands A and B.
type Operation struct {
	Op Op
	A  Expr
	B  Expr
}

func (Number) isExpr()    {}
func (Operation) isExpr() {}

// Op names a binary arithmetic operation.
type Op string

// The supported operations, using their wire names.
const (
	Add      Op = "add"
	Subtract Op = "subtract"
	Multiply Op = "multiply"
	Divide   Op = "divide"

	Percentage Op = "percentage"
	Power      Op = "power"
	Root       Op = "root"
)

// ParseOp reports whether s names one of the supported operations. The match is
// exact and case-sensitive.
func ParseOp(s string) (Op, bool) {
	switch op := Op(s); op {
	case Add, Subtract, Multiply, Divide, Percentage, Power, Root:
		return op, true
	}
	return "", false
}
