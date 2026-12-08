package calc

import (
	"math/big"
	"testing"
)

func TestRootValues(t *testing.T) {
	tests := []struct {
		name       string
		degree, b  string
		want       string
		wantApprox bool
	}{
		{"sqrt 16", "2", "16", "4", false},
		{"sqrt 0.25", "2", "0.25", "0.5", false},
		{"sqrt 2", "2", "2", "1.414213562", true},
		{"cbrt 8", "3", "8", "2", false},
		{"cbrt -8", "3", "-8", "-2", false},
		{"cbrt -2", "3", "-2", "-1.25992105", true},
		{"cbrt 27 / 8", "3", "3.375", "1.5", false},
		{"4th root of 81", "4", "81", "3", false},
		{"5th root of -32", "5", "-32", "-2", false},
		{"4th root of 2", "4", "2", "1.189207115", true},
		{"3rd root of 0", "3", "0", "0", false},
		{"2nd root of 0", "2", "0", "0", false},
		{"degree above 64 is approximate", "65", "36893488147419103232", "2", true},
		{"huge degree", "100000000000000000000", "5", "1", true},
		{"sqrt of 10^98", "2", "1" + zeros(98), "1" + zeros(49), false},
		{"sqrt of the smallest value", "2", "0." + zeros(99) + "1", "0." + zeros(49) + "1", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, approx, err := run(t, op(t, Root, tt.degree, tt.b))
			if err != nil {
				t.Fatalf("error = %v", err)
			}
			if got != tt.want || approx != tt.wantApprox {
				t.Errorf("= (%q, approx %v), want (%q, approx %v)", got, approx, tt.want, tt.wantApprox)
			}
		})
	}
}

func zeros(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = '0'
	}
	return string(b)
}

func TestRootErrors(t *testing.T) {
	tests := []struct {
		name      string
		degree, b string
		wantKind  Kind
	}{
		{"sqrt -4", "2", "-4", NoRealResult},
		{"4th root of -16", "4", "-16", NoRealResult},
		{"fractional degree", "2.5", "8", InvalidRootDegree},
		{"degree 1", "1", "5", InvalidRootDegree},
		{"degree 0", "0", "5", InvalidRootDegree},
		{"negative degree", "-2", "4", InvalidRootDegree},
		{"fractional degree wins over a negative radicand", "2.5", "-8", InvalidRootDegree},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := Eval(op(t, Root, tt.degree, tt.b))
			assertKind(t, err, tt.wantKind)
		})
	}
}

func TestRootApproximateFlagPropagates(t *testing.T) {
	// sqrt(2) * sqrt(2) is not exactly 2, and says so.
	e := Operation{Op: Multiply, A: op(t, Root, "2", "2"), B: op(t, Root, "2", "2")}
	if _, approx, err := Eval(e); err != nil || !approx {
		t.Errorf("(approx %v, err %v), want approx", approx, err)
	}
}

func TestRootExactLongSquare(t *testing.T) {
	root, _ := new(big.Int).SetString("1234567890123456789", 10)
	square := new(big.Rat).SetInt(new(big.Int).Mul(root, root))
	got, approx, err := Eval(Operation{Op: Root, A: Number{Value: big.NewRat(2, 1)}, B: Number{Value: square}})
	if err != nil || approx {
		t.Fatalf("Eval = %v, approx %v, err %v; want an exact root", got, approx, err)
	}
	if got.RatString() != "1234567890123456789" {
		t.Errorf("√(1234567890123456789²) = %s", got.RatString())
	}
}
