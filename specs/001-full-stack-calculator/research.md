# Research: Full-Stack Calculator

Decisions settled in the spec grill (number model, contract shape, error statuses, keypad, roots,
order of stories) are in `docs/DECISIONS.md` and `docs/adr/`. This file covers the technical
questions the plan adds; the author settled them in the plan grills (Q38–Q50), after two
adversarial plan reviews. Scope: P1 and P2 first; P3 and P4 were deferred (Q47) and built afterwards (PRs #13–#15).

## R1. Reading and decoding requests

- **Decision**: three steps, each with one error.
  1. `io.ReadAll(http.MaxBytesReader(w, r.Body, 16384))`; a `*http.MaxBytesError` → `413
     BODY_TOO_LARGE`; an empty body → `INVALID_JSON`.
  2. `json.Valid(body)`, else `INVALID_JSON` (this also rejects trailing data and a truncated body,
     whatever the token order).
  3. A recursive walk over `json.Decoder.Token()` with `UseNumber` on the valid bytes: the top level
     must be an object with only `expression`; an expression is a `json.Number` (parsed by
     `calc.ParseNumber`) or an object with exactly `op` (a string), `a` and `b`; keys are compared
     exactly and tracked per object to reject duplicates; any other token (`null`, booleans, arrays,
     strings as operands) is `INVALID_EXPRESSION`; depth is counted while walking and checked before
     recursing (`EXPRESSION_TOO_DEEP` above 64; the wrapper is not counted). The first problem in
     document order wins.
- **Rationale**: Go's struct decoding matches field names case-insensitively, keeps the last of
  duplicated keys, accepts `null` for anything, and `DisallowUnknownFields` does not reach a nested
  type with its own `UnmarshalJSON`. Reading and validating first makes the 413 and `INVALID_JSON`
  answers independent of where in the body the problem sits (the plan review showed a 20 KB body with
  an early bad operand getting 400 instead of 413 under a streaming walk).
- **Alternatives**: structs plus `DisallowUnknownFields` (misses the cases above); a streaming walk
  without `ReadAll` (error depends on token order); a JSON Schema library (a dependency for three
  fields).

## R2. Numbers in and out

- **Parse**: the `json.Number` text must match `^-?(0|[1-9]\d*)(\.\d+)?$` (so no exponent:
  `INVALID_NUMBER`), then `new(big.Rat).SetString(text)`. `SetString` alone would also accept `1e5`,
  `1/3` and `0x10`.
- **Range**: zero, or 10^-100 ≤ |x| < 10^100, checked on every operand and after every operation
  against two precomputed `*big.Rat` bounds.
- **Format (one rounding)**: `n, exact := x.FloatPrec()` (Go 1.22). If `exact`, the value is a
  terminating decimal: return `x.FloatString(n)`, which is exact and has no trailing zeros, whatever
  its length (Q48). Otherwise round to 10 significant digits: find the decimal exponent `e` of `|x|`
  from the digit lengths of numerator and denominator (adjusted after one comparison), take
  `places = max(0, 9 − e)`, and return `x.FloatString(places)` (halves away from zero, carry
  included) with trailing zeros trimmed. With `places = 0` for |x| ≥ 10^10, integer digits are never
  replaced by zeros. A rounded value that reaches 10^100 is `RESULT_OUT_OF_RANGE`. Never `float64`.
- **Checked on Go 1.27.4 with a scratch program**: `FloatPrec` gives `(1, true)` for `3/10`,
  `(30, true)` for `2^-30`, `(0, false)` for `1/3`; `FloatString` rounds `1.0000000005` to
  `1.000000001`, `-1.0000000005` to `-1.000000001` and `9.9999999995` to `10.000000000` with 9
  places; `9999999999/7` at 0 places is `1428571428`.
- **Rationale**: exactness for `+ − × ÷` and one rounding that never invents digits (ADR 0001).
- **Bounded work**: without powers, every value is built from at most 16 KB of digits through at most
  64 operations, so numerators and denominators stay small; the reviews' slow cases were all exact
  powers (P4, see R3).

## R3. Powers and roots (P4)

Not built now. Before building them, the plan review asks for: a size budget per value (exact powers
of 99-digit bases took over 25 s inside 16 KB, and `WriteTimeout` does not stop the goroutine); an
"approximate" flag carried through `Eval` so a `float64` result never prints as exact (`10 ^ 17.5`
printed `316227766016838016`); power estimates from the exact `a − 1` (`log1p`) with the exponent's
parity taken from `big.Int`; a ±101 slack on the estimate followed by an exact range check (`10 ^ -100`
estimates to exactly −100); and `√` tokens counted toward the operator cap.

## R4. Tree building in the frontend

- **Decision**: precedence climbing over tokens (levels and grouping in `contracts/keypad.md`), a pure
  function with table tests.
- **Rationale**: a few dozen lines, and it extends to right grouping and prefixes for P4.
- **Alternatives**: shunting-yard (same result, less direct for prefix operators); sending tokens to
  the backend (rejected in the spec grill).

## R5. Sending numbers without JavaScript rounding

- **Decision**: `serialize.ts` writes the JSON text itself: fixed keys, and number tokens as their
  validated digit strings. `JSON.stringify` is never given a `number` built from user or service
  digits.
- **Rationale**: a reused long result would lose digits as a JavaScript `number`. `JSON.rawJSON`
  would do the same job but needs a recent browser.

## R6. Routing and JSON errors

- **Decision**: register `/api/health`, `/api/v1/calculate` and `/` **without method patterns**; each
  handler checks the method and answers a JSON 405 with `Allow` (`GET, HEAD` for health, `POST` for
  calculate); `/` answers a JSON 404 for every other path (no `/api/` subtree, so `/api` is not
  redirected). A recover middleware answers a JSON 500 and logs the panic, re-panicking
  `http.ErrAbortHandler`. Server timeouts: `ReadHeaderTimeout` 5 s, `ReadTimeout` and `WriteTimeout`
  10 s.
- **Rationale**: Go's `ServeMux` answers 404 and 405 in plain text and redirects `/api` to `/api/`
  when that subtree exists (checked on Go 1.27.4); a `GET /` pattern next to `/api/` panics at
  startup (checked by the plan review). The scaffold's `GET /api/health` pattern is replaced.

## R7. Frontend failure detection

- **Decision**: one `AbortController` per request, aborted by a 5 s timer or by the caller (`C`).
  Inside the contract: `200` with a string `result` matching `^-?(0|[1-9]\d*)(\.\d*[1-9])?$`, or any
  `4xx`/`5xx` whose JSON is `{error: {code: string, message: string}}`. Everything else (network
  error, abort, timeout, empty 500 from the Vite proxy when Go is down, HTML, a malformed `result`)
  is "service unavailable". The keypad state's `requestId` makes a late response for an older request
  harmless.
- **Rationale**: a JSON 500 must show "Server error"; a malformed `result` must never be frozen and
  pasted into the next request's JSON.

## R8. Docker (P3)

Not built now. Design kept: one multi-stage image where Go serves the built frontend and the API on
one origin, with `docker compose up --build`. When built: serve static files from the `/` handler
(no method pattern), disable directory listings, pin the runtime image (for example
`gcr.io/distroless/static-debian12:nonroot`).

## R9. CI and coverage

- **Decision**: a GitHub Actions workflow on pull requests and `main`: Go pinned with
  `go-version: '1.27.x'`; `gofmt -l`, `go vet`, `go test -coverprofile`, `go tool cover -func`;
  Node 22 with `npm ci`, `npm run lint`, `npm run coverage` and `npm run build`. Frontend thresholds
  live in `vite.config.ts` (added in Polish, so early PRs are not blocked); Go targets are checked in
  tasks and reported. The committed report is `docs/COVERAGE.md`.
- **Rationale**: every PR from the parallel tracks gets the same checks; `go-version-file` would
  install 1.22, older than the local toolchain.

## R10. Go 1.22 language version

- `go.mod` says `go 1.22`, so standard-library APIs newer than 1.22 must not be used even though the
  local toolchain is 1.27.4. `go vet` (run by the repo's stop hook and CI) includes the `stdversion`
  analyzer, which reports them; `Rat.FloatPrec` is 1.22 and passes. Struct tags such as `omitzero`
  (1.24) are not caught by `stdversion`: do not use them.
