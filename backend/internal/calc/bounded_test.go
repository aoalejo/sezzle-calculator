package calc

import (
	"math/big"
	"testing"
	"time"
)

// heavyProduct builds the request a review found taking about 5 s: a chain of
// products over balanced groups of exact powers (1.001^204 and 0.999^204), 64
// levels deep, the most that fits in the 16 KB body limit.
func heavyProduct() Expr {
	pow := func(i int) Expr {
		base := big.NewRat(1001, 1000)
		if i%2 == 1 {
			base = big.NewRat(999, 1000)
		}
		return Operation{Op: Power, A: Number{Value: base}, B: Number{Value: big.NewRat(204, 1)}}
	}
	mul := func(a, b Expr) Expr { return Operation{Op: Multiply, A: a, B: b} }
	group := func() Expr { return mul(mul(pow(0), pow(1)), mul(pow(2), pow(3))) }
	e := group()
	for i := 0; i < 61; i++ {
		e = mul(group(), e)
	}
	return e
}

func TestLargeExactValuesBecomeApproximate(t *testing.T) {
	start := time.Now()
	x, approx, err := Eval(heavyProduct())
	elapsed := time.Since(start)
	if err != nil {
		t.Fatal(err)
	}
	if !approx {
		t.Error("approx = false, want true once a value outgrows the exact budget")
	}
	if bits := x.Num().BitLen() + x.Denom().BitLen(); bits > 2*maxExactBits {
		t.Errorf("result has %d bits, want at most %d", bits, 2*maxExactBits)
	}
	s, err := Format(x, approx)
	if err != nil {
		t.Fatal(err)
	}
	if len(s) > 12 {
		t.Errorf("Format = %q, want at most 10 significant digits", s)
	}
	if elapsed > time.Second {
		t.Errorf("Eval took %v, want well under a second", elapsed)
	}
}

func TestSmallExactValuesStayExact(t *testing.T) {
	// 1.001^204 needs about 4 060 bits: still exact.
	x, approx, err := Eval(Operation{Op: Power, A: Number{Value: big.NewRat(1001, 1000)}, B: Number{Value: big.NewRat(204, 1)}})
	if err != nil {
		t.Fatal(err)
	}
	if approx {
		t.Error("approx = true, want an exact value within the budget")
	}
	if x.Denom().Cmp(new(big.Int).Exp(big.NewInt(10), big.NewInt(612), nil)) != 0 {
		t.Errorf("denominator = %v, want 10^612", x.Denom())
	}
}
