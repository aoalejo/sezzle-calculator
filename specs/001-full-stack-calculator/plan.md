# Implementation Plan: Full-Stack Calculator

**Branch**: `docs/spec-full-stack-calculator` | **Date**: 2026-12-08 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/001-full-stack-calculator/spec.md`

**Status**: Settled with the author in a `/grill-with-docs` round (Q38–Q45), except the one open
item at the end of research R3.

## Summary

A keypad calculator. The React frontend turns key presses into tokens, builds an expression tree
with standard precedence and sends it to one Go endpoint, which validates the whole tree, evaluates
it with exact rational arithmetic (`math/big.Rat`), rounds once and returns the result as a decimal
string. Errors follow one JSON shape with a code per failure. Delivery order: P1 basic operations,
P2 validation and errors, P3 Docker, P4 optional operations, with a hard stop at 4 hours.

## Technical Context

**Language/Version**: Go, language version 1.22 (`go.mod`), built locally with 1.27.4; TypeScript
~5.8 (strict), React 19, Node 22.

**Primary Dependencies**: Go standard library only (`net/http`, `encoding/json`, `math/big`,
`math`). Frontend: React 19, Vite 6; no new runtime dependencies.

**Storage**: N/A (stateless).

**Testing**: `go test` (table-driven, `httptest`), `go test -coverprofile`; Vitest 3 + Testing
Library + user-event with `@vitest/coverage-v8`. `fetch` is mocked at the API client boundary.

**Target Platform**: local development (Vite dev server proxying `/api` to Go on 8080) and one
Docker image (P3) serving both on 8080.

**Project Type**: web application (frontend + backend).

**Performance Goals**: result or error within 1 second locally; requests rejected for size or range
answer in milliseconds, before any expensive work.

**Constraints**: body ≤ 16 KB, expression depth ≤ 64, magnitudes zero or in [10^-100, 10^100) at
every step, one rounding at output (exact up to 20 significant digits, otherwise 10). 4-hour budget
with a hard stop.

**Scale/Scope**: single anonymous user; one endpoint plus a health check; one screen.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-checked after Phase 1 design.*

| Principle | Check | Status |
|---|---|---|
| I. Correctness before features | Stories ordered P1 → P2 → P3 (Docker) → P4 (optional operations); tasks keep the app working end to end after P1; hard stop at 4 h. | Pass |
| II. Backend is the source of truth | The frontend only turns keys into a tree (precedence is grammar, not arithmetic) and shows the returned string. All arithmetic, validation and rounding live in Go. | Pass |
| III. One explicit API contract | [contracts/http-api.md](contracts/http-api.md): endpoint, shapes, every error code and status, `curl` examples. | Pass |
| IV. Small, idiomatic, testable units | Go standard library only; pure `calc` package separate from `httpapi`; React function components, a typed API client, no global state library. | Pass |
| V. Tests and coverage are deliverables | Test plan and coverage targets below; reports summarized in the README. | Pass |
| VI. Transparent AI usage | Prompts in `PROMPTS.md`, subagent briefs in `docs/AGENT_BRIEFS.md`. | Pass |
| VII. Readable history | One commit per task, Conventional Commits, one PR per story. | Pass |
| VIII. Human-owned decisions | Proposals below go through `/grill-with-docs` before the plan closes. | Pass |

No violations; Complexity Tracking is empty. Post-design re-check: still passes (see end).

## Project Structure

### Documentation (this feature)

```text
specs/001-full-stack-calculator/
├── spec.md
├── plan.md              # this file
├── research.md          # Phase 0: decisions and rejected alternatives
├── data-model.md        # Phase 1: expression, number rules, results, errors
├── quickstart.md        # Phase 1: how to run and validate end to end
├── contracts/
│   ├── http-api.md      # endpoint, shapes, error catalog, curl examples
│   └── keypad.md        # keypad tokens, transitions and tree building
├── checklists/requirements.md
└── tasks.md             # /speckit-tasks (not created here)
```

### Source Code (repository root)

```text
backend/
├── go.mod                       # go 1.22, no dependencies
├── cmd/server/
│   ├── main.go                  # wiring, server timeouts, optional static files (P3)
│   └── main_test.go
└── internal/
    ├── calc/                    # pure domain: no HTTP, no JSON
    │   ├── expr.go              # Expr, Number, Operation, Op constants, depth
    │   ├── number.go            # ParseNumber (plain literal → *big.Rat), range check
    │   ├── eval.go              # Eval: add, subtract, multiply, divide (+ P4 ops)
    │   ├── format.go            # Format: one rounding at output
    │   ├── errors.go            # *calc.Error{Kind, Op, …}
    │   └── *_test.go            # table-driven
    └── httpapi/                 # HTTP and JSON concerns
        ├── decode.go            # strict token-based decoder → calc.Expr
        ├── handler.go           # POST /api/v1/calculate, GET /api/health
        ├── errors.go            # error codes, statuses, JSON writer
        ├── middleware.go        # recover → 500, JSON 404/405, 16 KB limit → 413
        └── *_test.go            # httptest

