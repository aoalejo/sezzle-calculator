# Agent briefs

Prompts that Claude Code wrote for the subagents it delegated to, verbatim, in order. The author's own prompts are in [`PROMPTS.md`](../PROMPTS.md). Local paths are shortened: the scratch folder is `<scratchpad>` and the home folder's user name is `<user>`.

## 1. Decimal library facts (web-fetch agent, after prompt #5)

Used to answer the author's question about decimal types in Go (Q20).

```text
I need precise facts (not opinions) about decimal arithmetic options in Go, to choose a number type for a calculator API that supports add, subtract, multiply, divide, power (including non-integer exponents like 2^0.5) and square root. Read these pages and answer each question with a short factual line, citing which page it came from:

1. https://pkg.go.dev/github.com/cockroachdb/apd/v3 — Latest version and publish date. Does `Context` have methods for Add, Sub, Mul, Quo, Sqrt, Pow (and does Pow accept non-integer exponents?), Ln, Exp? How does it signal division by zero and overflow (Condition flags / errors)? How do you parse a string (`NewFromString` / `SetString`), and does parsing accept "NaN", "Infinity" and exponent notation like "1E+3"? How do you format a Decimal without exponent notation (e.g. `Text('f')`)? Is there JSON (un)marshalling support?
2. https://pkg.go.dev/github.com/shopspring/decimal — Latest version and date. Is there a Sqrt method? Does Pow support non-integer exponents (and is there PowWithPrecision)? What is DivisionPrecision's default? JSON marshalling: does it marshal as a quoted string by default (MarshalJSONWithoutQuotes)?
3. https://pkg.go.dev/github.com/govalues/decimal — Latest version and date. Max precision (digits)? Does it have Sqrt, Pow with non-integer exponents, Exp, Log? How does it report division by zero/overflow?
4. https://pkg.go.dev/math/big — Confirm: `big.Rat` supports Add, Sub, Mul, Quo (what happens on division by zero?), and has no Sqrt; `big.Float` has Sqrt. Confirm the Go standard library has no decimal type.

Keep the answer under 350 words, organized by the four numbered items.
```

## 2. Adversarial review against the assignment (general-purpose agent, prompt #10)

```text
You are an adversarial reviewer for a take-home technical assessment. Your job is to find every way the current spec and docs fail, misread, over-reach or put at risk the assignment as it will be graded. Do NOT edit, create or delete any file, and do not run git commands that change state. Read only.

Repo: /Users/<user>/Developer/CVS/Alejo/challenges/sezzle-calculator (branch `docs/spec-full-stack-calculator`).

Source of truth for scope: `challenge/ASSIGNMENT.md` (the original assignment; it is git-ignored and will not be published). Read it first, fully.

Then read fully: `specs/001-full-stack-calculator/spec.md`, `.specify/memory/constitution.md`, `docs/DECISIONS.md`, `docs/adr/0001-decimal-numbers-as-json-strings.md`, `docs/GLOSSARY.md`, `README.md`, `CLAUDE.md`, `docs/AI_USAGE.md`, `PROMPTS.md`. Glance at `backend/cmd/server/main.go` and `frontend/src/App.tsx` to see what exists (only a scaffold: a health check and the Vite template; no feature code yet).

Context: graded on correctness, clarity, maintainability, tests and coverage, documentation, and the prompts used. Suggested time budget ~2–4 hours. Submission is due today at 13:00 (UTC−3); it is about 03:30 now and implementation has not started.

Check, at minimum:
- Every functional and non-functional requirement and every deliverable in the assignment is covered by the spec, with nothing silently dropped or reinterpreted (operations including the optional ones, frontend input validation and error handling, responsive design, REST endpoints, JSON results, edge cases, idiomatic code, unit tests for both layers, coverage report, README contents, Dockerfile, sharing prompts).
- Places where the spec's design departs from the assignment's wording or a grader's likely expectations, and whether the departure is justified and documented so a grader will not read it as a miss.
- Scope and time risk against "prioritize correctness, clarity, and maintainability over extra features" and the time budget.
- What a grader will actually try (UI and curl) and whether it will surprise or fail them.
- Contradictions between the docs (spec, constitution, DECISIONS, ADR, glossary, CLAUDE.md, README, AI_USAGE, PROMPTS).

Output: a numbered list of warnings, most severe first. For each: severity (blocker / high / medium / low), location (file:line where possible), what is wrong, why it matters for grading, and a concrete suggested fix. Then one short paragraph with your overall verdict. Be specific and skeptical; do not pad with praise. Keep it under 700 words.
```

