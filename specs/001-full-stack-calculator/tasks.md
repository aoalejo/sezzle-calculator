---
description: "Task list for the full-stack calculator"
---

# Tasks: Full-Stack Calculator

**Input**: `specs/001-full-stack-calculator/` (spec.md, plan.md, research.md, data-model.md,
contracts/http-api.md, contracts/keypad.md, quickstart.md)

**Scope**: P1 (US1) and P2 (US2). P3 (Docker) and P4 (optional operations) were deferred (author's
decision Q47) and built afterwards outside this task list, in PRs #13–#15 (see "Next steps" below).

**Tests**: required (constitution V). Write each task's tests first and see them fail, then
implement. Every task ends with its tests green, `gofmt -l .` empty, `go vet ./...` clean,
`npm run lint` and `npx tsc -b` clean, and one Conventional Commit.

**Task shape**: use case, files, a **Done when** that can be checked, and a size (S ≈ 15 min,
M ≈ 30 min). Field rules are cited from `data-model.md` as `Entity.field`, not repeated.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel with the other [P] tasks of its phase.
- **[Story]**: US1 (P1) or US2 (P2). Setup, Foundational and Polish tasks have no story label.
- Each description starts with its **track** (`foundation`, `api-calc`, `api-skeleton`,
  `api-decoder`, `api-calculate`, `ui-client`, `ui-keypad`, `ui-expression`, `ui-shell`,
  `ui-calculator`, `docs`). One track is one branch, one PR and one agent.

## Tracks, pull requests and waves

The foundation PR fixes every seam (Go types, error catalog, TypeScript types). After it merges,
seven tracks run at the same time, each in its own files; two integration tracks follow.

| Wave | PR | Branch | Track | Tasks | Waits for | Reviewed by |
|---|---|---|---|---|---|---|
| 0 | 1 | `docs/spec-full-stack-calculator` | docs | spec, plan, tasks | — | Alejo |
| 0 | 2 | `feat/foundation` | foundation | T001–T006 | PR 1 | Alejo + Sonnet |
| 1 | 3 | `feat/api-calc` | api-calc | T007–T010 | PR 2 | Alejo + Sonnet |
| 1 | 4 | `feat/api-skeleton` | api-skeleton | T011–T013 | PR 2 | Alejo + Sonnet |
| 1 | 5 | `feat/api-decoder` | api-decoder | T014, T028 | PR 2 | Alejo + Sonnet |
| 1 | 6 | `feat/ui-client` | ui-client | T016, T017 | PR 2 | Sonnet |
| 1 | 7 | `feat/ui-keypad` | ui-keypad | T018, T019 | PR 2 | Sonnet |
| 1 | 8 | `feat/ui-expression` | ui-expression | T020, T031 | PR 2 | Sonnet |
| 1 | 9 | `feat/ui-shell` | ui-shell | T021, T022 | PR 2 | Sonnet |
| 2 | 10 | `feat/api-calculate` | api-calculate | T015, T029, T030 | PRs 3, 4, 5 | Alejo + Sonnet |
| 2 | 11 | `feat/ui-calculator` | ui-calculator | T023–T026, T032–T034 | PRs 6–9 | Sonnet |
| 3 | 12 | `docs/readme-and-coverage` | docs | T027, T035–T041 | PRs 10, 11 | Alejo |

Every PR stays under 400 changed lines. Alejo reviews every PR that touches the API contract, error
handling or number validation (CLAUDE.md).

---

## Phase 1: Setup

- [X] T001 [P] **foundation** · Add the CI workflow in `.github/workflows/ci.yml`
  - Use case: every PR shows a green or red check (research R9).
  - On `pull_request` and pushes to `main`. Job `backend` (working directory `backend`):
    `actions/setup-go` with `go-version: '1.27.x'`; `test -z "$(gofmt -l .)"`; `go vet ./...`;
    `go test -coverprofile=coverage.out ./...`; `go tool cover -func=coverage.out`. Job `frontend`
    (working directory `frontend`): `actions/setup-node` with Node 22 and the npm cache keyed on
    `frontend/package-lock.json`; `npm ci`; `npm run lint`; `npm run coverage`; `npm run build`.
  - Done when: the workflow runs green on PR 2.
  - Size: S.
