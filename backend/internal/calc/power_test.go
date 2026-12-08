package calc

import (
	"math/big"
	"strings"
	"testing"
	"time"
)

func op(t *testing.T, o Op, a, b string) Expr {
	t.Helper()
	return Operation{Op: o, A: lit(t, a), B: lit(t, b)}
}

// run evaluates and formats e, the way the HTTP handler does.
func run(t *testing.T, e Expr) (string, bool, error) {
	t.Helper()
	x, approx, err := Eval(e)
	if err != nil {
		return "", false, err
	}
	s, err := Format(x, approx)
	return s, approx, err
}

func TestPowerValues(t *testing.T) {
	tests := []struct {
		name       string
		a, b       string
		want       string
		wantApprox bool
	}{
		{"2 ^ 10", "2", "10", "1024", false},
		{"2 ^ -2", "2", "-2", "0.25", false},
		{"0 ^ 0", "0", "0", "1", false},
		{"0 ^ 3", "0", "3", "0", false},
		{"0 ^ 0.5", "0", "0.5", "0", false},
		{"5 ^ 0", "5", "0", "1", false},
		{"-2 ^ 3", "-2", "3", "-8", false},
		{"-2 ^ 4", "-2", "4", "16", false},
		{"-2 ^ -3", "-2", "-3", "-0.125", false},
		{"0.5 ^ 2", "0.5", "2", "0.25", false},
		{"1 ^ 123456789012345678901234567890", "1", "123456789012345678901234567890", "1", false},
		{"(-1) ^ (10^20 + 1)", "-1", "100000000000000000001", "-1", false},
		{"(-1) ^ (10^20)", "-1", "100000000000000000000", "1", false},
		{"10 ^ -100 is accepted", "10", "-100", "0." + strings.Repeat("0", 99) + "1", false},
		{"10 ^ 17.5", "10", "17.5", "316227766000000000", true},
		{"2 ^ 0.5", "2", "0.5", "1.414213562", true},
		{"4 ^ -0.5", "4", "-0.5", "0.5", true},
		{"1.0000000000000000001 ^ 9999999999", "1.0000000000000000001", "9999999999", "1.000000001", true},
		{"a base too long for an exact power falls back to float", "1.000000000000000000000000000000000000000000000000001", "1000", "1", true},
		{"-2 ^ 331 is exact", "-2", "331", "-" + pow2(331), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, approx, err := run(t, op(t, Power, tt.a, tt.b))
			if err != nil {
				t.Fatalf("error = %v", err)
			}
			if got != tt.want || approx != tt.wantApprox {
				t.Errorf("= (%q, approx %v), want (%q, approx %v)", got, approx, tt.want, tt.wantApprox)
			}
		})
	}
}

func pow2(n int64) string {
	return new(big.Int).Lsh(big.NewInt(1), uint(n)).String()
}

func TestPowerErrors(t *testing.T) {
	tests := []struct {
		name     string
		a, b     string
		wantKind Kind
	}{
		{"0 ^ -1", "0", "-1", DivisionByZero},
		{"0 ^ -0.5", "0", "-0.5", DivisionByZero},
		{"-8 ^ 0.5", "-8", "0.5", NoRealResult},
		{"-8 ^ -0.5", "-8", "-0.5", NoRealResult},
		{"10 ^ 200", "10", "200", ResultOutOfRange},
		{"10 ^ 101", "10", "101", ResultOutOfRange},
		{"10 ^ -101", "10", "-101", ResultOutOfRange},
		{"0.5 ^ 2000000000", "0.5", "2000000000", ResultOutOfRange},
		{"2 ^ 99999999999999999999", "2", "99999999999999999999", ResultOutOfRange},
		{"(1 + 10^-20) ^ 10^30", "1.00000000000000000001", "1" + strings.Repeat("0", 30), ResultOutOfRange},
		{"-9.9 ^ 102", "-9.9", "102", ResultOutOfRange},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			_, _, err := Eval(op(t, Power, tt.a, tt.b))
			assertKind(t, err, tt.wantKind)
			if d := time.Since(start); d > 10*time.Millisecond {
				t.Errorf("took %v, want under 10ms", d)
			}
		})
	}
}

func TestPowerApproximateFlagPropagates(t *testing.T) {
	// (2 ^ 0.5) * 2 stays approximate; 2 ^ 2 * 2 does not.
	approxExpr := Operation{Op: Multiply, A: op(t, Power, "2", "0.5"), B: lit(t, "2")}
	if _, approx, err := Eval(approxExpr); err != nil || !approx {
		t.Errorf("approximate operand: (approx %v, err %v), want approx", approx, err)
	}
	exactExpr := Operation{Op: Multiply, A: op(t, Power, "2", "2"), B: lit(t, "2")}
	if _, approx, err := Eval(exactExpr); err != nil || approx {
		t.Errorf("exact operand: (approx %v, err %v), want exact", approx, err)
	}
}

// Nine 99-digit bases raised to 1000 and multiplied must answer fast, whatever
// the answer is.
func TestPowerBoundedWork(t *testing.T) {
	nines := strings.Repeat("9", 99)
	nearOne := "1." + strings.Repeat("0", 60) + strings.Repeat("7", 38)
	for _, base := range []string{nines, nearOne} {
		var e Expr = op(t, Power, base, "1000")
		for i := 0; i < 8; i++ {
			e = Operation{Op: Multiply, A: e, B: op(t, Power, base, "1000")}
		}
		start := time.Now()
		_, _, err := Eval(e)
		if d := time.Since(start); d > time.Second {
			t.Errorf("base %.12s...: took %v, want under 1s (err %v)", base, d, err)
		}
	}
}
