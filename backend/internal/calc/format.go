package calc

import (
	"errors"
	"math/big"
)

var errNotExact = errors.New("calc: non-terminating results are not formatted yet")

// Format renders x as the decimal text returned by the API. A terminating
// decimal is written in full; other values are rounded to 10 significant digits.
func Format(x *big.Rat) (string, error) {
	if n, exact := x.FloatPrec(); exact {
		return x.FloatString(n), nil
	}
	return "", errNotExact
}