- [X] T002 [P] **foundation** · Replace the Vite template with an empty shell in `frontend/src/App.tsx`
  - Remove the counter, logos and template styles (`frontend/src/App.css`,
    `frontend/src/assets/react.svg`, the `vite.svg` link in `frontend/index.html`); `App` renders
    `<main><h1>Calculator</h1></main>`; `<title>Calculator</title>`; keep
    `frontend/src/test/smoke.test.tsx` passing.
  - Done when: `npm test`, `npm run lint` and `npm run build` pass.
  - Size: S.

---

## Phase 2: Foundational (the seams)

**Purpose**: every type and code that two tracks share. Nothing here computes.

- [X] T003 [P] **foundation** · Define expression types and domain errors in `backend/internal/calc/expr.go` and `backend/internal/calc/errors.go`
  - `type Expr interface{ isExpr() }`, `Number{Value *big.Rat}`, `Operation{Op Op; A, B Expr}`,
    `type Op string` with `Add`, `Subtract`, `Multiply`, `Divide` and `ParseOp(string) (Op, bool)`
    (data-model.md `Operation.op`). Depth is not computed in `calc`: the decoder owns it (T028).
  - `type Kind int` with `InvalidNumber`, `NumberOutOfRange`, `DivisionByZero`,
    `ResultOutOfRange`; `type Error struct{ Kind Kind; Op Op; Msg string }` whose `Error()` prefixes
    the operation name when `Op` is set (`divide: division by zero`) (data-model.md
    `Calculation error`).
  - Tests in `backend/internal/calc/expr_test.go` and `errors_test.go`: `ParseOp` for each name and
    an unknown one; messages with and without `Op`; `errors.As` on a wrapped `*Error`.
  - Done when: `go test ./internal/calc/` passes.
  - Size: S.
- [X] T004 **foundation** · Parse and range-check numbers in `backend/internal/calc/number.go`
  - `ParseNumber(literal string) (*big.Rat, error)` and `InRange(x *big.Rat) bool` per data-model.md
    `Number.value` and research R2: the literal must match `^-?(0|[1-9]\d*)(\.\d+)?$` (an exponent
    gives `InvalidNumber`) before `SetString`; zero or 10^-100 ≤ |x| < 10^100, else
    `NumberOutOfRange`; bounds precomputed once.
  - Table tests in `backend/internal/calc/number_test.go`: `0`, `-0.25`, `12345.678`, `1e5`, `1E5`,
    `1/3`, `0x10` (all `InvalidNumber` but the first three), 10^100 written out
    (`NumberOutOfRange`), 10^100 − 1 written out (ok), 10^-100 written out (ok), 10^-101 written out
    (`NumberOutOfRange`), `0.000` (ok).
  - Done when: tests pass.
  - Size: S. Depends on T003.
- [X] T005 [P] **foundation** · Write the error catalog in `backend/internal/httpapi/errors.go`
  - `type apiError struct{ Status int; Code, Message string }`, one constant per P1–P2 code in
    `contracts/http-api.md` (data-model.md `Calculation error.code`), `writeError(w, *apiError)` and
    `writeJSON(w, status, v)`, both setting `Content-Type: application/json; charset=utf-8`.
  - Tests in `backend/internal/httpapi/errors_test.go`: status per code, body shape, header.
  - Done when: tests pass.
  - Size: S.
