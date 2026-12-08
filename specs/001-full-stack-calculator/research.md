# Research: Full-Stack Calculator

Decisions already settled in the spec grill (number model, contract shape, error statuses, keypad,
roots, order of stories) are recorded in `docs/DECISIONS.md` and `docs/adr/`. This file covers the
technical questions the plan adds; the author settled them in the plan grill (Q38–Q45).

## R1. Strict JSON decoding

- **Decision**: decode the body with `json.Decoder` (`UseNumber`) driven token by token by a small
  recursive function: expect `{`, read keys one by one (exact case, no duplicates, only the allowed
  ones), read each operand as a number (`json.Number`) or a nested object, track depth, then require
  `io.EOF` after the closing `}`. Wrap the body in `http.MaxBytesReader` (16 KB). The result is a
  `calc.Expr`; nothing is evaluated until decoding succeeds.
- **Rationale**: Go's struct decoding matches field names case-insensitively, keeps the last of
  duplicated keys, accepts `null` for anything, and `DisallowUnknownFields` does not reach a nested
  type with its own `UnmarshalJSON`. A token walk rejects all of those in one place, about 80 lines,
  and gives precise messages.
- **Alternatives**: structs plus `DisallowUnknownFields` (misses the cases above);
  `map[string]json.RawMessage` per node (still loses duplicates and case); a JSON Schema library (a
  dependency for 3 fields).

## R2. Numbers in and out

- **Parse**: the `json.Number` text must have no `e`/`E` (JSON's grammar already forbids leading
  zeros, `.5` and `5.`), then `new(big.Rat).SetString(text)`. `SetString` alone would accept `1e5`,
  `1/3` and `0x10`, so the format check comes first.
- **Range**: zero, or 10^-100 ≤ |x| < 10^100, checked on every operand and after every operation by
  comparing `|x|` with two precomputed `*big.Rat` bounds.
- **Format (one rounding)**: a rational is a terminating decimal exactly when its reduced denominator
  has no prime factors other than 2 and 5. If it terminates with at most 20 significant digits, print
  it exactly; otherwise round to 10 significant digits, halves away from zero: find the decimal
  exponent `e` of `|x|` from the digit lengths of numerator and denominator (adjusting by one after a
  comparison), scale by `10^(9−e)`, round to an integer, handle the carry (`9.9999999999…` →
  `10.00000000`), and place the decimal point. Trim trailing zeros. Never use `float64` here.
- **Rationale**: exactness for `+ − × ÷ %` and one well-defined rounding (ADR 0001).

## R3. Power and root bounds (P4)

- **Power `a ^ b`**:
  - `a = 0`: `b > 0` → `0`; `b = 0` → `1`; `b < 0` → `DIVISION_BY_ZERO`.
  - Estimate `log10|a| × b` with `float64` first; outside (−100, 100) → `RESULT_OUT_OF_RANGE`
    without computing.
  - Whole `b` with |b| ≤ 1000 and an estimated exact size under 100 000 digits → exact
    (`big.Int.Exp` on numerator and denominator; a negative `b` inverts).
  - Any other `b`: `a < 0` and `b` not whole → `NO_REAL_RESULT`; otherwise `math.Pow` on `float64`,
    converted to `big.Rat` and treated as a rounded result.
- **Root `ᵃ√b`**: `a` must be a whole number ≥ 2 (`INVALID_ROOT_DEGREE`); `b < 0` with even `a` →
  `NO_REAL_RESULT`; `b < 0` with odd `a` → `−(|b|^(1/a))`; `b = 0` → `0`. Use `math.Sqrt` for
  degree 2 (correctly rounded) and `math.Cbrt` for 3, `math.Pow(|b|, 1/a)` otherwise. The 10-digit
  output rounding hides the last-bit error: on Go 1.27.4 `math.Pow(64, 1/3.0)` is
  `3.999999999999999` and `math.Pow(8, 1/3.0)` is `1.9999999999999998`, both shown as `4` and `2`
  (`math.Cbrt(64)` is exactly `4`).
