# Decimal numbers, sent as JSON strings

The calculator uses decimal arithmetic (`github.com/shopspring/decimal`) instead of `float64`, and
every number travels as a JSON string (`"0.1"`), in requests and in results. With binary floating
point, `0.1 + 0.2` returns `0.30000000000000004`; a calculator, and anything near money, should
return `0.3`. Go's standard library has no decimal type, and of the Go decimal libraries
shopspring/decimal is by far the most widely used. Numbers are strings because a JSON number is
parsed as a binary double by JavaScript (and by Go's decoder when the target is a `float64`), which
would bring the rounding back before the service sees the value.

## Consequences

- API consumers must quote numbers. Sending a JSON number returns a 400 with a message that says
  so, and the README's `curl` examples show the quoted form.
- The service accepts only plain decimal strings (optional minus sign, digits, optional fraction).
  The library also parses exponents such as `"1e5"`, so the format is checked before parsing.
- Precision is a rule of ours, not of the library: inexact steps keep 16 significant digits and a
  result that went through any inexact step is rounded to 10, like a scientific calculator, so
  `1 ÷ 3 × 3 = 1`. Exact results are returned in full. Magnitudes of 10^100 or more are rejected so
  that a power or a long chain of multiplications cannot exhaust the server.
- The library panics on division by zero, so the service checks the divisor before dividing.

## Considered options

- `float64`: no dependency, but `0.1 + 0.2 ≠ 0.3`.
- `math/big.Rat`: exact fractions from the standard library, but no roots, and it panics on
  division by zero.
- `cockroachdb/apd`: rigorous General Decimal Arithmetic contexts, but far less adoption.