- [X] T006 [P] **foundation** · Define the TypeScript types in `frontend/src/api/types.ts` and `frontend/src/calculator/tokens.ts`
  - `types.ts`: `Expression` = `{kind:'number', digits}` | `{kind:'op', op, a, b}`; `Op`
    (`add`/`subtract`/`multiply`/`divide`); `ErrorCode` (the P1–P2 codes); `CalcOutcome` =
    `{kind:'ok', result}` | `{kind:'error', code, message}` | `{kind:'unavailable'}`
    (data-model.md `Expression`, `Calculation error`).
  - `tokens.ts`: `Token` (number with `text` and `frozen`, operator with `op`), `Key`, `Phase`,
    `KeypadState` (`tokens`, `phase`, `result`, `hint`, `failure`, `requestId`), `Action`
    (`{type:'key', key}` | `{type:'response', requestId, outcome}`), `initialState`, per
    `contracts/keypad.md` "State".
  - Done when: `npx tsc -b` passes.
  - Size: S.

**Checkpoint**: merge PR 2; the seven wave-1 tracks start.

---

## Phase 3: User Story 1 - Basic operations on the keypad (Priority: P1) 🎯 MVP

**Goal**: `+ − × ÷` end to end, from keypad or keyboard to the Go service and back, exact.

**Independent Test**: start both parts, press `1 + 2 × 5 =` → `11`, `0.1 + 0.2 =` → `0.3`; run the
success examples in `contracts/http-api.md`.

### Track api-calc (PR 3)

- [X] T007 [P] [US1] **api-calc** · Format exact results in `backend/internal/calc/format.go`
  - `Format(x *big.Rat) (string, error)`, exact half of research R2: `n, exact := x.FloatPrec()`;
    when `exact`, return `x.FloatString(n)` (already minimal, no trailing zeros). Non-terminating
    values come in T008 (return an internal placeholder error until then).
  - Table tests in `backend/internal/calc/format_test.go`: the exact rows of data-model.md
    `Result` (`3/10`, `-21/2`, `0`, the 30-digit integer, `2^-30`, `2^100`).
  - Done when: those rows pass.
  - Size: S. Depends on T003.
- [X] T008 [US1] **api-calc** · Round non-terminating results in `backend/internal/calc/format.go`
  - A helper `roundSig(x *big.Rat, digits int) string`: decimal exponent `e` from the digit lengths
    of numerator and denominator (adjusted after one comparison), `places = max(0, digits−1−e)`,
    `x.FloatString(places)` (halves away from zero, carry included), then trim trailing zeros and a
    trailing `.`. `Format` uses it with 10 digits; a rounded value with magnitude ≥ 10^100 returns a
    `ResultOutOfRange` error (data-model.md `Result`).
  - Tests: `roundSig` directly for ties (`1.0000000005` → `1.000000001`, `-1.0000000005` →
    `-1.000000001`) and the carry (`9.9999999995` → `10`); `Format` rows `1/3`, `2/3`, `-2/3`,
    `10/3`, `1e15/3` → `333333333333333`, `9999999999/7` → `1428571428`, `1/(3·10^99)`, and
    `(3·10^100 − 1)/3` → `ResultOutOfRange`.
  - Done when: every data-model.md `Result` row passes and the placeholder is gone.
  - Size: M. Depends on T007.
- [X] T009 [P] [US1] **api-calc** · Evaluate the four operations in `backend/internal/calc/eval.go`
  - `Eval(e Expr) (*big.Rat, error)`: numbers as-is; `add`, `subtract`, `multiply`, `divide`; the
    divisor checked before `Quo` (`DivisionByZero`); `InRange` after every step
    (`ResultOutOfRange`); errors carry the operation (data-model.md `Evaluation`).
  - Table tests in `backend/internal/calc/eval_test.go`: `0.1 + 0.2 = 3/10`, `1 ÷ 3 × 3 = 1`,
    `1 − 1 ÷ 3 × 3 = 0`, `10 − 4 ÷ 2 = 8`, a division by zero nested on the right, an out-of-range
    product, an out-of-range intermediate that a later step would bring back in range.
  - Done when: tests pass.
  - Size: M. Depends on T003, T004.
- [X] T010 [US1] **api-calc** · Add Eval-then-Format tests in `backend/internal/calc/eval_format_test.go`
  - Every US1 acceptance value and the quickstart P1 rows (`11`, `8`, `0.3`, `0.3333333333`, `1`,
    `0`, `-10.5`, `15`).
  - Done when: tests pass and `go test -cover ./internal/calc/` reports ≥ 95 %.
  - Size: S. Depends on T008, T009.

