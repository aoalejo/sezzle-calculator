# Implementation Plan: Full-Stack Calculator

**Branch**: `docs/spec-full-stack-calculator` | **Date**: 2026-12-08 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/001-full-stack-calculator/spec.md`

**Status**: Settled with the author in `/grill-with-docs` rounds (Q38–Q50), after two adversarial
plan reviews.

## Summary

A keypad calculator. The React frontend turns key presses into tokens, builds an expression tree
with standard precedence and sends it to one Go endpoint, which validates the whole tree, evaluates
it with exact rational arithmetic (`math/big.Rat`), rounds once and returns the result as a decimal
string. Errors follow one JSON shape with a code per failure. Scope: P1 basic operations and P2
validation and errors; P3 (Docker) and P4 (optional operations) were deferred (Q47) and built after P1 and P2 merged. The work is
split into parallel backend and frontend tracks that meet only at the contract.

## Technical Context

**Language/Version**: Go, language version 1.22 (`go.mod`), built locally with 1.27.4; TypeScript
~5.8 (strict), React 19, Node 22.

**Primary Dependencies**: Go standard library only (`net/http`, `encoding/json`, `math/big`).
Frontend: React 19, Vite 6; no new runtime dependencies.

**Storage**: N/A (stateless).

**Testing**: `go test` (table-driven, `httptest`), `go test -coverprofile`; Vitest 3 + Testing
Library + user-event with `@vitest/coverage-v8`. `fetch` is mocked at the API client boundary.

**Target Platform**: local development (Vite dev server proxying `/api` to Go on 8080).

**Project Type**: web application (frontend + backend).

**Performance Goals**: result or error within 1 second locally.

**Constraints**: body ≤ 16 384 bytes, expression depth ≤ 64, magnitudes zero or in
[10^-100, 10^100) at every step, one rounding at output (terminating decimals exact, otherwise 10
significant digits without invented zeros). Clock checkpoints in tasks.md.

**Scale/Scope**: single anonymous user; one endpoint plus a health check; one screen.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-checked after Phase 1 design.*

| Principle | Check | Status |
|---|---|---|
| I. Correctness before features | P1 and P2 are planned first; P3 and P4 wait until they are merged (Q47). The app works end to end after wave 2. | Pass |
| II. Backend is the source of truth | The frontend only turns keys into a tree (precedence is grammar, not arithmetic) and shows the returned string. All arithmetic, validation and rounding live in Go. | Pass |
| III. One explicit API contract | [contracts/http-api.md](contracts/http-api.md): endpoint, shapes, every error code and status, runnable `curl` examples with expected output. | Pass |
| IV. Small, idiomatic, testable units | Go standard library only; pure `calc` package separate from `httpapi`; React function components, a typed API client, no global state library. | Pass |
| V. Tests and coverage are deliverables | Test plan and coverage targets below; report committed in `docs/COVERAGE.md` and summarized in the README. | Pass |
| VI. Transparent AI usage | Prompts in `PROMPTS.md`, subagent briefs in `docs/AGENT_BRIEFS.md`. | Pass |
| VII. Readable history | One commit per task, Conventional Commits, one PR per track, each under 400 lines. | Pass |
| VIII. Human-owned decisions | Every plan decision went through `/grill-with-docs` (Q38–Q50). | Pass |

No violations; Complexity Tracking is empty.

## Project Structure

### Documentation (this feature)

```text
specs/001-full-stack-calculator/
├── spec.md
├── plan.md              # this file
├── research.md          # decisions and rejected alternatives
├── data-model.md        # expression, number rules, results, errors
├── quickstart.md        # how to run and validate end to end
├── contracts/
│   ├── http-api.md      # endpoint, shapes, error catalog, curl examples
│   └── keypad.md        # keypad tokens, transitions and tree building
├── checklists/requirements.md
└── tasks.md             # tracks, PRs and waves
```

### Source Code (repository root)

```text
backend/
├── go.mod                       # go 1.22, no dependencies
├── cmd/server/
│   ├── main.go                  # wiring and server timeouts
│   └── main_test.go
└── internal/
    ├── calc/                    # pure domain: no HTTP, no JSON
    │   ├── expr.go              # Expr, Number, Operation, Op constants
    │   ├── errors.go            # *calc.Error{Kind, Op, Msg}
    │   ├── number.go            # ParseNumber (plain literal → *big.Rat), InRange
    │   ├── eval.go              # Eval: add, subtract, multiply, divide
    │   ├── format.go            # Format: one rounding at output
    │   └── *_test.go            # table-driven
    └── httpapi/                 # HTTP and JSON concerns
        ├── errors.go            # error catalog, statuses, JSON writers
        ├── middleware.go        # recover → JSON 500
        ├── decode.go            # read (413), validate, strict walk → calc.Expr
        ├── handler.go           # routes without method patterns, JSON 404/405
        └── *_test.go            # httptest