## 3. Adversarial staff-engineer review (general-purpose agent, prompt #10)

```text
You are a skeptical staff engineer doing an adversarial design review before an implementation plan is written. Find design flaws, hidden complexity, correctness traps, security and robustness gaps, testability problems and doc inconsistencies. Do NOT edit, create or delete any file, and do not run git commands that change state. Read only. You may write throwaway Go or Node snippets under <scratchpad>/review/ if you need to check a behavior (no network module downloads).

Repo: /Users/<user>/Developer/CVS/Alejo/challenges/sezzle-calculator (branch `docs/spec-full-stack-calculator`). It is a take-home: React + TypeScript frontend, Go REST backend, ~2–4 h budget, due today 13:00 (UTC−3); it is about 03:30 and only a scaffold exists (health check in `backend/cmd/server/main.go`, Vite template in `frontend/`).

Read fully: `specs/001-full-stack-calculator/spec.md`, `.specify/memory/constitution.md`, `docs/DECISIONS.md`, `docs/adr/0001-decimal-numbers-as-json-strings.md`, `docs/GLOSSARY.md`, `CLAUDE.md`. The original assignment is in `challenge/ASSIGNMENT.md` if you need it.

Facts about the chosen library, `github.com/shopspring/decimal` v1.6.0, read from its source: `Div` rounds to `DivisionPrecision` digits after the decimal point (default 16 places, not significant digits); `DivRound(d2, places)` chooses the places; `QuoRem` (used by division) panics on a zero divisor; `Pow` is exact for non-negative integer exponents and otherwise rounds to a number of places; `PowWithPrecision` returns errors for 0^0, 0^negative, negative^non-integer and results too large to represent; `Sqrt` uses `DivisionPrecision` places and errors on negatives; `NewFromString` accepts scientific notation (`1e5`), a leading `.` (`.0001`) and the Unicode minus sign; JSON marshalling emits quoted strings by default.

Review, at minimum:
- The request contract (`{"expression": E}`, E = decimal string | `{"op","a","b"}`), its strictness, evolvability and how it will be decoded and validated in Go and typed in TypeScript.
- The error model (400 / 422 / 405 / 413 / 500) and its HTTP semantics.
- The number rules: 16 significant digits for inexact steps, results that went through any inexact step rounded to 10 significant digits, exact results in full, |x| < 10^100. Is "exact vs inexact" well defined and implementable for divide, root and power with this library? Does the range check happen before expensive work (for example `power` with a huge exponent, or long multiplication chains)? Any way to hang, panic or exhaust the server within a 16 KB body and depth 64?
- Root semantics (odd roots of negatives, non-integer or negative degree), power edge cases, percentage.
- The frontend building the expression tree with operator precedence while the constitution says the backend is the source of truth; the keypad state machine (continue from result, ±, ⌫ over multi-char tokens, operator replacement, 10-digit limit vs longer results reused as operands).
- Testability and maintainability, and over-engineering relative to the time budget.
- Inconsistencies between spec, ADR, DECISIONS, glossary, CLAUDE.md and the constitution.

Output: a numbered list of warnings, most severe first. For each: severity (blocker / high / medium / low), location (file:line where possible), the problem, a concrete failure scenario, and a suggested fix. End with a short paragraph naming the 3 changes you would insist on before the plan. Be specific and skeptical; no praise padding. Keep it under 800 words.
```

## 4. Adversarial plan review against the assignment (general-purpose agent, prompt #16)