### Track api-skeleton (PR 4)

- [X] T011 [P] [US1] **api-skeleton** · Add the recover middleware in `backend/internal/httpapi/middleware.go`
  - `recoverJSON(next http.Handler) http.Handler`: on panic, log it and answer
    `500 INTERNAL_ERROR`; re-panic `http.ErrAbortHandler` (research R6).
  - Tests in `backend/internal/httpapi/middleware_test.go` with a test-only handler that panics, and
    one that panics with `http.ErrAbortHandler`.
  - Done when: tests pass.
  - Size: S. Depends on T005.
- [X] T012 [US1] **api-skeleton** · Build the router in `backend/internal/httpapi/handler.go`
  - `NewHandler() http.Handler` with **no method patterns** (research R6): `/api/health` (GET and
    HEAD; else `405` with `Allow: GET, HEAD`) and `/` as a JSON `404 NOT_FOUND` catch-all, both
    wrapped in `recoverJSON`. `/api/v1/calculate` is not registered here (T015 adds it), so `main`
    never exposes a half-built endpoint.
  - Tests in `backend/internal/httpapi/handler_test.go`: health 200 and HEAD 200, `PUT /api/health`
    405 with `Allow: GET, HEAD`, `/api`, `/api/nope` and `/foo` JSON 404 (no redirect).
  - Done when: tests pass.
  - Size: M. Depends on T005, T011.
- [X] T013 [US1] **api-skeleton** · Wire the server in `backend/cmd/server/main.go`
  - Use `httpapi.NewHandler()` (the health check moves out of `main.go`) on an `http.Server` with
    `ReadHeaderTimeout` 5 s and `ReadTimeout`/`WriteTimeout` 10 s; keep `PORT`.
  - Update `backend/cmd/server/main_test.go` (`envOr`, health through the handler).
  - Done when: `go run ./cmd/server` answers `curl localhost:8080/api/health` with
    `{"status":"ok"}` and tests pass.
  - Size: S. Depends on T012.

### Track api-decoder (PR 5)

- [X] T014 [P] [US1] **api-decoder** · Decode requests (core) in `backend/internal/httpapi/decode.go`
  - `readBody(w, r) ([]byte, *apiError)`: `io.ReadAll(http.MaxBytesReader(w, r.Body, 16384))`;
    `*http.MaxBytesError` → `413 BODY_TOO_LARGE`; empty → `INVALID_JSON`.
  - `decodeExpression(body []byte) (calc.Expr, *apiError)`: `json.Valid` first (else
    `INVALID_JSON`), then a recursive walk over `json.Decoder.Token()` with `UseNumber`
    (research R1): the top level must be an object with only `expression`; an expression is a
    number (via `calc.ParseNumber`, mapping its kinds to `INVALID_NUMBER` / `NUMBER_OUT_OF_RANGE`) or
    an object with exactly `op`, `a`, `b` (data-model.md `Operation.op`, `Operation.a`,
    `Operation.b`); an unknown `op` → `UNKNOWN_OPERATION`; any other shape → `INVALID_EXPRESSION`
    with a valid example in the message. The first problem in document order wins.
  - Table tests in `backend/internal/httpapi/decode_test.go`: a number, `1 + 2 × 5`, `{}`, missing
    `b`, `"op": "mod"`, `"a": "2"`, broken JSON, an empty body, a 17 KB body.
  - Done when: tests pass.
  - Size: M. Depends on T003, T004, T005.

### Track api-calculate (PR 10, wave 2)