- **Rationale**: no request can make the server do unbounded work; exact where exactness is cheap.
- **Known limitation (Q46)**: after a root or a non-integer power, the value carries `float64` noise
  in its last bits, so a cancellation such as `√2 × √2 − 2` shows `0.0000000000000002734323463`
  instead of `0`. It is documented in the README; snapping such results to zero (tracking which
  values came from an approximate step) goes to "Next steps".
- **Alternatives**: Newton iteration on `big.Float` for roots (more code for digits nobody sees);
  rejecting all non-integer exponents (the assignment's "exponentiation" reads as general).

## R4. Tree building in the frontend

- **Decision**: precedence climbing over tokens (levels and grouping in `contracts/keypad.md`), a
  pure function with table tests.
- **Rationale**: a few dozen lines, handles right grouping for `^` and the `√` prefix naturally.
- **Alternatives**: shunting-yard (same result, less direct for prefix operators); sending tokens to
  the backend (rejected in the spec grill).

## R5. Sending numbers without JavaScript rounding

- **Decision**: `serialize.ts` writes the JSON text itself: operation objects through string
  concatenation with fixed keys, and number tokens as their validated digit strings. `JSON.stringify`
  is never given a `number` built from user or service digits.
- **Rationale**: a reused 20-digit result would lose digits as a JavaScript `number`.
  `JSON.rawJSON` would do the same job but needs a recent browser.

## R6. Router behavior and JSON errors

- **Decision**: register `/api/v1/calculate` and `/api/health` without method patterns and check the
  method in the handler (405 with `Allow` and a JSON body); register `/api/` as a JSON 404
  catch-all; wrap the mux in a recover middleware that answers a JSON 500 and logs the panic; map
  `*http.MaxBytesError` to 413. Server timeouts: `ReadHeaderTimeout` 5 s, `ReadTimeout` and
  `WriteTimeout` 10 s.
- **Rationale**: Go's `ServeMux` answers 404 and 405 in plain text (checked on Go 1.27.4).

## R7. Frontend failure detection

- **Decision**: `AbortController` with a 5 s timeout. A response is "inside the
  contract" only if it is JSON with either a string `result` (200) or an `error` object with string
  `code` and `message` (4xx). Anything else (network error, abort, empty 500 from the Vite proxy when
  Go is down, HTML) is "service unavailable".

## R8. Docker (P3)

- **Decision**: one multi-stage `Dockerfile` at the repo root: `node:22-alpine` builds the frontend,
  `golang:1.27-alpine` builds a static binary (`CGO_ENABLED=0`), and a small runtime image runs it
  with `STATIC_DIR` pointing at the built frontend. When `STATIC_DIR` is set, `cmd/server` serves
  those files at `/`; `/api/*` keeps the JSON API. `docker-compose.yml` has one service on port 8080,
  so `docker compose up --build` is the single command.
- **Rationale**: the assignment asks for "Dockerfile to run frontend + backend together"; one image
  and one origin need no CORS and no second server.
- **Alternatives**: two services (nginx for the UI, Go for the API) behind compose (more files and a
  proxy config for the same result).

## R9. Coverage and CI

- **Decision**: coverage targets in `plan.md`; Vitest `coverage.thresholds` enforces the frontend
  ones; Go targets are checked by reading `go tool cover -func` in the README summary. A GitHub
  Actions workflow on pull requests and `main` runs `gofmt -l`, `go vet`, `go test -cover`,
  `npm ci`, `npm run lint`, `npm test` and `npm run build`.
- **Rationale**: the Sonnet reviewer and the author see a green or red check on every PR; it costs
  one small file.

## R10. Go 1.22 language version

- `go.mod` says `go 1.22`, so standard-library APIs newer than 1.22 must not be used even though the
  local toolchain is 1.27.4. `go vet` (run by the repo's stop hook) includes the `stdversion`
  analyzer, which reports such uses.