```text
You are an adversarial reviewer for a take-home technical assessment. The spec was already reviewed; now review the implementation plan and its design artifacts. Find every way they fail, misread, over-reach or put at risk the assignment as it will be graded. Do NOT edit, create or delete any file, and do not run git commands that change state. Read only. Ignore `specs/001-full-stack-calculator/tasks.md` if it appears: it is being written right now.

Repo: /Users/<user>/Developer/CVS/Alejo/challenges/sezzle-calculator (branch `docs/spec-full-stack-calculator`). Use the real absolute path of the current working directory.

Source of truth for scope: `challenge/ASSIGNMENT.md` (git-ignored, not published). Read it first, fully.

Then read fully: `specs/001-full-stack-calculator/plan.md`, `research.md`, `data-model.md`, `quickstart.md`, `contracts/http-api.md`, `contracts/keypad.md`, `spec.md`; `.specify/memory/constitution.md`; `docs/DECISIONS.md`; `docs/adr/0001-exact-rational-arithmetic.md`; `docs/GLOSSARY.md`; `CLAUDE.md`; `README.md`; `docs/AI_USAGE.md`. Glance at `backend/` and `frontend/src/` to see what exists (only a scaffold).

Context: graded on correctness, clarity, maintainability, tests and coverage, documentation, and the prompts used. Suggested time budget ~2–4 hours. Submission is due today at 13:00 (UTC−3); it is about 04:05 now and implementation has not started.

Check, at minimum:
- Every requirement and deliverable in the assignment is planned somewhere (operations, frontend validation and error handling, responsive design, REST endpoints, JSON, edge cases, unit tests for both layers, coverage report, README contents, Dockerfile, prompts).
- The `curl` examples and the expected outputs in the contract and quickstart: are they correct under the stated rules (precedence, rounding, error codes, statuses)? Would they work as written on macOS and Linux shells?
- What a grader will try in the UI and with `curl`, and whether anything in the plan will surprise or fail them.
- Scope and time realism of the plan against the budget and the deadline; anything a grader would read as over-engineering or as a miss.
- Contradictions between the plan artifacts, the spec, the constitution, DECISIONS, the ADR, the glossary and CLAUDE.md.

Output: a numbered list of warnings, most severe first. For each: severity (blocker / high / medium / low), location (file:line where possible), what is wrong, why it matters for grading, and a concrete suggested fix. Then one short paragraph with your overall verdict. Be specific and skeptical; no praise padding. Keep it under 700 words.
```

## 5. Adversarial staff-engineer plan review (general-purpose agent, prompt #16)

```text
You are a skeptical staff engineer doing an adversarial review of an implementation plan before tasks are handed to junior agents. Find design flaws, ambiguities a junior implementer would trip on, correctness traps, robustness and security gaps, testability problems and inconsistencies. Do NOT edit, create or delete any file in the repo, and do not run git commands that change state. Ignore `specs/001-full-stack-calculator/tasks.md` if it appears: it is being written right now. You may write throwaway Go or Node programs under <scratchpad>/plan-review/ to check behavior (standard library only, no network downloads). The local Go toolchain is 1.27.4; the module declares `go 1.22`.

Repo: the current working directory (`sezzle-calculator`, branch `docs/spec-full-stack-calculator`). Take-home: React + TypeScript frontend, Go REST backend, ~2–4 h budget, due today 13:00 (UTC−3); it is about 04:05 and only a scaffold exists.

Read fully: `specs/001-full-stack-calculator/plan.md`, `research.md`, `data-model.md`, `contracts/http-api.md`, `contracts/keypad.md`, `quickstart.md`, `spec.md`; `.specify/memory/constitution.md`; `docs/adr/0001-exact-rational-arithmetic.md`; `docs/DECISIONS.md`; `CLAUDE.md`. Look at `backend/cmd/server/main.go`, `frontend/vite.config.ts` and `frontend/package.json` for what exists.

Review, at minimum:
- The strict decoder in research R1 (`json.Decoder.Token()` with `UseNumber`): does it really detect duplicates, wrong case, `null`, nested unknown fields and trailing data as described? Edge cases such as a top-level array, an empty body, `{"expression": {}}`, very deep nesting before the depth check, and the 16 KB limit interacting with `MaxBytesReader`.
- The result formatting algorithm in research R2 and the examples in data-model.md: try to find inputs where it is wrong (exponent off by one, carry, negative numbers, values near the range bounds, terminating decimals with more than 20 digits).
- Range checks and work bounds (R2, R3): any input within 16 KB and depth 64 that still causes heavy CPU or memory (long rational chains, huge denominators from divisions, power estimates).
- Router and middleware (R6) and the P3 static file server: route precedence between `/`, `/api/` and the two API paths, 405 with `Allow`, JSON 404, recover, 413 detection.
- The keypad contract: missing or conflicting transitions, the 32-operator cap versus depth 64, frozen results, `±` on frozen values, `C` during pending and late responses, precedence climbing with the `√` prefix and right-grouping `^`, raw-digit serialization.
- Go 1.22 language version: any API the plan relies on that is newer than Go 1.22.
- The Docker plan (image tags, static binary, `STATIC_DIR`), the CI plan, coverage targets and the test plan: realism and gaps.
- Anything a junior implementer would have to guess.

Output: a numbered list of warnings, most severe first. For each: severity (blocker / high / medium / low), location (file:line where possible), the problem, a concrete failure scenario (with the checked output if you ran something), and a suggested fix. End with the 3 changes you would insist on before tasks are executed. Be specific and skeptical; no praise padding. Keep it under 800 words.
```