- [X] T015 [US1] **api-calculate** · Serve `POST /api/v1/calculate` in `backend/internal/httpapi/handler.go`
  - Add `/api/v1/calculate` as one more `case` in the path switch of `NewHandler` (other methods →
    `405` with `Allow: POST`): `readBody` → `decodeExpression` → `calc.Eval` → `calc.Format` →
    `200 {"result": "…"}`; `calc.Error` kinds `DivisionByZero` and `ResultOutOfRange` → 422 codes via
    `errors.As`. The whole tree is decoded (all 400s) before anything is evaluated (422s).
  - Tests in `handler_test.go`: `2 + 3` → `"5"`, `1 + 2 × 5` → `"11"`, `0.1 + 0.2` → `"0.3"`,
    `1 ÷ 3` → `"0.3333333333"`, `5 ÷ 0` → 422, `GET /api/v1/calculate` → 405 with `Allow: POST`,
    a request without `Content-Type` still works.
  - Done when: tests pass and the success `curl` examples in `contracts/http-api.md` return what
    they show.
  - Size: M. Depends on T010, T013, T014.

### Track ui-client (PR 6)

- [X] T016 [P] [US1] **ui-client** · Serialize expressions in `frontend/src/api/serialize.ts`
  - `serialize(e: Expression): string` writes the request JSON text by hand (research R5): fixed
    keys; numbers written as their digits after dropping a trailing `.`, checked against
    `^-?(0|[1-9]\d*)(\.\d+)?$` (throw on anything else: it is a bug, not user input); never passes a
    `number` to `JSON.stringify`.
  - Tests in `frontend/src/api/serialize.test.ts`: a number, a nested expression, `5.` → `5`, a
    30-digit frozen result kept digit for digit, a negative number; the output parses with
    `JSON.parse`.
  - Done when: tests pass.
  - Size: S. Depends on T006.
- [X] T017 [US1] **ui-client** · Call the API in `frontend/src/api/calculate.ts`
  - `calculate(e: Expression, signal?: AbortSignal): Promise<CalcOutcome>`: `POST
    /api/v1/calculate` with `serialize(e)`; a 5 s timeout and the caller's signal both abort one
    internal `AbortController` (no `AbortSignal.any`). Contract check (research R7): `200` with a
    string `result` matching `^-?(0|[1-9]\d*)(\.\d*[1-9])?$` → `ok`; any `4xx` or `5xx` with
    `{error: {code: string, message: string}}` → `error`; everything else (network error, abort,
    timeout, empty body, HTML) → `unavailable`.
  - Tests in `frontend/src/api/calculate.test.ts` with a mocked `fetch` and fake timers: 200 ok, a
    200 with `"1e5"` (unavailable), 422 error, JSON 500 error, empty 500, HTML 502, network error,
    timeout, caller abort.
  - Done when: tests pass.
  - Size: M. Depends on T006, T016.

### Track ui-keypad (PR 7)

- [X] T018 [P] [US1] **ui-keypad** · Handle editing keys in `frontend/src/calculator/keypad.ts`
  - Pure `reduce(state, action)` for every `editing` row of `contracts/keypad.md`: the 10-digit cap
    (a lone leading `0` before `.` does not count), one point, `±`, operators, `−` starting a
    negative number when no number is open, the lone-`-` rows, operator replacement, the
    32-operator cap, backspace on tokens, clear, and messages clearing on the next accepted key.
  - Table tests in `frontend/src/calculator/keypad.test.ts`, one row per transition row.
  - Done when: tests pass.
  - Size: M. Depends on T006.
- [X] T019 [US1] **ui-keypad** · Handle equals, pending, result and error in `frontend/src/calculator/keypad.ts`
  - The `equals`, `pending`, `result` and `error` rows: "Complete the expression", `requestId`
    incremented on each send and on `C`, `response` actions applied only when their `requestId`
    matches, frozen results, continuing from a result (`−` after a result subtracts).
  - Add their rows to `keypad.test.ts`, including `=`, `C`, a new expression, `=`, and the first
    response arriving last.
  - Done when: tests pass.
  - Size: M. Depends on T018.

### Track ui-expression (PR 8)

