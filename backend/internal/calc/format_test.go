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
			got, err := Format(tt.x)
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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Format(tt.x)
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
	x := new(big.Rat).SetFrac(new(big.Int).Sub(new(big.Int).Mul(big.NewInt(3), tenToThe100), big.NewInt(1)), big.NewInt(3))

	_, err := Format(x)
	assertKind(t, err, ResultOutOfRange)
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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := roundSig(tt.x, 10); got != tt.want {
				t.Errorf("roundSig(%s, 10) = %q, want %q", tt.x.RatString(), got, tt.want)
			}
		})
	}
}
