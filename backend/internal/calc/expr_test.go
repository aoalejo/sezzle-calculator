package calc

import "testing"

func TestParseOp(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		want   Op
		wantOK bool
	}{
		{"add", "add", Add, true},
		{"subtract", "subtract", Subtract, true},
		{"multiply", "multiply", Multiply, true},
		{"divide", "divide", Divide, true},
		{"percentage", "percentage", Percentage, true},
		{"power", "power", Power, true},
		{"root", "root", Root, true},
		{"capitalized", "Add", "", false},
		{"unknown name", "mod", "", false},
		{"empty", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ParseOp(tt.input)
			if ok != tt.wantOK || got != tt.want {
				t.Errorf("ParseOp(%q) = (%q, %v), want (%q, %v)", tt.input, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