- [X] T020 [P] [US1] **ui-expression** · Build the expression tree in `frontend/src/calculator/toExpression.ts`
  - Precedence climbing per `contracts/keypad.md` "From tokens to an expression" (levels 1 and 2,
    left grouping); numbers keep their text.
  - Table tests in `frontend/src/calculator/toExpression.test.ts`: `1 + 2 × 5`, `10 − 4 − 2`,
    `8 ÷ 2 ÷ 2`, `3 × -2`, a lone number, a frozen result.
  - Done when: tests pass.
  - Size: S. Depends on T006.

### Track ui-shell (PR 9)

- [X] T021 [P] [US1] **ui-shell** · Render the display in `frontend/src/components/Display.tsx`
  - Props: tokens, phase, result, message. Two lines: the expression (`+ − × ÷`) and the result or
    message, the second with `aria-live="polite"`; long numbers scroll inside the display.
  - Tests in `frontend/src/components/Display.test.tsx`: renders an expression, a result, a message.
  - Done when: tests pass.
  - Size: S. Depends on T006.
- [X] T022 [P] [US1] **ui-shell** · Render the keypad in `frontend/src/components/Keypad.tsx`
  - Props: `onKey`, `pending`. A grid of `<button>`s with the accessible names in
    `contracts/keypad.md` "Keys"; every key but `C` disabled while pending; `onMouseDown` prevents
    the default so a mouse click does not move focus to the key.
  - Tests in `frontend/src/components/Keypad.test.tsx`: names, `onKey` calls, disabled state.
  - Done when: tests pass.
  - Size: S. Depends on T006.

### Track ui-calculator (PR 11, wave 2)

- [X] T023 [US1] **ui-calculator** · Compose the calculator in `frontend/src/components/Calculator.tsx`
  - `useReducer(reduce, initialState)`; when a send starts, call
    `calculate(toExpression(tokens), signal)` with a fresh `AbortController` and dispatch the
    outcome with its `requestId`; `C` aborts the controller; styles in
    `frontend/src/components/Calculator.css` that fit 375 px without horizontal page scroll; `App`
    renders `<Calculator />`.
  - Done when: the app works against the running Go server for the quickstart P1 rows.
  - Size: M. Depends on T017, T019, T020, T021, T022.
- [X] T024 [US1] **ui-calculator** · Test the calculator from the user's side in `frontend/src/components/Calculator.test.tsx`
  - With `fetch` mocked: `1 + 2 × 5 =` shows `11`; "Calculating…" and disabled keys while pending;
    `1 + 2 =` then `× 5 =` sends a tree whose left operand is the frozen `3`; `0.1 + 0.2 =` shows
    `0.3`.
  - Done when: tests pass.
  - Size: M. Depends on T023.
- [X] T025 [US1] **ui-calculator** · Map the physical keyboard in `frontend/src/components/Calculator.tsx`
  - A `keydown` listener for the keys in `contracts/keypad.md` "Keys"; Enter and Space are ignored
    when the event target is a button (the browser activates it); `/` calls `preventDefault`.
  - Tests in `Calculator.test.tsx`: `2+3` Enter shows `5`; `-5*2` Enter sends `multiply(-5, 2)`;
    Escape clears; Backspace deletes; Tab to `7` and Enter types `7` without sending.
  - Done when: tests pass.
  - Size: M. Depends on T023.
- [X] T026 [US1] **ui-calculator** · Update the smoke test in `frontend/src/test/smoke.test.tsx`
  - Assert the calculator renders (a button named "equals") instead of the old `h1` check.
  - Done when: `npm test` passes.
  - Size: S. Depends on T023.
- [X] T027 [US1] **docs** · Verify P1 end to end in the browser
  - Start both previews (`.claude/launch.json`), run the quickstart P1 rows, check 375 px.
  - Done when: every P1 row shows the expected value (checked in the browser; see `docs/AI_USAGE.md`).
  - Size: S. Depends on T015, T026.

**Checkpoint**: the calculator works end to end for `+ − × ÷` (MVP).

---

## Phase 4: User Story 2 - Validation and clear errors (Priority: P2)

**Goal**: every invalid request and uncomputable calculation has its own code, status and UI text,
and the UI survives an unavailable service.