frontend/src/
├── api/
│   ├── types.ts                 # Expression, CalcOutcome, ErrorCode
│   ├── serialize.ts             # Expression → JSON text, numbers written as raw digits
│   ├── calculate.ts             # fetch with 5 s timeout, response validation
│   └── *.test.ts
├── calculator/
│   ├── tokens.ts                # Token, KeypadState, Key
│   ├── keypad.ts                # pure reducer: (state, key) → state
│   ├── toExpression.ts          # tokens → Expression (precedence climbing)
│   ├── messages.ts              # error code → user text
│   └── *.test.ts                # table-driven
├── components/
│   ├── Calculator.tsx           # useReducer, "=" flow, physical keyboard
│   ├── Display.tsx              # expression line + result/error line (aria-live)
│   ├── Keypad.tsx               # buttons with accessible names
│   ├── Calculator.css
│   └── Calculator.test.tsx      # Testing Library, user's point of view
├── App.tsx                      # renders <Calculator />
└── test/setup.ts

Dockerfile                       # P3: multi-stage, one image serving UI and API
docker-compose.yml               # P3: `docker compose up --build`
.dockerignore
.github/workflows/ci.yml         # vet, test, lint, build on PRs
```

**Structure Decision**: the existing `backend/` and `frontend/` split stays. In Go, `calc` holds the
math and knows nothing about HTTP or JSON; `httpapi` owns decoding, the error catalog and HTTP
behavior. In React, everything that can be pure (keypad reducer, tree builder, serializer, message
mapping) lives outside components and is tested with tables; components stay thin.

## Plan decisions (settled in the grill)

1. **Error catalog**: the codes and statuses in [contracts/http-api.md](contracts/http-api.md).
2. **Strict decoding**: a small recursive decoder over `json.Decoder.Token()` with `UseNumber`,
   instead of structs with `DisallowUnknownFields` (see research R1).
3. **Layout**: the Go and TypeScript structure above.
4. **Keypad rules**: the transition table in [contracts/keypad.md](contracts/keypad.md).
5. **Timeouts**: frontend request timeout 5 s; server `ReadHeaderTimeout` 5 s, `ReadTimeout` and
   `WriteTimeout` 10 s.
6. **Content-Type**: not required on requests (plain `curl -d` sends a form type); responses are
   always `application/json`.
7. **Power and root bounds (P4)**: research R3.
8. **Docker (P3)**: one multi-stage image; Go serves the built frontend and the API on 8080;
   `docker-compose.yml` with one service.
9. **Coverage and CI**: targets below, enforced for the frontend in `vite.config.ts`; a GitHub
   Actions workflow runs the same checks on every PR.

## Test plan

| Layer | What | How |
|---|---|---|
| `calc` | Number parsing (formats, range), each operation, division by zero at any depth, range at every step, depth, rounding (exact ≤ 20 digits, 10-digit rounding, halves away from zero, carry `9.9999999999999999999999 → 10`), cancellation (`1 − 1 ÷ 3 × 3 = 0`), P4 ops and their errors | Table-driven tests, one table per function |
| `httpapi` | Every error code and status, strict decoding cases (nested unknown field, wrong case, duplicate, trailing data, `null`, string operand, exponent), 16 KB, depth 65, 404/405 JSON with `Allow`, panic → 500, success shapes | `httptest` against the real mux |
| `cmd/server` | Health check; static files when configured (P3) | `httptest` |
| `keypad.ts` | Every row of the transition table | Table-driven |
| `toExpression.ts` | Precedence, left grouping, `^` right grouping, `√` prefix, sign on numbers | Table-driven |
| `serialize.ts` / `calculate.ts` | Raw digits for long results; success, API error, non-contract response, network error, timeout | Mocked `fetch`, fake timers |
| `Calculator.tsx` | `1 + 2 × 5 =` → `11`; API error shown and expression kept; "Calculating…" and disabled keys; service unavailable; physical keyboard | Testing Library + user-event |

**Coverage targets**: Go `internal/calc` ≥ 95 % and `internal/httpapi` ≥ 90 % of
statements; frontend ≥ 90 % lines for `src/calculator` and `src/api`, ≥ 85 % overall. Reports:
`go tool cover -func` and Vitest's text and HTML reporters, summarized in the README.

## Delivery

One PR per story, cut from `main`, one commit per task (CLAUDE.md). P1 delivers a working end-to-end
calculator for `+ − × ÷`; P2 hardens validation and errors on both sides; P3 adds the Docker image;
P4 adds `^`, `√`, `ˣ√` and `% of`. README, coverage summary and `PROMPTS.md` are completed before
the hard stop whatever is left.

## Constitution Check (post-design)

Unchanged: all eight principles pass. The only new runtime code outside the two packages is the
optional static file server in `cmd/server` (P3), which keeps one origin and needs no CORS.

## Complexity Tracking

Empty: no constitution violations.