## 6. Foundation, backend tasks T003–T005 (Haiku agent in a worktree, prompt #21)

````text
You are implementing three small backend tasks of a Go project, test first, with one commit per task. Work only in your current working directory (a git worktree of the repo, on its own branch). Do not push, do not open PRs, do not edit any file outside the ones listed below, and do not edit `specs/` or `docs/`.

Context: a calculator API in Go (module `github.com/aoalejo/sezzle-calculator/backend`, in `backend/`; `go.mod` declares `go 1.22`, so use no standard-library API newer than Go 1.22). Read these first: `specs/001-full-stack-calculator/tasks.md` (tasks T003, T004, T005), `specs/001-full-stack-calculator/data-model.md`, `specs/001-full-stack-calculator/research.md` (section R2), `specs/001-full-stack-calculator/contracts/http-api.md` (error catalog), and `CLAUDE.md`.

Task T003 — `backend/internal/calc/expr.go` and `backend/internal/calc/errors.go` (package `calc`):
- `type Expr interface{ isExpr() }`; `type Number struct{ Value *big.Rat }`; `type Operation struct{ Op Op; A, B Expr }`; both implement `isExpr()`.
- `type Op string` with constants `Add = "add"`, `Subtract = "subtract"`, `Multiply = "multiply"`, `Divide = "divide"`, and `func ParseOp(s string) (Op, bool)` (true only for those four names, exact case).
- `type Kind int` with constants `InvalidNumber`, `NumberOutOfRange`, `DivisionByZero`, `ResultOutOfRange` (start at `iota + 1` so the zero value is not a valid kind).
- `type Error struct{ Kind Kind; Op Op; Msg string }` with `func (e *Error) Error() string` returning `string(e.Op) + ": " + e.Msg` when `Op` is set, else `e.Msg`.
- Do not compute expression depth anywhere in `calc`.
- Tests: `backend/internal/calc/expr_test.go` (table test of `ParseOp` for the four names, `"Add"`, `"mod"`, `""`) and `backend/internal/calc/errors_test.go` (message with and without `Op`; `errors.As` finds a `*Error` wrapped with `fmt.Errorf("x: %w", err)`).

Task T004 — `backend/internal/calc/number.go`:
- `func ParseNumber(literal string) (*big.Rat, error)`: the literal must match the regexp `^-?(0|[1-9]\d*)(\.\d+)?$`; otherwise return `&Error{Kind: InvalidNumber, Msg: ...}` (mention "exponent" in the message when the literal contains `e` or `E`, otherwise say it is not a plain decimal number). Only then call `new(big.Rat).SetString(literal)`. If the value is not `InRange`, return `&Error{Kind: NumberOutOfRange, Msg: ...}`.
- `func InRange(x *big.Rat) bool`: true for zero, or when 10^-100 ≤ |x| < 10^100. Precompute both bounds once as package-level `*big.Rat` values (build them with `big.Int.Exp`, not from strings with exponents).
- Table tests in `backend/internal/calc/number_test.go`: `0`, `-0.25`, `12345.678` ok; `1e5`, `1E5`, `1/3`, `0x10`, `.5`, `5.`, `01` → `InvalidNumber`; `1` followed by 100 zeros (that is 10^100) → `NumberOutOfRange`; 100 nines (10^100 − 1) ok; `0.` followed by 99 zeros and a `1` (that is 10^-100) ok; `0.` followed by 100 zeros and a `1` (10^-101) → `NumberOutOfRange`; `0.000` ok and equal to zero. Build the long literals with `strings.Repeat` in the test. Check the error kind with `errors.As`.