**Independent Test**: the quickstart P2 rows and every row of the error catalog.

### Track api-decoder (PR 5)

- [X] T028 [US2] **api-decoder** · Finish strict decoding in `backend/internal/httpapi/decode.go`
  - Reject duplicates, wrong-case keys, `null`, booleans, arrays, a top-level value that is not an
    object, an `op` that is not a string, trailing data, and depth above 64 counted during the walk
    before recursing (the wrapper is not counted; a number has depth 0) — data-model.md
    `Number.value`, `Operation.op`, `Expression.depth`.
  - One table row per case in `decode_test.go`, plus "first problem in document order wins" rows
    (an unknown op before a bad number, and the reverse).
  - Done when: tests pass and `go test -cover ./internal/httpapi/` covers `decode.go` ≥ 90 %.
  - Size: M. Depends on T014.

### Track api-calculate (PR 10)

- [X] T029 [US2] **api-calculate** · Test the error catalog over HTTP in `backend/internal/httpapi/catalog_test.go`
  - One `httptest` row per P1–P2 code in `contracts/http-api.md` (status, code, JSON body,
    `Content-Type`); a tree with a division by zero on the left and an unknown op on the right gives
    400 (validate before evaluate); a 17 KB body gives 413.
  - Done when: tests pass and the error `curl` examples in the contract return what they show.
  - Size: M. Depends on T015, T028.
- [X] T030 [US2] **api-calculate** · Check backend coverage
  - `go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out` from `backend/`;
    add rows where `internal/calc` is below 95 % or `internal/httpapi` below 90 %.
  - Done when: both targets are met.
  - Size: S. Depends on T029.

### Track ui-expression (PR 8)

- [X] T031 [P] [US2] **ui-expression** · Write the user messages in `frontend/src/calculator/messages.ts`
  - `messageFor(outcome: CalcOutcome): string`: the P1–P2 rows of `contracts/keypad.md` "Messages".
  - Table tests in `frontend/src/calculator/messages.test.ts`: one row per code, an unknown code,
    unavailable.
  - Done when: tests pass.
  - Size: S. Depends on T006.

### Track ui-calculator (PR 11)

- [X] T032 [US2] **ui-calculator** · Show errors and local validation in `frontend/src/components/Calculator.tsx`
  - Error outcomes show `messageFor`; the tokens stay and the next key edits them.
  - Tests in `Calculator.test.tsx`: `5 ÷ 0 =` shows "Cannot divide by zero" and keeps `5 ÷ 0`, then
    `⌫ 2 =` shows `2.5`; `2 + =` shows "Complete the expression" with no `fetch`; the 11th digit is
    ignored; the 33rd operator shows "Expression too long".
  - Done when: tests pass.
  - Size: M. Depends on T024, T031.
- [X] T033 [US2] **ui-calculator** · Cover unavailable, timeout and cancel in `Calculator.test.tsx`
  - Network error and an empty 500 show "Service unavailable. Try again."; a JSON 500 shows "Server
    error. Try again."; a request that never answers shows unavailable after 5 s (fake timers); `C`
    while pending clears, and a late response after a new `=` is ignored.
  - Done when: tests pass.
  - Size: M. Depends on T032.
- [X] T034 [US2] **ui-calculator** · Check frontend coverage
  - `npm run coverage`: ≥ 90 % lines for `src/calculator` and `src/api`, ≥ 85 % overall; add rows
    where short.
  - Done when: targets are met.
  - Size: S. Depends on T033.
- [X] T035 [US2] **docs** · Verify P2 end to end in the browser
  - The quickstart P2 rows, including stopping the Go server.
  - Done when: every row behaves as listed (checked in the browser; see `docs/AI_USAGE.md`).
  - Size: S. Depends on T030, T034.

**Checkpoint**: required scope is complete.

---

## Phase 5: Polish and delivery

