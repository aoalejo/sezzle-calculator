# Data model: Full-Stack Calculator

Terms follow `docs/GLOSSARY.md`. Nothing is stored; these are the in-memory and wire types. Scope:
P1 and P2.

## Expression

An expression is either a **number** or an **operation** with two operands.

| Concept | Go (`internal/calc`) | TypeScript (`src/api/types.ts`) |
|---|---|---|
| Expression | `type Expr interface{ isExpr() }` | `type Expression = NumberLiteral \| Operation` |
| Number | `type Number struct{ Value *big.Rat }` | `type NumberLiteral = { kind: 'number'; digits: string }` |
| Operation | `type Operation struct{ Op Op; A, B Expr }` | `type Operation = { kind: 'op'; op: Op; a: Expression; b: Expression }` |
| Op | `type Op string`: `Add`, `Subtract`, `Multiply`, `Divide` | `type Op = 'add' \| 'subtract' \| 'multiply' \| 'divide'` |

The TypeScript `kind` field is internal to the frontend; on the wire a number is a JSON number and
an operation is `{"op", "a", "b"}` (see `contracts/http-api.md`).

**Field rules** (all checked by the decoder before evaluation; each with its error code):

- `Number.value`: a JSON number matching `^-?(0|[1-9]\d*)(\.\d+)?$` (`INVALID_NUMBER`), magnitude zero
  or in [10^-100, 10^100) (`NUMBER_OUT_OF_RANGE`).
- `Operation.op`: a string naming one of the four operations (`UNKNOWN_OPERATION`; a non-string is
  `INVALID_EXPRESSION`).
- `Operation.a`, `Operation.b`: required, each a number or an operation; exactly the fields `op`,
  `a`, `b`, case-sensitive, not repeated, not `null` (`INVALID_EXPRESSION`).
- `Expression.depth`: a number has depth 0, an operation 1 + the deeper operand, the `expression`
  wrapper does not count; at most 64 (`EXPRESSION_TOO_DEEP`). The decoder owns this check; `calc`
  does not compute depth.

## Evaluation

`calc.Eval(expr Expr) (*big.Rat, error)` evaluates operands left to right, applies the operation,
and checks the range of every intermediate result.

| Op | Rule | Errors |
|---|---|---|
| `add`, `subtract`, `multiply` | exact | `ResultOutOfRange` |
| `divide` | exact; divisor checked before `Quo` | `DivisionByZero`, `ResultOutOfRange` |

## Calculation error

In Go, `calc` returns `*calc.Error{Kind, Op, Msg}`. Its kinds are `InvalidNumber` and
`NumberOutOfRange` (from `ParseNumber`, mapped to 400 by the decoder) and `DivisionByZero` and
`ResultOutOfRange` (from `Eval` and `Format`, mapped to 422 by the handler). `httpapi` owns codes and
statuses; `calc` never knows about HTTP. On the wire:

| Field | Type | Notes |
|---|---|---|
| `code` | string | Stable code from the catalog in `contracts/http-api.md`. |
| `message` | string | Human-readable; for nested 422s it starts with the operation name. |

## Result

`calc.Format(x *big.Rat) (string, error)` produces the wire string (research R2):

| Exact value | Output |
|---|---|
| `3/10` | `"0.3"` |
| `-21/2` | `"-10.5"` |
| `0` | `"0"` |
| `999999999700000000029999999999` (30 digits, `9999999999³`) | `"999999999700000000029999999999"` |
| `2^-30` | `"0.000000000931322574615478515625"` |
| `2^100` | `"1267650600228229401496703205376"` |
| `1/3` | `"0.3333333333"` |
| `2/3` | `"0.6666666667"` |
| `10/3` | `"3.333333333"` |
| `10^15/3` | `"333333333333333"` (integer digits kept) |
| `9999999999/7` | `"1428571428"` |
| `(3·10^100 − 1)/3` | `RESULT_OUT_OF_RANGE` (rounds to 10^100) |

## Keypad state

Defined in `contracts/keypad.md`: tokens (number, operator), phase (`editing`, `pending`, `result`,
`error`), the shown result, a message and a `requestId`.