Task T005 — `backend/internal/httpapi/errors.go` (package `httpapi`):
- `type apiError struct{ Status int; Code, Message string }`.
- String constants for every code in the P1–P2 catalog of `contracts/http-api.md`: `INVALID_JSON`, `INVALID_EXPRESSION`, `UNKNOWN_OPERATION`, `INVALID_NUMBER`, `NUMBER_OUT_OF_RANGE`, `EXPRESSION_TOO_DEEP` (400); `DIVISION_BY_ZERO`, `RESULT_OUT_OF_RANGE` (422); `NOT_FOUND` (404); `METHOD_NOT_ALLOWED` (405); `BODY_TOO_LARGE` (413); `INTERNAL_ERROR` (500). Name them `CodeInvalidJSON`, `CodeInvalidExpression`, and so on.
- `func statusFor(code string) int` (unknown codes → 500) and `func newError(code, message string) *apiError` that fills `Status` from `statusFor`.
- `func writeJSON(w http.ResponseWriter, status int, v any)`: set `Content-Type: application/json; charset=utf-8`, write the status, then the bytes of `json.Marshal(v)` with no trailing newline.
- `func writeError(w http.ResponseWriter, e *apiError)`: writes `{"error":{"code":"…","message":"…"}}` with `e.Status`.
- Tests in `backend/internal/httpapi/errors_test.go` with `httptest.NewRecorder`: the status of every code, the exact JSON body of one error, the `Content-Type` header, and an unknown code mapping to 500.

Rules:
- Test first: write each task's test, run it and see it fail, then implement until it passes.
- After each task, from `backend/`: `gofmt -l .` must print nothing, `go vet ./...` must pass, `go test ./...` must pass. Then commit only that task's files with a Conventional Commit message such as `feat(calc): add expression types and domain errors`, `feat(calc): parse and range-check plain decimal numbers`, `feat(httpapi): add the error catalog and JSON writers`. End each commit message with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never use `--no-verify`.
- Keep the code small and idiomatic, with doc comments on exported identifiers and no comments that only restate the code.

When done, reply with: the branch name of your worktree, the three commit hashes and messages, the output of `go test ./...` and `go vet ./...`, and anything in the task text you had to guess.
````

## 7. Foundation, setup and frontend tasks T001, T002, T006 (Haiku agent in a worktree, prompt #21)

````text
You are implementing three small setup tasks of a React + TypeScript + Go project, with one commit per task. Work only in your current working directory (a git worktree of the repo, on its own branch). Do not push, do not open PRs, do not edit any file outside the ones listed below, and do not edit `specs/` or `docs/`.

Read these first: `specs/001-full-stack-calculator/tasks.md` (tasks T001, T002, T006), `specs/001-full-stack-calculator/contracts/keypad.md` ("State"), `specs/001-full-stack-calculator/contracts/http-api.md` (error catalog), `specs/001-full-stack-calculator/data-model.md`, and `CLAUDE.md`. The frontend is in `frontend/` (React 19, TypeScript strict, Vite, Vitest). Run `npm ci` in `frontend/` first if `node_modules` is missing.

Task T001 — `.github/workflows/ci.yml`:
- Name `CI`; triggers: `pull_request`, and `push` to `main`.
- Job `backend` on `ubuntu-latest`, `defaults.run.working-directory: backend`: `actions/checkout@v4`; `actions/setup-go@v5` with `go-version: '1.27.x'` and `cache-dependency-path: backend/go.sum` only if a `go.sum` exists (there is none today, so leave caching at its default); steps `test -z "$(gofmt -l .)"`, `go vet ./...`, `go test -coverprofile=coverage.out ./...`, `go tool cover -func=coverage.out`.
- Job `frontend` on `ubuntu-latest`, `defaults.run.working-directory: frontend`: `actions/checkout@v4`; `actions/setup-node@v4` with `node-version: 22`, `cache: npm`, `cache-dependency-path: frontend/package-lock.json`; steps `npm ci`, `npm run lint`, `npm run coverage`, `npm run build`.
- Check that the YAML parses (for example `ruby -ryaml -e 'YAML.load_file(".github/workflows/ci.yml")'` or `python3 -c` with any YAML parser you have; if none is available, review it carefully by eye).

