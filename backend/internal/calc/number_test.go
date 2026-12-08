package calc

import (
	"errors"
	"math/big"
	"strings"
	"testing"
)

func TestParseNumber(t *testing.T) {
	tests := []struct {
		name     string
		literal  string
		wantKind Kind // zero means the literal must parse
		wantRat  string
	}{
		{"zero", "0", 0, "0"},
		{"negative fraction", "-0.25", 0, "-1/4"},
		{"decimal", "12345.678", 0, "6172839/500"},
		{"zero with trailing zeros", "0.000", 0, "0"},
		{"lowercase exponent", "1e5", InvalidNumber, ""},
		{"uppercase exponent", "1E5", InvalidNumber, ""},
		{"fraction syntax", "1/3", InvalidNumber, ""},
		{"hex literal", "0x10", InvalidNumber, ""},
		{"no integer part", ".5", InvalidNumber, ""},
		{"no fraction digits", "5.", InvalidNumber, ""},
		{"leading zero", "01", InvalidNumber, ""},
		{"empty", "", InvalidNumber, ""},
		{"negative zero", "-0", 0, "0"},
		{"negative zero with fraction", "-0.0", 0, "0"},
		{"plus sign", "+1", InvalidNumber, ""},
		{"lone minus", "-", InvalidNumber, ""},
		{"two points", "1.2.3", InvalidNumber, ""},
		{"leading space", " 1", InvalidNumber, ""},
		{"trailing newline", "1\n", InvalidNumber, ""},
		{"negative exponent", "1e-5", InvalidNumber, ""},
		{"non-ASCII digit", "١", InvalidNumber, ""},
		{"10^100", "1" + strings.Repeat("0", 100), NumberOutOfRange, ""},
		{"10^100 minus one", strings.Repeat("9", 100), 0, ""},
		{"10^-100", "0." + strings.Repeat("0", 99) + "1", 0, ""},
		{"10^-101", "0." + strings.Repeat("0", 100) + "1", NumberOutOfRange, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseNumber(tt.literal)
			if tt.wantKind != 0 {
				assertKind(t, err, tt.wantKind)
				return
			}
			if err != nil {
				t.Fatalf("ParseNumber(%q) error = %v, want nil", tt.literal, err)
			}
			if tt.wantRat != "" && got.RatString() != tt.wantRat {
				t.Errorf("ParseNumber(%q) = %s, want %s", tt.literal, got.RatString(), tt.wantRat)
			}
		})
	}
}

func TestRangeCheck(t *testing.T) {
	tests := []struct {
		name string
		x    *big.Rat
		want bool
	}{
		{"zero", new(big.Rat), true},
		{"negative ten to the minus 100", new(big.Rat).SetFrac(big.NewInt(-1), pow10(100)), true},
		{"ten to the minus 101", new(big.Rat).SetFrac(big.NewInt(1), pow10(101)), false},
		{"negative ten to the 100", new(big.Rat).SetInt(new(big.Int).Neg(pow10(100))), false},
		{"ten to the 100 minus one", new(big.Rat).SetInt(new(big.Int).Sub(pow10(100), big.NewInt(1))), true},
		{"ten to the minus 100", new(big.Rat).SetFrac(big.NewInt(1), pow10(100)), true},
		{"negative ten to the minus 101", new(big.Rat).SetFrac(big.NewInt(-1), pow10(101)), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := inRange(tt.x); got != tt.want {
				t.Errorf("inRange(%s) = %v, want %v", tt.x.RatString(), got, tt.want)
			}
		})
	}
}

func assertKind(t *testing.T, err error, want Kind) {
	t.Helper()
	var calcErr *Error
	if !errors.As(err, &calcErr) {
		t.Fatalf("error = %v, want *Error with kind %v", err, want)
	}
	if calcErr.Kind != want {
		t.Errorf("kind = %v, want %v (message: %s)", calcErr.Kind, want, calcErr.Msg)
	}
}
