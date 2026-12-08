package calc

import (
	"math/big"
	"strings"
	"testing"
)

func TestFormatExact(t *testing.T) {
	cube := new(big.Int).Exp(big.NewInt(9999999999), big.NewInt(3), nil)
	twoToMinus30 := new(big.Rat).SetFrac(big.NewInt(1), new(big.Int).Lsh(big.NewInt(1), 30))
	twoToThe100 := new(big.Rat).SetInt(new(big.Int).Lsh(big.NewInt(1), 100))

	tests := []struct {
		name string
		x    *big.Rat
		want string
	}{
		{"tenth", big.NewRat(3, 10), "0.3"},
		{"negative half-integer", big.NewRat(-21, 2), "-10.5"},
		{"zero", new(big.Rat), "0"},
		{"30-digit integer", new(big.Rat).SetInt(cube), "999999999700000000029999999999"},
		{"2 to the minus 30", twoToMinus30, "0.000000000931322574615478515625"},
		{"2 to the 100", twoToThe100, "1267650600228229401496703205376"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Format(tt.x, false)
			if err != nil {
				t.Fatalf("Format(%s) error = %v", tt.x.RatString(), err)
			}
			if got != tt.want {
				t.Errorf("Format(%s) = %q, want %q", tt.x.RatString(), got, tt.want)
			}
		})
	}
}

func TestFormatRounded(t *testing.T) {
	tenToThe99 := new(big.Int).Exp(big.NewInt(10), big.NewInt(99), nil)
	tiny := new(big.Rat).SetFrac(big.NewInt(1), new(big.Int).Mul(big.NewInt(3), tenToThe99))
	justBelowOne := new(big.Rat).SetFrac(
		new(big.Int).Sub(new(big.Int).Mul(big.NewInt(3), new(big.Int).Mul(tenToThe99, big.NewInt(100))), big.NewInt(1)),
		new(big.Int).Mul(big.NewInt(3), new(big.Int).Mul(tenToThe99, big.NewInt(100))),
	)
	// 4/(3*10^100) = 1.333...*10^-100: the first significant digit is at decimal place 100.
	nearSmallest := new(big.Rat).SetFrac(big.NewInt(4), new(big.Int).Mul(big.NewInt(3), new(big.Int).Mul(tenToThe99, big.NewInt(10))))
	// 99999999995 + 1/3 has 11 integer digits, so no decimal places remain at 10 significant digits.
	elevenDigitsPlusThird := new(big.Rat).SetFrac(big.NewInt(299999999986), big.NewInt(3))

	tests := []struct {
		name string
		x    *big.Rat
		want string
	}{
		{"one third", big.NewRat(1, 3), "0.3333333333"},
		{"two thirds", big.NewRat(2, 3), "0.6666666667"},
		{"negative two thirds", big.NewRat(-2, 3), "-0.6666666667"},
		{"ten thirds", big.NewRat(10, 3), "3.333333333"},
		{"ten to the 15 over three", big.NewRat(1000000000000000, 3), "333333333333333"},
		{"9999999999 over 7", big.NewRat(9999999999, 7), "1428571428"},
		{"one eleventh", big.NewRat(1, 11), "0.09090909091"},
		{"ten ninths", big.NewRat(10, 9), "1.111111111"},
		{"rounds up to one", justBelowOne, "1"},
		{"tiny non-terminating", tiny, "0." + strings.Repeat("0", 99) + "3333333333"},
		{"near 10^-100", nearSmallest, "0." + strings.Repeat("0", 99) + "1333333333"},
		{"10-digit boundary leaves no places", elevenDigitsPlusThird, "99999999995"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Format(tt.x, false)
			if err != nil {
				t.Fatalf("Format(%s) error = %v", tt.x.RatString(), err)
			}
			if got != tt.want {
				t.Errorf("Format(%s) = %q, want %q", tt.x.RatString(), got, tt.want)
			}
		})
	}
}

func TestFormatRoundsIntoRange(t *testing.T) {
	tenToThe100 := new(big.Int).Exp(big.NewInt(10), big.NewInt(100), nil)
	// 10^100 - 1/3 rounds to 10^100 at 10 significant digits.
	positive := new(big.Rat).SetFrac(new(big.Int).Sub(new(big.Int).Mul(big.NewInt(3), tenToThe100), big.NewInt(1)), big.NewInt(3))
	negative := new(big.Rat).Neg(positive)

	tests := []struct {
		name string
		x    *big.Rat
	}{
		{"rounds up to 10^100", positive},
		{"rounds down to -10^100", negative},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Format(tt.x, false)
			assertKind(t, err, ResultOutOfRange)
		})
	}
}

func TestFormatDoesNotMutateInput(t *testing.T) {
	tests := []*big.Rat{big.NewRat(1, 3), big.NewRat(1, 8)}
	for _, x := range tests {
		before := x.RatString()
		if _, err := Format(x, false); err != nil {
			t.Fatalf("Format(%s) error = %v", before, err)
		}
		if after := x.RatString(); after != before {
			t.Errorf("Format changed its input from %s to %s", before, after)
		}
	}
}

func TestRoundSig(t *testing.T) {
	tests := []struct {
		name string
		x    *big.Rat
		want string
	}{
		{"tie rounds away from zero", big.NewRat(10000000005, 10000000000), "1.000000001"},
		{"negative tie rounds away from zero", big.NewRat(-10000000005, 10000000000), "-1.000000001"},
		{"carry to the next power of ten", big.NewRat(99999999995, 10000000000), "10"},
		{"negative carry to the next power of ten", big.NewRat(-99999999995, 10000000000), "-10"},
		{"trailing zeros are trimmed", big.NewRat(3000000000001, 3000000000000), "1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := roundSig(tt.x, 10, false); got != tt.want {
				t.Errorf("roundSig(%s, 10) = %q, want %q", tt.x.RatString(), got, tt.want)
			}
		})
	}
}