Task T002 — replace the Vite template with an empty shell:
- `frontend/src/App.tsx` renders exactly `<main><h1>Calculator</h1></main>` (a default-exported function component `App`, no state, no CSS import).
- Delete `frontend/src/App.css`, `frontend/src/assets/react.svg` (and the empty `assets/` folder) and `frontend/public/vite.svg`.
- In `frontend/index.html`, remove the `<link rel="icon" … href="/vite.svg" />` line and set `<title>Calculator</title>`.
- Leave `frontend/src/index.css`, `frontend/src/main.tsx` and `frontend/src/test/` as they are; `frontend/src/test/smoke.test.tsx` must keep passing.

Task T006 — TypeScript types (no runtime logic beyond `initialState`):

`frontend/src/api/types.ts`:
```ts
export type Op = 'add' | 'subtract' | 'multiply' | 'divide'
export type NumberLiteral = { kind: 'number'; digits: string }
export type Operation = { kind: 'op'; op: Op; a: Expression; b: Expression }
export type Expression = NumberLiteral | Operation
export type ErrorCode =
  | 'INVALID_JSON' | 'INVALID_EXPRESSION' | 'UNKNOWN_OPERATION' | 'INVALID_NUMBER'
  | 'NUMBER_OUT_OF_RANGE' | 'EXPRESSION_TOO_DEEP' | 'DIVISION_BY_ZERO' | 'RESULT_OUT_OF_RANGE'
  | 'NOT_FOUND' | 'METHOD_NOT_ALLOWED' | 'BODY_TOO_LARGE' | 'INTERNAL_ERROR'
export type CalcOutcome =
  | { kind: 'ok'; result: string }
  | { kind: 'error'; code: string; message: string }
  | { kind: 'unavailable' }
```
(`code` is a `string`, not `ErrorCode`, because a server may send a code this client does not know.)

`frontend/src/calculator/tokens.ts`:
```ts
import type { CalcOutcome, Op } from '../api/types'
export type NumberToken = { kind: 'number'; text: string; frozen: boolean }
export type OperatorToken = { kind: 'operator'; op: Op }
export type Token = NumberToken | OperatorToken
export type Digit = '0' | '1' | '2' | '3' | '4' | '5' | '6' | '7' | '8' | '9'
export type Key =
  | { type: 'digit'; digit: Digit }
  | { type: 'point' }
  | { type: 'sign' }
  | { type: 'operator'; op: Op }
  | { type: 'equals' }
  | { type: 'clear' }
  | { type: 'backspace' }
export type Phase = 'editing' | 'pending' | 'result' | 'error'
export type Failure = Exclude<CalcOutcome, { kind: 'ok' }>
export type KeypadState = {
  tokens: Token[]
  phase: Phase
  result: string | null
  hint: string | null
  failure: Failure | null
  requestId: number
}
export type Action =
  | { type: 'key'; key: Key }
  | { type: 'response'; requestId: number; outcome: CalcOutcome }
export const initialState: KeypadState = {
  tokens: [], phase: 'editing', result: null, hint: null, failure: null, requestId: 0,
}
```
Add a one-line doc comment above each exported type saying what it is. Respect the project's ESLint and `verbatimModuleSyntax`/`erasableSyntaxOnly` settings if `tsconfig.app.json` sets them (use `import type`).

Rules:
- After each task, from `frontend/`: `npm run lint`, `npx tsc -b`, `npm test` and `npm run build` must pass. Then commit only that task's files with a Conventional Commit message such as `ci: add backend and frontend checks`, `chore(frontend): replace the Vite template with an empty shell`, `feat(frontend): add API and keypad types`. End each commit message with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never use `--no-verify`.

When done, reply with: the branch name of your worktree, the three commit hashes and messages, the output of the four checks, and anything in the task text you had to guess.
````
