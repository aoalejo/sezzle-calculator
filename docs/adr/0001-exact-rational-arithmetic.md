# Exact rational arithmetic, numbers in as JSON numbers, results out as strings

The service evaluates expressions with Go's `math/big.Rat` (exact fractions from the standard
library) instead of `float64`, and rounds once, when it writes the result. With binary floating
point, `0.1 + 0.2` is `0.30000000000000004` and `1 − 1 ÷ 3 × 3` is not `0`; with rationals both are
exact, and a result is rounded only if it is not a terminating decimal, in which case it is shown
with 10 significant digits (or as the nearest integer from 10^10 up, so no digit is invented). Operands arrive as JSON numbers and are parsed from the
request text, never through `float64`. Results leave as decimal strings, because JavaScript parses a
JSON number as a binary double and would lose digits of a 20-digit result.

## Consequences

- The contract is asymmetric: `{"a": 0.1}` in, `{"result": "0.3"}` out. The README's `curl` examples
  show both.
- `big.Rat` parses more than plain decimals (`1e5`, `1/3`, `0x10`), so the service checks the
  literal's format before parsing.
- Rationals do not bound their own size, so the service does: magnitude between 10^-100 and 10^100
  (or zero) at every step, depth 64 and 16 KB bodies. That is enough for `+ − × ÷`; powers (P4, Next
  steps) also need a size budget per value before computing.
- `Quo` panics on a zero divisor, so the service checks the divisor first.
- Roots and non-integer powers (P4, Next steps) have no exact rational result; they would be
  computed with `float64` and must be flagged as approximate so they never print as exact.
- The frontend never converts a reused result to a JavaScript number; it writes the digits into the
  request as they came.

## Considered options

- `float64`: no dependency, but `0.1 + 0.2 ≠ 0.3`.
- `shopspring/decimal` (the most adopted decimal library for Go), with JSON strings both ways: chosen
  first, then dropped after review. Its division and square root round to a number of decimal
  places, not significant digits, so small results lose digits, and fixed-precision intermediate
  steps leave noise such as `1 − 1 ÷ 3 × 3 = 0.0000000000000001`.
- `cockroachdb/apd`: rigorous decimal contexts, but less adoption and the same intermediate rounding.