- [X] T036 [P] **docs** · Enforce frontend coverage thresholds in `frontend/vite.config.ts`
  - `coverage.thresholds`: 90 % lines for `src/calculator/**` and `src/api/**`, 85 % global.
  - Done when: `npm run coverage` passes locally and in CI.
  - Size: S.
- [X] T037 **docs** · Write the README in `README.md`
  - Setup, how to run each part, the `curl` examples from `contracts/http-api.md`, the mapping from
    the assignment's operations to keys (the optional ones included), design decisions
    (links to `docs/DECISIONS.md` and the ADR), assumptions, known limitations (results reused at 10
    digits, no parentheses, large non-terminating results rounded like a 10-digit calculator),
    "Next steps" (an "Ans" memory, accessibility polish, parentheses), AI usage
    linking `PROMPTS.md`, `docs/AGENT_BRIEFS.md` and `docs/AI_USAGE.md`; no work-in-progress banner.
  - Done when: every command in it runs as written (SC-006, SC-008).
  - Size: M.
- [X] T038 **docs** · Commit the coverage report in `docs/COVERAGE.md`
  - The `go tool cover -func` output, Vitest's text table and the commit hash they came from; the
    README links it and quotes the totals.
  - Done when: the numbers match a fresh run.
  - Size: S. Depends on T036.
- [X] T039 **docs** · Run the full quickstart validation
  - Every row of `quickstart.md`, UI and `curl`, at 375 px and desktop.
  - Done when: all rows pass; differences are fixed or listed as known limitations.
  - Size: S.
- [ ] T040 **docs** · Prune generated code across `backend/` and `frontend/src/`
  - Remove duplicated guards, unused types and exports, re-parsed strings (CLAUDE.md "Timebox and
    scope").
  - Done when: lint, vet and tests pass and no unused export remains.
  - Size: S.
- [X] T041 **docs** · Complete `docs/AI_USAGE.md` and `PROMPTS.md`
  - Timeline end times, who reviewed each PR, what was verified by hand, agent mistakes caught.
  - Done when: they agree with the PRs and the README.
  - Size: S.

---

## Dependencies and execution order

- **Wave 0**: PR 1 (docs), then PR 2 (T001–T006). T004 needs T003; the rest of PR 2 is parallel.
- **Wave 1** (seven agents at once, disjoint files): api-calc (T007 → T008; T009; then T010),
  api-skeleton (T011 → T012 → T013), api-decoder (T014 → T028), ui-client (T016 → T017), ui-keypad
  (T018 → T019), ui-expression (T020, T031), ui-shell (T021, T022).
- **Wave 2** (two agents): api-calculate (T015 → T029 → T030) after PRs 3–5; ui-calculator
  (T023 → T024, T025, T026 → T032 → T033 → T034) after PRs 6–9.
- **Wave 3**: T027 and T035 (browser checks), then Polish T036–T041.

## Implementation strategy

1. **Seams first**: PR 2 is small and fixes every shared type, so the wave-1 agents never wait on
   each other.
2. **MVP**: wave 2 integrates and T027 proves P1 end to end.
3. **Required scope**: P2 tasks ride in the same tracks (T028, T029–T030, T031–T034); T035 proves
   them.
4. **Always**: Polish before submitting. Clock checkpoints (UTC−3): tasks and analyze 04:50, P1
   merged 07:00, P2 merged 08:30, docs frozen 09:30, submission no later than 11:00.

## Next steps (not in this task list)

- **P3 Docker** (built in PR #13): one multi-stage image where Go serves the built frontend (research R8). When built:
  register `/` for static files without a method pattern (a `GET /` pattern next to `/api/` panics),
  disable directory listings, pin the runtime image.
- **P4 optional operations** (built in PRs #14 and #15): `^`, `√`, `ˣ√`, `% of` (spec US4, research R3). Before building, fix
  what the plan review measured: bound each value's size (exact powers took over 25 s inside 16 KB),
  carry an "approximate" flag so float results never print as exact, estimate powers from the exact
  `a − 1` and the exponent's parity, count `√` toward the operator cap.
- An "Ans" memory that keeps the full result for continued calculations.
- Parentheses.
