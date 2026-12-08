package calc

import (
	"errors"
	"strings"
	"testing"
)

func lit(t *testing.T, literal string) Expr {
	t.Helper()
	x, err := ParseNumber(literal)
	if err != nil {
		t.Fatalf("ParseNumber(%q) error = %v", literal, err)
	}
	return Number{Value: x}
}

func pow10Lit(t *testing.T, n int) Expr {
	t.Helper()
	return lit(t, "1"+strings.Repeat("0", n))
}

func TestEvalValues(t *testing.T) {
	tests := []struct {
		name string
		expr Expr
		want string
	}{
		{"number", lit(t, "-0.25"), "-1/4"},
		{"0.1 + 0.2", Operation{Op: Add, A: lit(t, "0.1"), B: lit(t, "0.2")}, "3/10"},
		{"1 / 3 * 3", Operation{Op: Multiply, A: Operation{Op: Divide, A: lit(t, "1"), B: lit(t, "3")}, B: lit(t, "3")}, "1"},
		{"1 - 1 / 3 * 3", Operation{Op: Subtract, A: lit(t, "1"), B: Operation{Op: Multiply, A: Operation{Op: Divide, A: lit(t, "1"), B: lit(t, "3")}, B: lit(t, "3")}}, "0"},
		{"10 - 4 / 2", Operation{Op: Subtract, A: lit(t, "10"), B: Operation{Op: Divide, A: lit(t, "4"), B: lit(t, "2")}}, "8"},
		{"subtract to negative", Operation{Op: Subtract, A: lit(t, "1"), B: lit(t, "2.5")}, "-3/2"},
		{"15 % of 200", Operation{Op: Percentage, A: lit(t, "15"), B: lit(t, "200")}, "30"},
		{"12.5 % of 8", Operation{Op: Percentage, A: lit(t, "12.5"), B: lit(t, "8")}, "1"},
		{"1 % of 3 stays exact", Operation{Op: Percentage, A: lit(t, "1"), B: lit(t, "3")}, "3/100"},
		{"divide to fraction", Operation{Op: Divide, A: lit(t, "1"), B: lit(t, "3")}, "1/3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _, err := Eval(tt.expr)
			if err != nil {
				t.Fatalf("Eval error = %v", err)
			}
			if got.RatString() != tt.want {
				t.Errorf("Eval = %s, want %s", got.RatString(), tt.want)
			}
		})
	}
}

func TestEvalErrors(t *testing.T) {
	tests := []struct {
		name     string
		expr     Expr
		wantKind Kind
		wantOp   Op
	}{
		{"division by zero on the right", Operation{Op: Add, A: lit(t, "1"), B: Operation{Op: Divide, A: lit(t, "2"), B: lit(t, "0")}}, DivisionByZero, Divide},
		{"percentage out of range", Operation{Op: Percentage, A: pow10Lit(t, 99), B: pow10Lit(t, 99)}, ResultOutOfRange, Percentage},
		{"product out of range", Operation{Op: Multiply, A: pow10Lit(t, 60), B: pow10Lit(t, 60)}, ResultOutOfRange, Multiply},
		{"intermediate out of range that a division would bring back", Operation{Op: Divide, A: Operation{Op: Multiply, A: pow10Lit(t, 60), B: pow10Lit(t, 60)}, B: pow10Lit(t, 60)}, ResultOutOfRange, Multiply},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := Eval(tt.expr)
			assertKind(t, err, tt.wantKind)
			var calcErr *Error
			if errors.As(err, &calcErr) && calcErr.Op != tt.wantOp {
				t.Errorf("Op = %q, want %q", calcErr.Op, tt.wantOp)
			}
		})
	}
}

func TestEvalDoesNotMutateOperands(t *testing.T) {
	three := lit(t, "3")
	if _, _, err := Eval(Operation{Op: Divide, A: three, B: lit(t, "2")}); err != nil {
		t.Fatalf("Eval error = %v", err)
	}
	if got := three.(Number).Value.RatString(); got != "3" {
		t.Errorf("operand changed to %s, want 3", got)
	}
}

func TestEvalSameOperandTwice(t *testing.T) {
	x := lit(t, "3")
	got, _, err := Eval(Operation{Op: Add, A: x, B: x})
	if err != nil {
		t.Fatalf("Eval error = %v", err)
	}
	if got.RatString() != "6" {
		t.Errorf("Eval = %s, want 6", got.RatString())
	}
	if after := x.(Number).Value.RatString(); after != "3" {
		t.Errorf("operand changed to %s, want 3", after)
	}
}

func TestEvalLeftErrorWins(t *testing.T) {
	divides := Operation{Op: Divide, A: lit(t, "1"), B: lit(t, "0")}
	overflows := Operation{Op: Multiply, A: pow10Lit(t, 60), B: pow10Lit(t, 60)}

	tests := []struct {
		name     string
		expr     Expr
		wantKind Kind
	}{
		{"left division by zero, right out of range", Operation{Op: Add, A: divides, B: overflows}, DivisionByZero},
		{"left out of range, right division by zero", Operation{Op: Add, A: overflows, B: divides}, ResultOutOfRange},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := Eval(tt.expr)
			assertKind(t, err, tt.wantKind)
		})
	}
}

type bogusExpr struct{}

func (bogusExpr) isExpr() {}

func TestEvalProgrammingErrors(t *testing.T) {
	tests := []struct {
		name string
		expr Expr
	}{
		{"unknown expression type", bogusExpr{}},
		{"unknown operation", Operation{Op: "mod", A: lit(t, "1"), B: lit(t, "2")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := Eval(tt.expr)
			if err == nil {
				t.Fatal("Eval error = nil, want an error")
			}
			var calcErr *Error
			if errors.As(err, &calcErr) {
				t.Errorf("error = %v is a *Error, want a plain programming error", err)
			}
		})
	}
}
