# Data model: Full-Stack Calculator

Terms follow `docs/GLOSSARY.md`. Nothing is stored; these are the in-memory and wire types.

## Expression

An expression is either a **number** or an **operation** with two operands.

| Concept | Go (`internal/calc`) | TypeScript (`src/api/types.ts`) |
|---|---|---|
| Expression | `type Expr interface{ depth() int }` | `type Expression = NumberLiteral \| Operation` |
| Number | `type Number struct{ Value *big.Rat }` | `type NumberLiteral = { kind: 'number'; digits: string }` |
| Operation | `type Operation struct{ Op Op; A, B Expr }` | `type Operation = { kind: 'op'; op: Op; a: Expression; b: Expression }` |
| Op | `type Op string` with constants `Add`, `Subtract`, `Multiply`, `Divide`, `Power`, `Root`, `Percentage` | `type Op = 'add' \| 'subtract' \| 'multiply' \| 'divide' \| 'power' \| 'root' \| 'percentage'` |

The TypeScript `kind` field is internal to the frontend; on the wire a number is a JSON number and
an operation is `{"op", "a", "b"}` (see `contracts/http-api.md`).

**Validation rules** (all checked before evaluation, each with its error code):

- Number literal: JSON number without exponent (`INVALID_NUMBER`); magnitude zero or in
  [10^-100, 10^100) (`NUMBER_OUT_OF_RANGE`).
- Operation: exactly `op`, `a`, `b`, case-sensitive, no duplicates, no `null`
  (`INVALID_EXPRESSION`); `op` in the list for the delivered stories (`UNKNOWN_OPERATION`).
- Depth: number = 0, operation = 1 + max(depth(a), depth(b)), at most 64 (`EXPRESSION_TOO_DEEP`).

## Evaluation

`calc.Eval(expr Expr) (*big.Rat, error)` evaluates operands left to right, applies the operation,
and checks the range of every intermediate result.

| Op | Rule | Errors |
|---|---|---|
| `add`, `subtract`, `multiply` | exact | `RESULT_OUT_OF_RANGE` |
| `divide` | exact; divisor checked before `Quo` | `DIVISION_BY_ZERO`, `RESULT_OUT_OF_RANGE` |
| `percentage` (P4) | `a × b / 100`, exact | `RESULT_OUT_OF_RANGE` |
| `power` (P4) | research R3 | `DIVISION_BY_ZERO`, `NO_REAL_RESULT`, `RESULT_OUT_OF_RANGE` |
| `root` (P4) | research R3 | `INVALID_ROOT_DEGREE`, `NO_REAL_RESULT`, `RESULT_OUT_OF_RANGE` |

Errors are `*calc.Error` values carrying a kind (one per 422 code) and the operation name;
`httpapi` maps kinds to codes and statuses, so `calc` never knows about HTTP.

## Result

`calc.Format(x *big.Rat) string` produces the wire string (research R2):

| Exact value | Output |
|---|---|
| `3/10` | `"0.3"` |
| `-21/2` | `"-10.5"` |
| `99999999980000000001` (20 digits) | `"99999999980000000001"` |
| `1/3` | `"0.3333333333"` |
| `2/3` | `"0.6666666667"` |
| `2^-30` (21 significant digits) | `"0.0000000009313225746"` |
| `9.9999999999999999999999` (23 significant digits) | `"10"` (carry) |
| `0` | `"0"` |

## Calculation error

| Field | Type | Notes |
|---|---|---|
| `code` | string | Stable code from the catalog in `contracts/http-api.md`. |
| `message` | string | Human-readable; for nested 422s it starts with the operation name. |

## Keypad state

Defined in `contracts/keypad.md`: tokens (number, operator, square-root prefix), phase
(`editing`, `pending`, `result`, `error`), the shown result, and a message.
