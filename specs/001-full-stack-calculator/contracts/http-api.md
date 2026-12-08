# HTTP API contract

Base URL in development: `http://localhost:8080` (the Vite dev server proxies `/api` to it). In
Docker (P3) the UI and the API share `http://localhost:8080`.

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
- an **operation**: `{"op": O, "a": E, "b": E}`, exactly these three fields, where `O` is one of
  `add`, `subtract`, `multiply`, `divide` (P1) and `power`, `root`, `percentage` (P4).

`a` is the left operand on the display and `b` the right one. Field names are case-sensitive.
Depth: a number has depth 0; an operation has depth 1 + the deeper of its operands; maximum 64.
Body: at most 16 KB.

| `op` | Meaning |
|---|---|
| `add` | `a + b` |
| `subtract` | `a − b` |
| `multiply` | `a × b` |
| `divide` | `a ÷ b` |
| `power` (P4) | `a ^ b` |
| `root` (P4) | `ᵃ√b`, the `a`-th root of `b`; `a` is a whole number ≥ 2 |
| `percentage` (P4) | `a % of b` = `a × b / 100` |

### Success: `200 OK`

```json
{"result": "11"}
```

`result` is a decimal string in plain notation without trailing zeros (`"0.3"`, `"-10.5"`, `"0"`).
It is exact when the exact value is a terminating decimal with at most 20 significant digits;
otherwise it is rounded to 10 significant digits, halves away from zero.

### Errors

```json
{"error": {"code": "DIVISION_BY_ZERO", "message": "divide: division by zero"}}
```

Error catalog:

| Status | Code | When |
|---|---|---|
| 400 | `INVALID_JSON` | The body is not valid JSON, or there is data after it. |
| 400 | `INVALID_EXPRESSION` | Wrong shape anywhere in the tree: missing `expression`, `op`, `a` or `b`; an unknown, duplicated or wrongly cased field; an operand that is a string, `null`, boolean or array. The message includes a valid example. |
| 400 | `UNKNOWN_OPERATION` | `op` is not a supported operation. |
| 400 | `INVALID_NUMBER` | A number written with an exponent (`1e5`). |
| 400 | `NUMBER_OUT_OF_RANGE` | An operand with magnitude ≥ 10^100, or not zero and below 10^-100. |
| 400 | `EXPRESSION_TOO_DEEP` | Depth above 64. |
| 422 | `DIVISION_BY_ZERO` | `divide` by zero, or (P4) `0` to a negative power. |
| 422 | `RESULT_OUT_OF_RANGE` | A result or intermediate result outside the range, including a power whose estimated magnitude is outside it. |
| 422 | `NO_REAL_RESULT` | (P4) An even root of a negative number, or a negative base with a non-integer exponent. |
| 422 | `INVALID_ROOT_DEGREE` | (P4) A root degree that is not a whole number ≥ 2. |
| 404 | `NOT_FOUND` | Unknown path. |
| 405 | `METHOD_NOT_ALLOWED` | Wrong method; the `Allow` header lists the allowed one. |
| 413 | `BODY_TOO_LARGE` | Body above 16 KB. |
| 500 | `INTERNAL_ERROR` | Unexpected failure, including a recovered panic; no internal details. |

The whole tree is validated (all 400s) before anything is evaluated (422s). A 422 inside a nested
operation uses the same code, and its message starts with the operation name.

## `GET /api/health`

`200 {"status": "ok"}`.

## Examples

```bash
curl -s -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "add", "a": 2, "b": 3}}'
# {"result":"5"}

curl -s -X POST localhost:8080/api/v1/calculate \
  -d '{"expression": {"op": "add", "a": 1, "b": {"op": "multiply", "a": 2, "b": 5}}}'
# {"result":"11"}

curl -s -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "add", "a": 0.1, "b": 0.2}}'
# {"result":"0.3"}

curl -s -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "divide", "a": 1, "b": 3}}'
# {"result":"0.3333333333"}

curl -s -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "divide", "a": 5, "b": 0}}'
# 422 {"error":{"code":"DIVISION_BY_ZERO","message":"divide: division by zero"}}

curl -s -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "add", "a": "2", "b": 3}}'
# 400 {"error":{"code":"INVALID_EXPRESSION","message":"a must be a number or an operation, for example {\"expression\": {\"op\": \"add\", \"a\": 1, \"b\": 2}}"}}

curl -s localhost:8080/api/v1/calculate
# 405 {"error":{"code":"METHOD_NOT_ALLOWED","message":"use POST"}}
```
