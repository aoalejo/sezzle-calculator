package calc

import (
	"math/big"
	"testing"
)

func TestFormatApproximate(t *testing.T) {
	tests := []struct {
		name string
		x    *big.Rat
		want string
	}{
		{"binary noise is rounded", new(big.Rat).SetFloat64(1.4142135623730951), "1.414213562"},
		{"a float that is not a short decimal", new(big.Rat).SetFloat64(0.1), "0.1"},
		{"a float just above a whole number", new(big.Rat).SetFloat64(3.0000000000000004), "3"},
		{"zero", new(big.Rat), "0"},
		{"large integer part is padded with zeros", new(big.Rat).SetFloat64(316227766016837952), "316227766000000000"},
		{"negative large value", new(big.Rat).SetFloat64(-316227766016837952), "-316227766000000000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Format(tt.x, true)
			if err != nil {
				t.Fatalf("Format error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Format = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatApproximateRoundsIntoRange(t *testing.T) {
	if _, err := Format(new(big.Rat).SetFloat64(9.999999999e99), true); err != nil {
		t.Fatalf("Format error = %v", err)
	}
	_, err := Format(new(big.Rat).SetFloat64(9.99999999999e99), true)
	assertKind(t, err, ResultOutOfRange)
}

func TestEvalApproximateFlagPropagates(t *testing.T) {
	// A Number is exact; the flag itself is raised by power and root.
	_, approx, err := Eval(Operation{Op: Add, A: lit(t, "1"), B: lit(t, "2")})
	if err != nil || approx {
		t.Errorf("Eval = (approx %v, err %v), want exact", approx, err)
	}
}
