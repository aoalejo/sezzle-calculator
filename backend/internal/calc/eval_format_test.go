package calc

import "testing"

func TestEvalThenFormat(t *testing.T) {
	third := Operation{Op: Divide, A: lit(t, "1"), B: lit(t, "3")}
	oneThirdTimesThree := Operation{Op: Multiply, A: third, B: lit(t, "3")}

	tests := []struct {
		name string
		expr Expr
		want string
	}{
		{"1 + 2 * 5", Operation{Op: Add, A: lit(t, "1"), B: Operation{Op: Multiply, A: lit(t, "2"), B: lit(t, "5")}}, "11"},
		{"10 - 4 / 2", Operation{Op: Subtract, A: lit(t, "10"), B: Operation{Op: Divide, A: lit(t, "4"), B: lit(t, "2")}}, "8"},
		{"0.1 + 0.2", Operation{Op: Add, A: lit(t, "0.1"), B: lit(t, "0.2")}, "0.3"},
		{"1 / 3", third, "0.3333333333"},
		{"1 / 3 * 3", oneThirdTimesThree, "1"},
		{"1 - 1 / 3 * 3", Operation{Op: Subtract, A: lit(t, "1"), B: oneThirdTimesThree}, "0"},
		{"-7 * 1.5", Operation{Op: Multiply, A: lit(t, "-7"), B: lit(t, "1.5")}, "-10.5"},
		{"3 * 5", Operation{Op: Multiply, A: lit(t, "3"), B: lit(t, "5")}, "15"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x, approx, err := Eval(tt.expr)
			if err != nil {
				t.Fatalf("Eval error = %v", err)
			}
			got, err := Format(x, approx)
			if err != nil {
				t.Fatalf("Format(%s) error = %v", x.RatString(), err)
			}
			if got != tt.want {
				t.Errorf("Format(Eval) = %q, want %q", got, tt.want)
			}
		})
	}
}
