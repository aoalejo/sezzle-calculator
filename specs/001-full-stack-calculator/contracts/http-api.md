# HTTP API contract

Base URL: `http://localhost:8080` (in development the Vite dev server proxies `/api` to it). In the
Docker image (P3) the same server also serves the built frontend: `/api` and `/api/*` are the API,
every other path is a static file (a missing file is a plain 404).

All responses, including errors, have `Content-Type: application/json; charset=utf-8`. Requests do
not need a `Content-Type` header.

## `POST /api/v1/calculate`

### Request

```json
{"expression": E}
```

`E` is one of:

- a **number**: a JSON number in plain notation (`5`, `-0.25`, `12345.678`); no exponent;
  magnitude zero or in [10^-100, 10^100);
- an **operation**: `{"op": O, "a": E, "b": E}`, exactly these three fields, where `O` is `add`,
  `subtract`, `multiply`, `divide`, `power`, `root` or `percentage`.

`a` is the left operand on the display and `b` the right one. Field names are case-sensitive and
may not repeat. Depth: a number has depth 0, an operation has depth 1 + the deeper of its operands,
the `expression` wrapper does not count; maximum 64. Body: at most 16 KB (16 384 bytes).

| `op` | Meaning |
|---|---|
| `add` | `a + b` |
| `subtract` | `a − b` |
| `multiply` | `a × b` |
| `divide` | `a ÷ b` |
| `power` | `a ^ b`: exact for small whole exponents, otherwise approximate; `0 ^ 0 = 1` |
| `root` | `ᵃ√b`, the `a`-th root of `b`; `a` is a whole number ≥ 2; odd roots of negatives are real |
| `percentage` | `a % of b` = `a × b / 100` |

### Success: `200 OK`

```json
{"result": "11"}
```

`result` is a decimal string in plain notation without trailing zeros (`"0.3"`, `"-10.5"`, `"0"`).
It is exact whenever the exact value is a terminating decimal and no step went through `float64` or
outgrew the exact budget: an intermediate value whose numerator and denominator together need more
than 4096 bits is rounded to 256 bits (about 77 digits) and counts as approximate, so no request
inside the limits can build huge exact values. A non-terminating exact value is rounded to 10 significant digits, halves away
from zero, without replacing integer digits with zeros (from 10^10 up it is rounded to the nearest
integer). A value that went through `float64` (most roots, non-integer or very large powers) or outgrew the budget is
always rounded to 10 significant digits, so a large one ends in zeros: `10 ^ 17.5` →
`"316227766000000000"`.

### Errors

```json
{"error": {"code": "DIVISION_BY_ZERO", "message": "divide: division by zero"}}
```

| Status | Code | When |
|---|---|---|
| 400 | `INVALID_JSON` | The body is empty, is not valid JSON, or holds more than one JSON value. |
| 400 | `INVALID_EXPRESSION` | Wrong shape anywhere: the top level is not an object with only `expression`; an operation lacks `op`, `a` or `b`, or has an unknown, repeated or wrongly cased field; `op` is not a string; an operand is a string, `null`, a boolean or an array. The message includes a valid example. |
| 400 | `UNKNOWN_OPERATION` | `op` is a string that names no operation. |
| 400 | `INVALID_NUMBER` | A number written with an exponent (`1e5`). |
| 400 | `NUMBER_OUT_OF_RANGE` | An operand with magnitude ≥ 10^100, or not zero and below 10^-100. |
| 400 | `EXPRESSION_TOO_DEEP` | Depth above 64. |
| 422 | `DIVISION_BY_ZERO` | `divide` by zero, or `0` to a negative power, at any depth. |
| 422 | `RESULT_OUT_OF_RANGE` | A result or intermediate result outside the range, including a rounded result that reaches 10^100 and a power whose estimated magnitude is outside it (rejected before computing). |
| 422 | `NO_REAL_RESULT` | An even root of a negative number, or a negative base with a non-integer exponent. |
| 422 | `INVALID_ROOT_DEGREE` | A root degree that is not a whole number ≥ 2. |
| 404 | `NOT_FOUND` | Any other path, including `/api` and `/`. |
| 405 | `METHOD_NOT_ALLOWED` | Wrong method; `Allow` lists the allowed ones. |
| 413 | `BODY_TOO_LARGE` | Body above 16 384 bytes. |
| 500 | `INTERNAL_ERROR` | Unexpected failure, including a recovered panic; no internal details. |

Which error wins: first `413` while reading the body, then `INVALID_JSON` for the whole body, then the
first shape or value problem in document order. Every 400 is found before anything is evaluated, so a
422 only happens for a well-formed request. A 422 inside a nested operation uses the same code, and
its message starts with the operation name.

## `GET /api/health`

`GET` or `HEAD` → `200 {"status": "ok"}`; other methods → `405` with `Allow: GET, HEAD`.

## Examples

`-w` prints the status code after the body. Run from any shell.

```bash
curl -s -w '\n%{http_code}\n' -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "add", "a": 2, "b": 3}}'
```

```bash
curl -s -w '\n%{http_code}\n' -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "add", "a": 1, "b": {"op": "multiply", "a": 2, "b": 5}}}'
```

```bash
curl -s -w '\n%{http_code}\n' -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "add", "a": 0.1, "b": 0.2}}'
```

```bash
curl -s -w '\n%{http_code}\n' -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "divide", "a": 1, "b": 3}}'
```

```bash
curl -s -w '\n%{http_code}\n' -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "divide", "a": 5, "b": 0}}'
```

```bash
curl -s -w '\n%{http_code}\n' -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "add", "a": "2", "b": 3}}'
```

```bash
curl -s -w '\n%{http_code}\n' localhost:8080/api/v1/calculate
```

Expected output, in the same order:

| # | Body | Status |
|---|---|---|
| 1 | `{"result":"5"}` | 200 |
| 2 | `{"result":"11"}` | 200 |
| 3 | `{"result":"0.3"}` | 200 |
| 4 | `{"result":"0.3333333333"}` | 200 |
| 5 | `{"error":{"code":"DIVISION_BY_ZERO","message":"divide: division by zero"}}` | 422 |
| 6 | `{"error":{"code":"INVALID_EXPRESSION","message":"\"a\" must be a number or an operation, for example {\"expression\": {\"op\": \"add\", \"a\": 1, \"b\": 2}}"}}` | 400 |
| 7 | `{"error":{"code":"METHOD_NOT_ALLOWED","message":"use POST"}}` | 405 |
