package calc

// Kind classifies a calculation error. The zero value is not a valid kind.
type Kind int

// The calculation error kinds.
const (
	InvalidNumber Kind = iota + 1
	NumberOutOfRange
	DivisionByZero
	ResultOutOfRange
)

// Error is a calculation failure. Op names the operation that failed, or is
// empty when the failure is in an operand.
type Error struct {
	Kind Kind
	Op   Op
	Msg  string
}

// Error returns the message, prefixed with the operation name when Op is set.
func (e *Error) Error() string {
	if e.Op != "" {
		return string(e.Op) + ": " + e.Msg
	}
	return e.Msg
}