frontend/src/
├── api/
│   ├── types.ts                 # Expression, CalcOutcome, ErrorCode
│   ├── serialize.ts             # Expression → JSON text, numbers as raw digits
│   ├── calculate.ts             # fetch, 5 s timeout, contract check
│   └── *.test.ts
├── calculator/
│   ├── tokens.ts                # Token, Key, KeypadState, Action
│   ├── keypad.ts                # pure reducer with requestId
│   ├── toExpression.ts          # tokens → Expression (precedence climbing)
│   ├── messages.ts              # outcome → user text
│   └── *.test.ts                # table-driven
├── components/
│   ├── Display.tsx              # expression line + result/message line (aria-live)
│   ├── Keypad.tsx               # buttons with accessible names
│   ├── Calculator.tsx           # useReducer, request flow, physical keyboard
│   ├── Calculator.css
│   └── *.test.tsx               # Testing Library, user's point of view
├── App.tsx                      # renders <Calculator />
└── test/setup.ts

.github/workflows/ci.yml         # format, vet, tests with coverage, lint, build
docs/COVERAGE.md                 # committed coverage report
```

**Structure Decision**: the existing `backend/` and `frontend/` split stays. In Go, `calc` holds the
math and knows nothing about HTTP or JSON; `httpapi` owns reading, decoding, the error catalog and
HTTP behavior. In React, everything that can be pure (keypad reducer, tree builder, serializer,
message mapping) lives outside components and is tested with tables; components stay thin. The
files are grouped so that each track in tasks.md owns its own files.

## Plan decisions (settled in the grill)

1. **Error catalog**: the codes and statuses in [contracts/http-api.md](contracts/http-api.md), with
   an explicit rule for which error wins.
2. **Reading and decoding**: `ReadAll` with a 16 384-byte limit (413), `json.Valid`
   (`INVALID_JSON`), then a strict token walk (research R1).
3. **Routing**: no method patterns; JSON 404 and 405 with `Allow`; recover middleware (research R6).
4. **Layout**: the Go and TypeScript structure above.
5. **Keypad rules**: [contracts/keypad.md](contracts/keypad.md), including `−` starting a negative
   number (Q49), `requestId` with abort on `C`, and the Enter-on-a-button rule.
6. **Every error code has its own UI text** (Q38).
7. **Timeouts**: frontend 5 s; server `ReadHeaderTimeout` 5 s, `ReadTimeout` and `WriteTimeout` 10 s.
8. **Content-Type**: not required on requests; responses always `application/json`.
9. **Rounding**: terminating decimals exact at any length; otherwise 10 significant digits without
   invented zeros (Q48, research R2).
10. **CI and coverage**: a pinned GitHub Actions workflow on every PR; frontend thresholds enforced
    once the code exists; report committed in `docs/COVERAGE.md` (Q50, research R9).
11. **Scope**: P3 and P4 were deferred, with the review's findings recorded for when they were
    built (Q47, research R3 and R8); both were built after P1 and P2 merged (PRs #13–#15).

## Test plan

| Layer | What | How |
|---|---|---|
| `calc` | Number parsing (formats, range bounds), each operation, division by zero at any depth, range at every step, exact formatting (`FloatPrec`), 10-digit rounding through `roundSig` (ties, carry, no invented zeros), rounding to 10^100, cancellation (`1 − 1 ÷ 3 × 3 = 0`) | Table-driven tests, one table per function |
| `httpapi` | Every P1–P2 code and status; reading (17 KB → 413, empty body); decoding (nested unknown field, wrong case, duplicate, `null`, string operand, exponent, trailing data, top-level array, `op` not a string, depth 64 vs 65, first error wins); validate before evaluate; JSON 404 for `/`, `/api`, `/foo`; 405 with `Allow`; HEAD on health; panic → 500; `ErrAbortHandler` re-panics | `httptest` against the real handler |
| `cmd/server` | `envOr`; health through the handler | `httptest` |
| `keypad.ts` | Every row of the transition table, including negative numbers and late responses | Table-driven |
| `toExpression.ts` | Precedence, left grouping, negative numbers, frozen results | Table-driven |
| `serialize.ts` / `calculate.ts` | Raw digits for long results; ok; malformed `result`; 4xx and 5xx error JSON; empty 500; HTML; network error; timeout; caller abort | Mocked `fetch`, fake timers |
| Components | `1 + 2 × 5 =` → `11`; continue from a result; error shown and expression kept; local hints; "Calculating…" and disabled keys; unavailable; timeout; `C` cancels; physical keyboard including Tab + Enter on a key | Testing Library + user-event |

**Coverage targets**: Go `internal/calc` ≥ 95 % and `internal/httpapi` ≥ 90 % of statements;
frontend ≥ 90 % lines for `src/calculator` and `src/api`, ≥ 85 % overall.

## Delivery

Twelve PRs in four waves (tasks.md): the docs PR; a small foundation PR with every shared type; seven
parallel tracks (three backend, four frontend) in disjoint files; two integration PRs; and the
README and coverage PR. Each PR stays under 400 changed lines, one commit per task. Clock
checkpoints (UTC−3): tasks and analyze 04:50, P1 merged 07:00, P2 merged 08:30, docs frozen 09:30,
submission no later than 11:00.

## Constitution Check (post-design)

Unchanged: all eight principles pass.

## Complexity Tracking

Empty: no constitution violations.
