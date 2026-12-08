package calc

import (
	"errors"
	"fmt"
	"testing"
)

func TestErrorMessage(t *testing.T) {
	tests := []struct {
		name string
		err  *Error
		want string
	}{
		{"with operation", &Error{Kind: DivisionByZero, Op: Divide, Msg: "division by zero"}, "divide: division by zero"},
		{"without operation", &Error{Kind: InvalidNumber, Msg: "not a plain decimal number"}, "not a plain decimal number"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestKindString(t *testing.T) {
	tests := []struct {
		kind Kind
		want string
	}{
		{InvalidNumber, "InvalidNumber"},
		{NumberOutOfRange, "NumberOutOfRange"},
		{DivisionByZero, "DivisionByZero"},
		{ResultOutOfRange, "ResultOutOfRange"},
		{NoRealResult, "NoRealResult"},
		{InvalidRootDegree, "InvalidRootDegree"},
		{Kind(0), "Kind(0)"},
	}
	for _, tt := range tests {
		if got := tt.kind.String(); got != tt.want {
			t.Errorf("Kind(%d).String() = %q, want %q", int(tt.kind), got, tt.want)
		}
	}
}

func TestErrorsAsWrapped(t *testing.T) {
	wrapped := fmt.Errorf("x: %w", &Error{Kind: ResultOutOfRange, Op: Multiply, Msg: "result out of range"})

	var got *Error
	if !errors.As(wrapped, &got) {
		t.Fatal("errors.As did not find *Error in the wrapped chain")
	}
	if got.Kind != ResultOutOfRange || got.Op != Multiply {
		t.Errorf("got Kind=%v Op=%q, want ResultOutOfRange and multiply", got.Kind, got.Op)
	}
}
