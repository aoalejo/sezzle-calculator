package calc

import (
	"math/big"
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
