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

## 8. Review of PR 2 (Sonnet agent, prompt #21)

````text
You are the code reviewer for a pull request in a take-home project (React + TypeScript frontend, Go backend). Review it the way a careful senior engineer would before approving. Read only: do not edit files, do not commit, do not push, do not comment on GitHub.

Repo: the current working directory. The PR is https://github.com/aoalejo/sezzle-calculator/pull/2, branch `feat/foundation`; see the diff with `git diff main...feat/foundation` (and `git log main..feat/foundation`).

What the PR should do: tasks T001–T006 in `specs/001-full-stack-calculator/tasks.md`. Check the code against those task texts and against `specs/001-full-stack-calculator/data-model.md`, `specs/001-full-stack-calculator/research.md` (R2, R9, R10), `specs/001-full-stack-calculator/contracts/http-api.md` (error catalog), `specs/001-full-stack-calculator/contracts/keypad.md` ("State"), `.specify/memory/constitution.md` and `CLAUDE.md`. The Go module declares `go 1.22`.

Look for, at minimum: behavior that differs from the tasks or contracts; bugs and edge cases in `ParseNumber` and `InRange` (bounds, zero, negative zero, the regexp); anything in the error catalog that does not match the contract; API surface the later tracks will need that is missing or awkward (they will build the decoder, the evaluator, the formatter, the router, the keypad reducer and the client on top of these types); dead or duplicated code; test gaps; CI workflow problems (versions, working directories, caching, the order of steps); TypeScript types that do not match the keypad contract; anything newer than Go 1.22.

You may run `go test ./...`, `go vet ./...` in `backend/` and `npm test`, `npm run lint`, `npx tsc -b` in `frontend/` (run `npm ci` there first if `node_modules` is missing), and throwaway programs under a temporary directory outside the repo.

Output: a verdict (approve, approve with nits, or request changes), then a numbered list of findings, most severe first, each with severity (blocker / should-fix / nit), file:line, the problem, and a concrete fix. Keep it under 500 words; no praise padding.
````

## 9–15. Wave 1 tracks (seven Haiku agents in worktrees, prompt #22)

Each brief below went to one agent; all seven ran at the same time.

### 9. api-calc (T007–T010)

````text
You implement track **api-calc** (tasks T007, T008, T009, T010) of a Go calculator backend, test first, one commit per task. Work only in your current working directory (a git worktree on its own branch). Do not push, do not open PRs, do not edit `specs/` or `docs/`, and touch only these files: `backend/internal/calc/format.go`, `format_test.go`, `eval.go`, `eval_test.go`, `eval_format_test.go`.

Read first: `specs/001-full-stack-calculator/tasks.md` (T007–T010), `specs/001-full-stack-calculator/research.md` (R2), `specs/001-full-stack-calculator/data-model.md` (Evaluation, Result), `CLAUDE.md`, and the existing package `backend/internal/calc/` (`expr.go`, `errors.go`, `number.go`: `Expr`, `Number{Value}`, `Operation{Op, A, B}` with value receivers, `Op` constants, `*Error{Kind, Op, Msg}`, kinds `DivisionByZero` and `ResultOutOfRange`, `InRange`). `go.mod` says `go 1.22`: no standard-library API newer than 1.22 (`Rat.FloatPrec` is 1.22 and allowed).

T007 + T008 — `format.go`: `func Format(x *big.Rat) (string, error)`.
- `n, exact := x.FloatPrec()`; if `exact`, return `x.FloatString(n)` (exact, any length, no trailing zeros).
- Otherwise call an unexported `roundSig(x *big.Rat, digits int) string` with 10 digits: compute the decimal exponent `e = floor(log10(|x|))` exactly from the digit counts of numerator and denominator (estimate `len(num) − len(den)`, then compare `|x|` with `10^e` and adjust by one), take `places = max(0, digits−1−e)`, return `x.FloatString(places)` with trailing zeros after the point and a trailing `.` removed. `FloatString` rounds halves away from zero and handles the carry.
- If the rounded value's magnitude is ≥ 10^100, return `&Error{Kind: ResultOutOfRange, Msg: "result out of range"}`.
- Never use `float64`.
- Tests (`format_test.go`): every row of data-model.md "Result" (`3/10`→`0.3`, `-21/2`→`-10.5`, `0`→`0`, 9999999999³ written out in full, 2^-30 → `0.000000000931322574615478515625`, 2^100 → `1267650600228229401496703205376`, `1/3`→`0.3333333333`, `2/3`→`0.6666666667`, `10/3`→`3.333333333`, `10^15/3`→`333333333333333`, `9999999999/7`→`1428571428`, `(3·10^100 − 1)/3` → `ResultOutOfRange`); plus `-2/3`→`-0.6666666667`, `1/(3·10^99)` (a tiny non-terminating value; check the output has 10 significant digits); and `roundSig` directly: `1.0000000005`→`1.000000001`, `-1.0000000005`→`-1.000000001`, `9.9999999995`→`10`. Build big values with `big.Int` arithmetic, not float literals.

T009 — `eval.go`: `func Eval(e Expr) (*big.Rat, error)`.
- Type switch on `Number` and `Operation` values. Evaluate `A` then `B`, apply `Add`, `Subtract`, `Multiply`, `Divide` with `big.Rat` (allocate new values, never mutate operands).
- Before `Quo`, if the divisor is zero return `&Error{Kind: DivisionByZero, Op: Divide, Msg: "division by zero"}`.
- After every operation, if `!InRange(result)` return `&Error{Kind: ResultOutOfRange, Op: <the op>, Msg: "result out of range"}`.
- An unknown expression type or op is a programming error: return an `error` (not a `*calc.Error`).
- Table tests (`eval_test.go`): `0.1 + 0.2 = 3/10`; `1 ÷ 3 × 3 = 1`; `1 − 1 ÷ 3 × 3 = 0`; `10 − 4 ÷ 2 = 8`; a division by zero nested on the right (`1 + 2 ÷ 0`) reports `DivisionByZero` with `Op` `divide`; an out-of-range product (10^60 × 10^60) reports `ResultOutOfRange` with `Op` `multiply`; an intermediate out of range that a later division would bring back (`(10^60 × 10^60) ÷ 10^60`) still errors. Build numbers with `ParseNumber` or `big.Rat` helpers in the test.

T010 — `eval_format_test.go`: Eval then Format for `1 + 2 × 5 = 11`, `10 − 4 ÷ 2 = 8`, `0.1 + 0.2 = 0.3`, `1 ÷ 3 = 0.3333333333`, `1 ÷ 3 × 3 = 1`, `1 − 1 ÷ 3 × 3 = 0`, `-7 × 1.5 = -10.5`, `3 × 5 = 15`. Then `go test -cover ./internal/calc/` must report ≥ 95 %.

Rules: test first (write the test, see it fail, implement). After each task, from `backend/`: `gofmt -l .` prints nothing, `go vet ./...` and `go test ./...` pass. Commit only that task's files (T007 and T008 may be one commit each or T008 amends nothing: two separate commits), Conventional Commits such as `feat(calc): format exact results`, `feat(calc): round non-terminating results to 10 digits`, `feat(calc): evaluate the four operations exactly`, `test(calc): check evaluation end to end`. End each message with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never skip git hooks. Doc comments on exported identifiers; no comments that restate code.

Reply with: your branch name, the commit hashes and messages, `go test -cover ./...` output, and anything you had to guess.
````

### 10. api-skeleton (T011–T013)

````text
You implement track **api-skeleton** (tasks T011, T012, T013) of a Go calculator backend, test first, one commit per task. Work only in your current working directory (a git worktree on its own branch). Do not push, do not open PRs, do not edit `specs/` or `docs/`, and touch only these files: `backend/internal/httpapi/middleware.go`, `middleware_test.go`, `handler.go`, `handler_test.go`, `backend/cmd/server/main.go`, `backend/cmd/server/main_test.go`.

Read first: `specs/001-full-stack-calculator/tasks.md` (T011–T013), `specs/001-full-stack-calculator/research.md` (R6), `specs/001-full-stack-calculator/contracts/http-api.md` (health, 404, 405, 500), `CLAUDE.md`, and `backend/internal/httpapi/errors.go` (use `newError`, `writeError`, `writeJSON`, the `Code…` constants and `apiError.Allow`). `go.mod` says `go 1.22`: no standard-library API newer than 1.22.

T011 — `middleware.go`: `func recoverJSON(next http.Handler) http.Handler`. On panic: if the value is `http.ErrAbortHandler`, re-panic it; otherwise `log.Printf` the panic and write `newError(CodeInternalError, "internal error")`. Tests (`middleware_test.go`): a test-only handler that panics gives a JSON 500 with code `INTERNAL_ERROR`; a handler that panics with `http.ErrAbortHandler` re-panics (assert with `recover` in the test).

T012 — `handler.go`: `func NewHandler() http.Handler`.
- Register on an `http.ServeMux` **without method patterns**: `"/api/health"` and `"/"`. Do **not** register `/api/v1/calculate` (another track adds it later).
- `/api/health`: GET and HEAD → `writeJSON(w, 200, map[string]string{"status": "ok"})`; any other method → `writeError` with `CodeMethodNotAllowed`, message `use GET or HEAD`, and `Allow: GET, HEAD`.
- `/` (catch-all): `writeError(w, newError(CodeNotFound, "no route for "+r.URL.Path))`.
- Wrap the mux in `recoverJSON`.
- Tests (`handler_test.go`, `httptest` against `NewHandler()`): GET health 200 with `{"status":"ok"}` and JSON `Content-Type`; HEAD health 200; PUT health 405 with `Allow: GET, HEAD` and JSON body; `/api`, `/api/nope`, `/foo` and `/` each give a JSON 404 (and never a redirect: check `rec.Code == 404`).

T013 — `cmd/server/main.go`: build `srv := &http.Server{Addr: ":" + envOr("PORT", "8080"), Handler: httpapi.NewHandler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}` and `log.Fatal(srv.ListenAndServe())`; remove the old `newMux` and its `GET /api/health` pattern; keep `envOr`. Update `main_test.go`: `envOr` with and without the variable set (`t.Setenv`), and health through `httpapi.NewHandler()`. Then run `go run ./cmd/server` in the background, `curl -s localhost:8080/api/health` must print `{"status":"ok"}`, and stop the server.

Rules: test first. After each task, from `backend/`: `gofmt -l .` prints nothing, `go vet ./...` and `go test ./...` pass. Commit only that task's files with Conventional Commits such as `feat(httpapi): recover panics as JSON errors`, `feat(httpapi): route health and JSON 404 without method patterns`, `feat(server): wire the handler with timeouts`. End each message with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never skip git hooks. Doc comments on exported identifiers; no comments that restate code.

Reply with: your branch name, the commit hashes and messages, `go test -cover ./...` output, the curl output, and anything you had to guess.
````

### 11. api-decoder (T014, T028)

````text
You implement track **api-decoder** (tasks T014 and T028) of a Go calculator backend: a strict JSON decoder for request bodies. Test first, one commit per task. Work only in your current working directory (a git worktree on its own branch). Do not push, do not open PRs, do not edit `specs/` or `docs/`, and touch only `backend/internal/httpapi/decode.go` and `backend/internal/httpapi/decode_test.go`.

Read first: `specs/001-full-stack-calculator/tasks.md` (T014, T028), `specs/001-full-stack-calculator/research.md` (R1, R2), `specs/001-full-stack-calculator/contracts/http-api.md` (request shape, error catalog, "Which error wins"), `specs/001-full-stack-calculator/data-model.md` (field rules), `CLAUDE.md`, `backend/internal/httpapi/errors.go` (`newError`, `fromCalc`, `Code…` constants) and `backend/internal/calc/` (`ParseNumber`, `ParseOp`, `Number{Value}`, `Operation{Op, A, B}` built as values). `go.mod` says `go 1.22`: no standard-library API newer than 1.22.

Request: `{"expression": E}`; `E` is a JSON number or `{"op": "...", "a": E, "b": E}`.

T014 — `decode.go`:
- `const maxBodyBytes = 16 << 10` and `const maxDepth = 64`, and `const example = `{"expression": {"op": "add", "a": 1, "b": 2}}``.
- `func readBody(w http.ResponseWriter, r *http.Request) ([]byte, *apiError)`: `io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))`; a `*http.MaxBytesError` (check with `errors.As`) → `newError(CodeBodyTooLarge, "the body must be at most 16384 bytes")`; any other read error or an empty body → `CodeInvalidJSON`.
- `func decodeExpression(body []byte) (calc.Expr, *apiError)`:
  1. `json.Valid(body)` false → `newError(CodeInvalidJSON, "the body is not valid JSON")` (this also covers trailing data and truncated bodies).
  2. Walk the tokens with `dec := json.NewDecoder(bytes.NewReader(body)); dec.UseNumber()` and a recursive function. The top level must be an object (`json.Delim('{')`) whose only field is `expression` (else `CodeInvalidExpression`, message mentioning the example). An expression is either a `json.Number` → `calc.ParseNumber(string(n))`, mapping its error with `fromCalc` (gives `INVALID_NUMBER` or `NUMBER_OUT_OF_RANGE`) and building `calc.Number{Value: x}`; or an object with exactly the fields `op`, `a`, `b` → `calc.Operation{Op, A, B}`. In T014 handle: unknown fields → `CodeInvalidExpression` `unknown field "x"`; missing `op`, `a` or `b` → `CodeInvalidExpression` (`missing field "b"`); `op` that `calc.ParseOp` rejects → `newError(CodeUnknownOperation, "unknown operation \"mod\"; use add, subtract, multiply or divide")`; an operand that is a string → `CodeInvalidExpression` with message `a must be a number or an operation, for example ` + example (use the field name `a` or `b`). Process fields in document order; the first problem found wins.
- Table tests (`decode_test.go`): a lone number `{"expression": 5}`; `1 + 2 × 5` as a tree (check the structure); `{}`; missing `b`; `"op": "mod"`; `"a": "2"` (check the exact message in `contracts/http-api.md` example 6); broken JSON; and `readBody` with an empty body and with a 17 KB body (use `httptest.NewRequest` and `httptest.NewRecorder`).

T028 — finish strictness in `decode.go`:
- Duplicate fields in any object → `CodeInvalidExpression` (`duplicate field "a"`); wrong case (`"OP"`, `"Expression"`) is an unknown field; `null`, `true`/`false` and arrays as operands → `CodeInvalidExpression`; a top-level array, number, string or `null` → `CodeInvalidExpression`; `op` that is not a string (`"op": 5`) → `CodeInvalidExpression` (`op must be a string`); an exponent number (`1e5`) → `INVALID_NUMBER` via `fromCalc`; an out-of-range operand → `NUMBER_OUT_OF_RANGE`.
- Depth: a number has depth 0; the `expression` wrapper does not count; an operation nested at level k (the top operation is level 1) is rejected with `newError(CodeExpressionTooDeep, "the expression is nested deeper than 64 levels")` when k > 64, checked before descending further.
- One table row per case, plus: 64 nested operations accepted and 65 rejected (build the JSON with a loop); "first problem in document order wins" (an unknown op before a bad number → `UNKNOWN_OPERATION`; a bad number before an unknown op → `INVALID_NUMBER`); trailing data after the object → `INVALID_JSON`.
- `go test -cover ./internal/httpapi/` must cover `decode.go` ≥ 90 % (check with `go test -coverprofile` and `go tool cover -func`).

Rules: test first. After each task, from `backend/`: `gofmt -l .` prints nothing, `go vet ./...` and `go test ./...` pass. Commit only your two files with Conventional Commits such as `feat(httpapi): read and decode request bodies`, `feat(httpapi): reject duplicates, nulls and deep expressions`. End each message with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never skip git hooks. No comments that restate code.

Reply with: your branch name, the commit hashes and messages, the coverage of `decode.go`, and anything you had to guess.
````

### 12. ui-client (T016, T017)

````text
You implement track **ui-client** (tasks T016 and T017) of a React + TypeScript calculator frontend: the request serializer and the API client. Test first, one commit per task. Work only in your current working directory (a git worktree on its own branch). Do not push, do not open PRs, do not edit `specs/` or `docs/`, and touch only `frontend/src/api/serialize.ts`, `serialize.test.ts`, `calculate.ts`, `calculate.test.ts`.

Read first: `specs/001-full-stack-calculator/tasks.md` (T016, T017), `specs/001-full-stack-calculator/research.md` (R5, R7), `specs/001-full-stack-calculator/contracts/http-api.md`, `CLAUDE.md`, and `frontend/src/api/types.ts` (`Expression`, `CalcOutcome`). In `frontend/`, run `npm ci` first if `node_modules` is missing. Tests use Vitest (`vi.fn`, `vi.useFakeTimers`).

T016 — `serialize.ts`: `export function serialize(e: Expression): string`. Build the JSON text by hand: `{"expression":` + node + `}`, where an operation is `{"op":"<op>","a":<a>,"b":<b>}` and a number is its `digits` with a trailing `.` removed, checked against `/^-?(0|[1-9]\d*)(\.\d+)?$/` (throw an `Error` if it does not match: that is a bug upstream, not user input). Never pass a JavaScript `number` to `JSON.stringify`. Tests: a lone number; `1 + 2 × 5` (compare the exact string); `5.` → `5`; `-0.` → `-0`; a 30-digit number kept digit for digit; a negative number; an invalid digits string throws; every output parses with `JSON.parse`.

T017 — `calculate.ts`: `export const TIMEOUT_MS = 5000` and `export async function calculate(e: Expression, signal?: AbortSignal): Promise<CalcOutcome>`.
- One internal `AbortController`; abort it after `TIMEOUT_MS` (`setTimeout`, cleared when done) and when the caller's `signal` aborts (add an `abort` listener; if it is already aborted, abort at once). Do not use `AbortSignal.any` or `AbortSignal.timeout`.
- `fetch('/api/v1/calculate', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: serialize(e), signal })`.
- Contract check: status 200 and a JSON body whose `result` is a string matching `/^-?(0|[1-9]\d*)(\.\d*[1-9])?$/` → `{ kind: 'ok', result }`; status ≥ 400 and a JSON body `{ error: { code: string, message: string } }` → `{ kind: 'error', code, message }`; anything else (network error, abort, timeout, non-JSON body, empty body, wrong shapes, a malformed `result`) → `{ kind: 'unavailable' }`. Never throw.
- Tests with `vi.stubGlobal('fetch', ...)` returning `new Response(...)`: 200 ok; 200 with `"result":"1e5"` → unavailable; 422 error; 400 error; JSON 500 `INTERNAL_ERROR` → error; empty 500 → unavailable; HTML 502 → unavailable; fetch rejecting (network error) → unavailable; a fetch that never resolves until aborted → unavailable after `TIMEOUT_MS` with fake timers; caller abort → unavailable; check the request method, URL, header and body.

Rules: test first. After each task, from `frontend/`: `npm run lint`, `npx tsc -b`, `npm test` pass. Commit only that task's files with Conventional Commits such as `feat(api): serialize expressions without JavaScript numbers`, `feat(api): call the calculate endpoint with a timeout`. End each message with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never skip git hooks. One-line doc comments on exports; no comments that restate code.

Reply with: your branch name, the commit hashes and messages, `npm test` output, and anything you had to guess.
````

### 13. ui-keypad (T018, T019)

````text
You implement track **ui-keypad** (tasks T018 and T019) of a React + TypeScript calculator: the pure keypad reducer. Test first, one commit per task. Work only in your current working directory (a git worktree on its own branch). Do not push, do not open PRs, do not edit `specs/` or `docs/`, and touch only `frontend/src/calculator/keypad.ts` and `frontend/src/calculator/keypad.test.ts`.

Read first, carefully: `specs/001-full-stack-calculator/contracts/keypad.md` (State and the Transitions table: every row is a test case), `specs/001-full-stack-calculator/tasks.md` (T018, T019), `CLAUDE.md`, and `frontend/src/calculator/tokens.ts` (`Token`, `Key`, `KeypadState` with `tokens`, `phase`, `result`, `hint`, `failure`, `requestId`; `Action`; `initialState`). In `frontend/`, run `npm ci` first if `node_modules` is missing.

Write `export function reduce(state: KeypadState, action: Action): KeypadState` (pure, never mutates its input) plus exported constants `MAX_DIGITS = 10`, `MAX_OPERATORS = 32`, `HINT_INCOMPLETE = 'Complete the expression'`, `HINT_TOO_LONG = 'Expression too long'`. Number tokens hold their text (`"12.5"`, `"-3"`, a lone `"-"` while a negative number is being started); "digits" counts every digit except a lone leading `0` before the point. A hint clears on the next accepted key.

T018 — every `editing` row of the table for digits, point, sign, the four operators (including `subtract` starting a negative number when no number is open, "any operator after a lone `-` is ignored", replacement of an operator other than subtract, the 32-operator cap with `HINT_TOO_LONG`), backspace (one character of an open number, dropping the token when nothing is left; a whole frozen number or operator), and clear (`{ ...initialState, requestId: state.requestId + 1 }`).

T019 — the rest: `equals` (no tokens → ignore; last is an operator or a lone `-` → `hint: HINT_INCOMPLETE`; otherwise `phase: 'pending'`, `requestId + 1`, hint cleared); `pending` ignores every key but clear; a `response` action applies only when `action.requestId === state.requestId` and the phase is `pending`: an `ok` outcome → `phase: 'result'`, `result` set, `failure: null`; an error or unavailable outcome → `phase: 'error'`, `failure: outcome`, tokens kept; a non-matching `requestId` leaves the state unchanged. In `result`: digit or point start a new expression with that key; an operator (subtract included, not a negative sign) → tokens `[{kind:'number', text: result, frozen: true}, operator]`, phase `editing`; sign → tokens `[frozen negated result]`, phase `editing`; backspace and equals ignored. In `error`: any key but clear clears `failure`, sets phase `editing`, then applies the key to the kept tokens with the editing rules.

Tests (`keypad.test.ts`): a table with one row per transition row of the contract (build the start state, apply the action, compare the result), plus sequences: `1 + 2 × 5 =`; `3 × − 2`; `− 5 × 2`; `0.0000000001` then an 11th digit ignored; 33 operators; `=`, `C`, a new expression, `=`, then a response for the first `requestId` ignored and one for the second applied; result `3` then `× 5`; result `3` then `±`. Also check that `reduce` does not mutate the input state.

Rules: test first. After each task, from `frontend/`: `npm run lint`, `npx tsc -b`, `npm test` pass. Commit only your two files with Conventional Commits such as `feat(keypad): handle editing keys`, `feat(keypad): handle equals, responses and results`. End each message with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never skip git hooks. Keep helpers small and named; no comments that restate code.

Reply with: your branch name, the commit hashes and messages, `npm test` output, and any table row you found ambiguous and how you read it.
````

### 14. ui-expression (T020, T031)

````text
You implement track **ui-expression** (tasks T020 and T031) of a React + TypeScript calculator: the tree builder and the user messages. Test first, one commit per task. Work only in your current working directory (a git worktree on its own branch). Do not push, do not open PRs, do not edit `specs/` or `docs/`, and touch only `frontend/src/calculator/toExpression.ts`, `toExpression.test.ts`, `messages.ts`, `messages.test.ts`.

Read first: `specs/001-full-stack-calculator/contracts/keypad.md` ("From tokens to an expression" and "Messages"), `specs/001-full-stack-calculator/tasks.md` (T020, T031), `CLAUDE.md`, `frontend/src/api/types.ts` (`Expression`, `ErrorCode`, `CalcOutcome`) and `frontend/src/calculator/tokens.ts` (`Token`, `Failure`). In `frontend/`, run `npm ci` first if `node_modules` is missing.

T020 — `toExpression.ts`: `export function toExpression(tokens: Token[]): Expression`, by precedence climbing: level 1 `add`/`subtract`, level 2 `multiply`/`divide`, both grouping from the left. Numbers become `{ kind: 'number', digits: token.text }` (keep the text as is, including a trailing `.`; the serializer handles it). The input must alternate number, operator, number… and end with a number that is not a lone `-`; otherwise throw an `Error` (it is a bug in the caller). Table tests (`toExpression.test.ts`): `1 + 2 × 5` → `add(1, multiply(2, 5))`; `10 − 4 − 2` → `subtract(subtract(10, 4), 2)`; `8 ÷ 2 ÷ 2`; `2 × 3 + 4 × 5`; `3 × -2` (negative number token); a lone number; a frozen result token; and the invalid inputs that throw (empty, ends with an operator, a lone `-`, two numbers in a row).

T031 — `messages.ts`: `export function messageFor(failure: Failure): string` with exactly the texts of the "Messages" table in `keypad.md` for the P1–P2 codes (`DIVISION_BY_ZERO` → `Cannot divide by zero`, …, `INTERNAL_ERROR` → `Server error. Try again.`), `Something went wrong. Try again.` for any other code, and `Service unavailable. Try again.` for `{ kind: 'unavailable' }`. Keep the table as a `Record<ErrorCode, string>` so the compiler checks every code is present. Table tests (`messages.test.ts`): one row per code, an unknown code, and unavailable.

Rules: test first. After each task, from `frontend/`: `npm run lint`, `npx tsc -b`, `npm test` pass. Commit only that task's files with Conventional Commits such as `feat(calculator): build expression trees with precedence`, `feat(calculator): map failures to user messages`. End each message with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never skip git hooks. One-line doc comments on exports; no comments that restate code.

Reply with: your branch name, the commit hashes and messages, `npm test` output, and anything you had to guess.
````

### 15. ui-shell (T021, T022)

````text
You implement track **ui-shell** (tasks T021 and T022) of a React + TypeScript calculator: two presentational components. Test first, one commit per task. Work only in your current working directory (a git worktree on its own branch). Do not push, do not open PRs, do not edit `specs/` or `docs/`, and touch only `frontend/src/components/Display.tsx`, `Display.test.tsx`, `Keypad.tsx`, `Keypad.test.tsx`.

Read first: `specs/001-full-stack-calculator/contracts/keypad.md` ("Keys", focus rules), `specs/001-full-stack-calculator/tasks.md` (T021, T022), `CLAUDE.md`, and `frontend/src/calculator/tokens.ts` (`Token`, `Key`, `Digit`). In `frontend/`, run `npm ci` first if `node_modules` is missing. Tests use Vitest + Testing Library (`@testing-library/react`, `@testing-library/user-event`; `jest-dom` matchers are set up in `src/test/setup.ts`). No CSS files in this track: use these class names, styles come later.

T021 — `Display.tsx`: `export function Display(props: { tokens: Token[]; result: string | null; message: string | null; pending: boolean })`.
- A `<div className="display">` with two lines: `<div className="display-expression">` showing the tokens joined by spaces (operators as `+ − × ÷`, numbers as their text), and `<div className="display-result" role="status" aria-live="polite">` showing `Calculating…` when `pending`, else `message` when set, else `result` when set, else nothing.
- Tests (`Display.test.tsx`): an expression with every operator symbol; a result; a message wins over a result; pending shows `Calculating…`; the result line has `role="status"`.

T022 — `Keypad.tsx`: `export function Keypad(props: { onKey: (key: Key) => void; pending: boolean })`.
- A `<div className="keypad">` grid of `<button type="button">` in this order: `C`, `⌫`, `±`, `÷` / `7`, `8`, `9`, `×` / `4`, `5`, `6`, `−` / `1`, `2`, `3`, `+` / `0`, `.`, `=`. Each button's visible text is that symbol and its `aria-label` is the name from `keypad.md` ("clear", "backspace", "toggle sign", "divide", "seven", …, "zero", "decimal point", "equals", "multiply", "subtract", "add").
- Clicking calls `onKey` with the matching `Key` (`{type:'digit', digit:'7'}`, `{type:'operator', op:'divide'}`, `{type:'clear'}`, …).
- Every button but `C` has `disabled={pending}`.
- `onMouseDown={(e) => e.preventDefault()}` on every button, so a mouse click does not move focus to the key.
- Tests (`Keypad.test.tsx`): every button found by its accessible name; clicking each calls `onKey` with the right key (a table); with `pending`, every button but "clear" is disabled and "clear" still calls `onKey`; a `mouseDown` event on a key is default-prevented (`fireEvent.mouseDown` returns `false`).

Rules: test first. After each task, from `frontend/`: `npm run lint`, `npx tsc -b`, `npm test` pass. Commit only that task's files with Conventional Commits such as `feat(ui): render the two-line display`, `feat(ui): render the keypad buttons`. End each message with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never skip git hooks. Function components only; no comments that restate code.

Reply with: your branch name, the commit hashes and messages, `npm test` output, and anything you had to guess.
````

## 16–22. Reviews of the wave 1 PRs (seven Sonnet agents, prompt #22)

All seven ran at the same time; each was read only and worked in a temporary worktree.

### 16. PR 4, api-calc

````text
You are the code reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/4 (branch `feat/api-calc`) of a take-home calculator (Go backend). Read only: do not edit files, commit, push or comment on GitHub. Repo: the current working directory; see the change with `git diff main...origin/feat/api-calc` (run `git fetch -q origin` first).

The PR implements tasks T007–T010 in `specs/001-full-stack-calculator/tasks.md`: `calc.Format` (exact for terminating decimals, otherwise 10 significant digits without invented zeros, halves away from zero, out of range at 10^100) and `calc.Eval` (exact `+ − × ÷` with `big.Rat`, divisor checked before `Quo`, range checked after every step). Check it against those tasks, `research.md` R2, `data-model.md` (Evaluation, Result), `docs/adr/0001-exact-rational-arithmetic.md`, the constitution and `CLAUDE.md`. Go module: `go 1.22`.

Look hard for: wrong rounding or exponent (try values like 0.00099999999995, 99999999995, 9.9999999995e-50, negative values, values just under 10^100 and just over 10^-100, exact values with many digits); mutation of shared `*big.Rat` values (aliasing between operands, results and `Number.Value`); missing range checks; error kinds/ops; test gaps; dead code; anything newer than Go 1.22. You may check behavior with `go test` in `backend/` (after `git switch --detach origin/feat/api-calc` in a temporary worktree: `git worktree add /tmp/<unique-dir> origin/feat/api-calc`, then remove it with `git worktree remove` when done) and with throwaway programs outside the repo.

Output: a verdict (approve, approve with nits, request changes), then numbered findings, most severe first, each with severity (blocker / should-fix / nit), file:line, the problem, a concrete failing input if any, and the fix. Under 450 words; no praise padding.
````

### 17. PR 5, api-skeleton

````text
You are the code reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/5 (branch `feat/api-skeleton`) of a take-home calculator (Go backend). Read only: do not edit files, commit, push or comment on GitHub. Repo: the current working directory; see the change with `git diff main...origin/feat/api-skeleton` (run `git fetch -q origin` first).

The PR implements tasks T011–T013 in `specs/001-full-stack-calculator/tasks.md`: a recover middleware (JSON 500, re-panic `http.ErrAbortHandler`), `NewHandler` with routes registered without method patterns (`/api/health` GET/HEAD else JSON 405 with `Allow`; `/` JSON 404 for every other path, no redirects; `/api/v1/calculate` is intentionally not registered yet), and `cmd/server` with server timeouts. Check it against those tasks, `research.md` R6, `contracts/http-api.md`, the constitution and `CLAUDE.md`. Go module: `go 1.22`.

Look hard for: any path that still answers plain text or redirects; HEAD handling; `Allow` header values; whether the recover middleware can write after headers were sent; logging of panics; how T015 will add `/api/v1/calculate` to this handler cleanly; server timeouts and graceful behavior; test gaps (is `main` testable?); dead code; anything newer than Go 1.22. You may check behavior in a temporary worktree (`git worktree add /tmp/<unique-dir> origin/feat/api-skeleton`, remove it when done) with `go test ./...` and `httptest`.

Output: a verdict (approve, approve with nits, request changes), then numbered findings, most severe first, each with severity (blocker / should-fix / nit), file:line, the problem, and the fix. Under 400 words; no praise padding.
````

### 18. PR 6, api-decoder

````text
You are the code reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/6 (branch `feat/api-decoder`) of a take-home calculator (Go backend). Read only: do not edit files, commit, push or comment on GitHub. Repo: the current working directory; see the change with `git diff main...origin/feat/api-decoder` (run `git fetch -q origin` first).

The PR implements tasks T014 and T028 in `specs/001-full-stack-calculator/tasks.md`: `readBody` (16 384-byte limit → 413, empty → INVALID_JSON) and `decodeExpression` (`json.Valid`, then a strict token walk: only `expression` at the top; operations with exactly `op`, `a`, `b`; exact-case keys; no duplicates; no `null`/booleans/arrays/strings as operands; known `op`; numbers through `calc.ParseNumber`; depth ≤ 64 with the wrapper not counted; first problem in document order wins; shape messages include an example). Check it against those tasks, `research.md` R1, `contracts/http-api.md` (catalog, "Which error wins", example 6), `data-model.md` field rules, the constitution and `CLAUDE.md`. Go module: `go 1.22`.

Try to break it: duplicate keys at different depths, keys in other orders (`b`, `a`, `op`), `op` after a bad operand, unicode-escaped keys (`"op"`), whitespace, a 16 384-byte body exactly, deep nesting at 64/65, very wide bodies, numbers like `-0`, `1E5`, `1.0e2`, huge digit strings; any panic. Also judge the dead `Token()` error branches the PR description mentions (keep or remove?), message wording, and test gaps. Check behavior in a temporary worktree (`git worktree add /tmp/<unique-dir> origin/feat/api-decoder`, remove it when done) with `go test ./...` and throwaway tests.

Output: a verdict (approve, approve with nits, request changes), then numbered findings, most severe first, each with severity (blocker / should-fix / nit), file:line, the problem, a failing input if any, and the fix. Under 450 words; no praise padding.
````

### 19. PR 7, ui-client

````text
You are the code reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/7 (branch `feat/ui-client`) of a take-home calculator (React + TypeScript frontend). Read only: do not edit files, commit, push or comment on GitHub. Repo: the current working directory; see the change with `git diff main...origin/feat/ui-client` (run `git fetch -q origin` first).

The PR implements tasks T016 and T017 in `specs/001-full-stack-calculator/tasks.md`: `serialize` (request JSON written by hand, numbers as raw digits) and `calculate` (POST with a 5 s timeout and the caller's abort signal on one `AbortController`; 200 with a well-formed `result` → ok, 4xx/5xx with the error envelope → error, everything else → unavailable; never throws). Check it against those tasks, `research.md` R5 and R7, `contracts/http-api.md`, `contracts/keypad.md`, the constitution and `CLAUDE.md`.

Look hard for: timer or listener leaks (abort listener removed? timeout cleared on every path?), races between timeout and caller abort, behavior when the caller's signal is already aborted, response bodies read twice, JSON parse failures, the result regex against what the Go formatter can produce (plain decimals without trailing zeros, possibly long, negative), the choice that a `serialize` bug becomes "unavailable" (keep or let it throw?), test gaps, and test flakiness with fake timers. You may run `npm ci`, `npm test`, `npm run lint`, `npx tsc -b` in a temporary worktree (`git worktree add /tmp/<unique-dir> origin/feat/ui-client`, then `cd` there; remove the worktree when done).

Output: a verdict (approve, approve with nits, request changes), then numbered findings, most severe first, each with severity (blocker / should-fix / nit), file:line, the problem, and the fix. Under 400 words; no praise padding.
````

### 20. PR 8, ui-expression

````text
You are the code reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/8 (branch `feat/ui-expression`) of a take-home calculator (React + TypeScript frontend). Read only: do not edit files, commit, push or comment on GitHub. Repo: the current working directory; see the change with `git diff main...origin/feat/ui-expression` (run `git fetch -q origin` first).

The PR implements tasks T020 and T031 in `specs/001-full-stack-calculator/tasks.md`: `toExpression` (precedence climbing over keypad tokens: `× ÷` before `+ −`, both grouping from the left; negative numbers are single tokens; invalid token lists throw) and `messageFor` (user text for every error code, a generic text for unknown codes, "Service unavailable. Try again." for unavailable). Check it against those tasks, `contracts/keypad.md` ("From tokens to an expression", "Messages"), the constitution and `CLAUDE.md`.

Look hard for: wrong grouping (`10 − 4 − 2`, `8 ÷ 2 ÷ 2`, `2 × 3 + 4 × 5 − 6 ÷ 2`), stack depth or performance with 32 operators, handling of frozen results and trailing points, message texts that differ from the contract table, the `hasOwnProperty` lookup, test gaps, and whether the code is easy for the integration track to use. You may run `npm ci`, `npm test`, `npm run lint`, `npx tsc -b` in a temporary worktree (`git worktree add /tmp/<unique-dir> origin/feat/ui-expression`, then `cd` there; remove the worktree when done).

Output: a verdict (approve, approve with nits, request changes), then numbered findings, most severe first, each with severity (blocker / should-fix / nit), file:line, the problem, and the fix. Under 350 words; no praise padding.
````

### 21. PR 3, ui-shell

````text
You are the code reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/3 (branch `feat/ui-shell`) of a take-home calculator (React + TypeScript frontend). Read only: do not edit files, commit, push or comment on GitHub. Repo: the current working directory; see the change with `git diff main...origin/feat/ui-shell` (run `git fetch -q origin` first).

The PR implements tasks T021 and T022 in `specs/001-full-stack-calculator/tasks.md`: `Display` (expression line and a `role="status"` `aria-live="polite"` result line showing "Calculating…", a message or the result) and `Keypad` (19 buttons with accessible names, every key but `C` disabled while pending, `mousedown` default prevented so clicks do not move focus), plus Testing Library cleanup moved into `src/test/setup.ts`. Check it against those tasks, `contracts/keypad.md` ("Keys", focus rules), spec FR-012 and FR-015 (accessibility, 375 px), the constitution and `CLAUDE.md`.

Look hard for: accessibility (labels vs visible text, `role="status"` with `aria-live`, disabled buttons and focus, keyboard activation), whether preventing `mousedown` breaks anything on touch devices, the grid order, key-to-`Key` mapping, test quality (queries by role/name, user-event), and anything that will make the integration track awkward. You may run `npm ci`, `npm test`, `npm run lint`, `npx tsc -b` in a temporary worktree (`git worktree add /tmp/<unique-dir> origin/feat/ui-shell`, then `cd` there; remove the worktree when done).

Output: a verdict (approve, approve with nits, request changes), then numbered findings, most severe first, each with severity (blocker / should-fix / nit), file:line, the problem, and the fix. Under 350 words; no praise padding.
````

### 22. PR 9, ui-keypad

````text
You are the code reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/9 (branch `feat/ui-keypad`) of a take-home calculator (React + TypeScript frontend). Read only: do not edit files, commit, push or comment on GitHub. Repo: the current working directory; see the change with `git diff main...origin/feat/ui-keypad` (run `git fetch -q origin` first).

The PR implements tasks T018 and T019 in `specs/001-full-stack-calculator/tasks.md`: the pure keypad reducer `reduce(state, action)` that must follow every row of the transitions table in `specs/001-full-stack-calculator/contracts/keypad.md` (State, Transitions). The PR description lists six interpretations the implementer made; judge each against the contract and the user's point of view. Also check `frontend/src/calculator/tokens.ts`, the constitution and `CLAUDE.md`.

Look hard for: any table row implemented differently from the contract; the digit-count rule (a lone leading `0` before the point does not count); the lone `-` rows; backspace on `-5`, `0.`, `-0.` and frozen numbers; `±` on frozen and lone `-`; the 32-operator cap; `requestId` handling (late responses, `C` during pending, response while not pending); result and error phases; immutability; readability and size of the reducer (it will be maintained by others); and test quality (one test per row, sequences, no over-mocking). You may run `npm ci`, `npm test`, `npm run lint`, `npx tsc -b` in a temporary worktree (`git worktree add /tmp/<unique-dir> origin/feat/ui-keypad`, then `cd` there; remove the worktree when done).

Output: a verdict (approve, approve with nits, request changes), then numbered findings, most severe first, each with severity (blocker / should-fix / nit), file:line, the problem, a key sequence that shows it if any, and the fix. Under 450 words; no praise padding.
````

## 23–27. Review fixes (five Haiku agents in worktrees, prompt #22)

### 23. PR 3, ui-shell

````text
Apply review fixes to PR #3 (branch `feat/ui-shell`) of a React + TypeScript calculator. First run `git fetch -q origin && git checkout -B fix-ui-shell origin/feat/ui-shell` in your worktree, then `cd frontend && npm ci`. Touch only `frontend/src/components/Display.tsx`, `Display.test.tsx`, `Keypad.tsx`, `Keypad.test.tsx`. Do not push or open PRs; do not edit `specs/` or `docs/`.

Fixes (from the code review):
1. `Display.test.tsx`: stop querying CSS classes with `container.querySelector`. Give the expression line `role="group"` and `aria-label="expression"` in `Display.tsx`, query it with `getByRole('group', { name: 'expression' })`, and assert the result line with `getByRole('status')`. Remove `toHaveClass` assertions.
2. `Keypad.tsx`: keep focus when a key is pressed with the keyboard and the keypad goes pending. Replace `disabled={pending}` with `aria-disabled={pending ? 'true' : undefined}` on every key but `C`, and ignore clicks on those keys while pending (do not call `onKey`). Keep `C` active. Wrap the grid in `role="group"` with `aria-label="keypad"`.
3. `Keypad.test.tsx`: update the pending test (every key but "clear" has `aria-disabled="true"`, clicking them does not call `onKey`, "clear" still calls it), add a test that the group "keypad" exists, and keep queries by role and name.

After the changes, from `frontend/`: `npm run lint`, `npx tsc -b`, `npm test` must pass. Commit with message `fix(ui): query by role and keep focus while pending` ending with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never skip git hooks. Reply with the commit hash, your branch name (`fix-ui-shell`) and the test output.
````

### 24. PR 4, api-calc

````text
Apply review fixes to PR #4 (branch `feat/api-calc`) of a Go calculator backend. First run `git fetch -q origin && git checkout -B fix-api-calc origin/feat/api-calc` in your worktree. Touch only `backend/internal/calc/format.go`, `format_test.go`, `eval.go`, `eval_test.go`. Do not push or open PRs; do not edit `specs/` or `docs/`. `go.mod` says `go 1.22`.

Fixes (from the code review; the code is correct, these are docs and test gaps):
1. `eval.go`: add to the `Eval` doc comment that the result may be the same pointer as a `Number`'s `Value` and must not be mutated. Add a test that `Eval(Operation{Add, x, x})` leaves `x` unchanged.
2. `format.go`: document on `Format` that it expects a value already in range (`Eval` guarantees it); the only range check it does is on a rounded result reaching 10^100. Add a one-line comment on `decimalExponent` explaining why one correction is enough (the true exponent is e or e−1).
3. `format_test.go`: add rows for the trailing-zero trim in `roundSig` (for example 3000000000001/3000000000000 → `1`), a negative carry (`roundSig(-9.9999999995)` → `-10`), a negative non-terminating value that rounds to −10^100 (→ `ResultOutOfRange`), a non-terminating value near 10^-100 (for example 4/(3·10^100) → 10 significant digits), a non-terminating value at the 10-digit boundary where places become 0 (99999999995 + 1/3 → `99999999995`), and a check that `Format` does not mutate its input.
4. `eval_test.go`: add a test that when both operands fail, the left operand's error wins.

After the changes, from `backend/`: `gofmt -l .` prints nothing, `go vet ./...` and `go test -cover ./...` pass with `internal/calc` at 100 %. Commit with message `test(calc): cover rounding edges and document aliasing` ending with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never skip git hooks. Reply with the commit hash, your branch name (`fix-api-calc`) and the test output.
````

### 25. PR 6, api-decoder

````text
Apply review nits to PR #6 (branch `feat/api-decoder`) of a Go calculator backend. First run `git fetch -q origin && git checkout -B fix-api-decoder origin/feat/api-decoder` in your worktree. Touch only `backend/internal/httpapi/decode.go` and `decode_test.go`. Do not push or open PRs; do not edit `specs/` or `docs/`. `go.mod` says `go 1.22`.

Fixes (from the code review):
1. `decode.go`: keep one error path in the walker's token reader but add a one-line comment that it is unreachable after `json.Valid` and only keeps the walk panic-free; remove the other duplicated `Token()` error checks if they are only reachable through that same path (keep the code compiling and behaving the same). Add a short comment on the `tok.(string)` key assertion (object keys are always strings in valid JSON).
2. `decode.go`: quote the field name in the operand message, `"a" must be a number or an operation, for example ...`, to match `missing field "a"`; update the tests. The contract example will be updated separately.
3. `decode_test.go`: add rows for a 16 385-byte body (→ 413) and a body of exactly 16 384 bytes (read fine), a duplicate key nested inside `a`, key order `b`, `a`, `op`, a depth of 65 reached through `a` and through a mixed `a`/`b` path, a missing `b` in an inner operation reported before a later top-level unknown field, and a whitespace-only body (→ `INVALID_JSON`). Remove `TestDecodeExpressionDepthCountsNumbersAsZero` if the valid table already covers a lone number.

After the changes, from `backend/`: `gofmt -l .` prints nothing, `go vet ./...` and `go test ./...` pass, and `decode.go` coverage stays ≥ 90 %. Commit with message `test(httpapi): cover decoder edges and quote field names` ending with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never skip git hooks. Reply with the commit hash, your branch name (`fix-api-decoder`), the coverage of `decode.go` and the exact new message text.
````

### 26. PR 7, ui-client

````text
Apply review fixes to PR #7 (branch `feat/ui-client`) of a React + TypeScript calculator. First run `git fetch -q origin && git checkout -B fix-ui-client origin/feat/ui-client` in your worktree, then `cd frontend && npm ci`. Touch only `frontend/src/api/calculate.ts`, `calculate.test.ts`, `serialize.test.ts`. Do not push or open PRs; do not edit `specs/` or `docs/`.

Fixes (from the code review):
1. `calculate.ts`: if the caller's `signal` is already aborted, return `{ kind: 'unavailable' }` at once without arming the timer or calling `fetch`. Keep `serialize(e)` inside the `try` (so `calculate` never throws) and add a one-line comment saying a serializer failure is reported as unavailable on purpose.
2. `calculate.test.ts`: add cases for a 200 and a 422 whose body is not valid JSON (→ unavailable), a 204 and a 302 (→ unavailable), an already-aborted signal (→ unavailable and `fetch` not called), an `Expression` with invalid digits (→ unavailable, pinning the choice above), and `vi.getTimerCount() === 0` after a timeout, a caller abort and a network error.
3. `serialize.test.ts`: add `'-'` and `'-.'` to the inputs that throw.

After the changes, from `frontend/`: `npm run lint`, `npx tsc -b`, `npm test` must pass. Commit with message `test(api): cover non-JSON bodies, early aborts and timer cleanup` ending with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never skip git hooks. Reply with the commit hash, your branch name (`fix-ui-client`) and the test output.
````

### 27. PR 9, ui-keypad

````text
Apply review fixes to PR #9 (branch `feat/ui-keypad`) of a React + TypeScript calculator. First run `git fetch -q origin && git checkout -B fix-ui-keypad origin/feat/ui-keypad` in your worktree, then `cd frontend && npm ci`. Touch only `frontend/src/calculator/keypad.ts` and `keypad.test.ts`. Do not push or open PRs; do not edit `specs/` or `docs/`. The contract is `specs/001-full-stack-calculator/contracts/keypad.md`.

Fixes (from the code review):
1. `±` must follow the contract row "last is a number with at least one digit": gate it on the existing digit-count helper (`countDigits(text) > 0`, where a lone leading `0` before the point does not count), so `±` on `0.` and `-0.` (and on a lone `-`) is ignored. Flip the existing test that expected `0.` → `-0.` and add rows for `0.` and `-0.` being ignored. A frozen result `0` still has one digit, so `±` on it still works (add a test documenting that it gives a frozen `-0`).
2. Remove the unreachable `if (result === null) return state` guard in the result-phase handler (phase `result` always carries a result); keep TypeScript happy with a non-null assertion or by narrowing, without adding a new runtime branch.
3. Test gaps: in `pending`, add rows for operator, point and sign being ignored; add a row for a matching `response` arriving while in the `result` phase (ignored); add rows for backspace on `-0.` (→ `-0`) and on `-0` (→ `-`).

After the changes, from `frontend/`: `npm run lint`, `npx tsc -b`, `npm test` must pass. Commit with message `fix(keypad): ignore sign on numbers without digits` ending with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never skip git hooks. Reply with the commit hash, your branch name (`fix-ui-keypad`) and the test output.
````

## 28–29. Wave 2 tracks (two Haiku agents in worktrees, prompt #23)

### 28. api-calculate (T015, T029, T030)

````text
You implement track **api-calculate** (tasks T015, T029, T030) of a Go calculator backend: the `POST /api/v1/calculate` endpoint and the error-catalog tests. Test first, one commit per task. First run `git fetch -q origin && git checkout -B feat-api-calculate origin/main` in your worktree. Touch only `backend/internal/httpapi/handler.go`, `handler_test.go` and a new `catalog_test.go`. Do not push or open PRs; do not edit `specs/` or `docs/`. `go.mod` says `go 1.22`.

Read first: `specs/001-full-stack-calculator/tasks.md` (T015, T029, T030), `specs/001-full-stack-calculator/contracts/http-api.md` (the whole file: request, success, error catalog, "Which error wins", the curl examples and their expected-output table), `CLAUDE.md`, and the existing code: `backend/internal/httpapi/handler.go` (`NewHandler` switches on the exact path; add one `case`), `decode.go` (`readBody`, `decodeExpression`), `errors.go` (`newError`, `fromCalc`, `writeError`, `writeJSON`, `apiError.Allow`), `backend/internal/calc/` (`Eval`, `Format`).

T015 — in `handler.go`, add `case "/api/v1/calculate": handleCalculate(w, r)`. `handleCalculate`: a method other than POST → `newError(CodeMethodNotAllowed, "use POST")` with `Allow: POST`; then `body, e := readBody(w, r)` (write `e` if not nil), `expr, e := decodeExpression(body)` (same), `x, err := calc.Eval(expr)`, `s, err := calc.Format(x)`; any `err` → `writeError(w, fromCalc(err))`; success → `writeJSON(w, 200, map[string]string{"result": s})`. Do not require a `Content-Type` header. Tests in `handler_test.go` (`httptest` against `NewHandler()`): `2 + 3` → `{"result":"5"}`; `1 + 2 × 5` → `"11"`; `0.1 + 0.2` → `"0.3"`; `1 ÷ 3` → `"0.3333333333"`; `5 ÷ 0` → 422 with code `DIVISION_BY_ZERO` and message `divide: division by zero`; `GET /api/v1/calculate` → 405 with `Allow: POST`; a request with no `Content-Type` works.

T029 — `catalog_test.go`: one table row per code reachable over HTTP, each checking status, code, `Content-Type: application/json; charset=utf-8` and that the body parses as the error envelope: `INVALID_JSON` (broken JSON, trailing data, empty body), `INVALID_EXPRESSION` (string operand, unknown field, `null`), `UNKNOWN_OPERATION` (`"op":"power"`), `INVALID_NUMBER` (`1e5`), `NUMBER_OUT_OF_RANGE` (a 101-digit operand), `EXPRESSION_TOO_DEEP` (65 nested operations), `DIVISION_BY_ZERO`, `RESULT_OUT_OF_RANGE` (10^60 × 10^60), `NOT_FOUND` (`/api/v1/nope`), `METHOD_NOT_ALLOWED`, `BODY_TOO_LARGE` (17 KB). `INTERNAL_ERROR` is covered by the middleware test; say so in a comment. Add the "validate before evaluate" row: `{"expression":{"op":"add","a":{"op":"divide","a":1,"b":0},"b":{"op":"mod","a":1,"b":2}}}` → 400 `UNKNOWN_OPERATION`, not 422. Then run the server (`go run ./cmd/server` in the background from `backend/`), run each `curl` example from the contract's "Examples" section, and compare body and status with its expected-output table; stop the server. If anything differs, report it (do not edit the contract).

T030 — from `backend/`: `go test -coverprofile=/tmp/<unique>.out ./... && go tool cover -func=/tmp/<unique>.out`. `internal/calc` must be ≥ 95 % and `internal/httpapi` ≥ 90 %; add table rows where short. If both already pass, make no commit for T030 and say so.

Rules: test first. After each task, from `backend/`: `gofmt -l .` prints nothing, `go vet ./...` and `go test ./...` pass. Commit with Conventional Commits such as `feat(httpapi): serve POST /api/v1/calculate`, `test(httpapi): check every error code over HTTP`. End each message with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never skip git hooks. No comments that restate code.

Reply with: your branch name (`feat-api-calculate`), the commit hashes and messages, the coverage numbers, the output of each curl example next to its expected value, and anything you had to guess.
````

### 29. ui-calculator (T023–T026, T032–T034)

````text
You implement track **ui-calculator** (tasks T023, T024, T025, T026, T032, T033, T034) of a React + TypeScript calculator: the component that wires the keypad, the display, the reducer and the API client together. Test first, one commit per task. First run `git fetch -q origin && git checkout -B feat-ui-calculator origin/main` in your worktree, then `cd frontend && npm ci`. Touch only `frontend/src/components/Calculator.tsx`, `Calculator.css`, `Calculator.test.tsx`, `frontend/src/App.tsx`, `frontend/src/index.css` and `frontend/src/test/smoke.test.tsx`. Do not push or open PRs; do not edit `specs/` or `docs/`.

Read first: `specs/001-full-stack-calculator/tasks.md` (T023–T026, T032–T034), `specs/001-full-stack-calculator/contracts/keypad.md` (Keys, focus rules, Transitions, Messages), `CLAUDE.md`, and the existing modules you compose (do not change them): `src/calculator/keypad.ts` (`reduce`, hints), `src/calculator/tokens.ts` (`initialState`, `Key`, `KeypadState`), `src/calculator/toExpression.ts`, `src/calculator/messages.ts` (`messageFor`), `src/api/calculate.ts` (`calculate`, `TIMEOUT_MS`), `src/components/Display.tsx`, `src/components/Keypad.tsx`. Tests use Vitest + Testing Library + user-event; Testing Library cleanup runs from `src/test/setup.ts`.

T023 — `Calculator.tsx`: `export function Calculator()`.
- `const [state, dispatch] = useReducer(reduce, initialState)`; keys dispatch `{ type: 'key', key }`.
- A `useEffect` keyed on `state.phase` and `state.requestId`: when `phase === 'pending'`, create an `AbortController`, call `calculate(toExpression(state.tokens), controller.signal)` and dispatch `{ type: 'response', requestId: <the id captured when the effect ran>, outcome }`; the cleanup aborts the controller (so `C`, which bumps `requestId`, cancels the request; the reducer also ignores stale ids).
- Render `<main className="calculator"><Display … /><Keypad … /></main>` with `Display` props `tokens={state.tokens}`, `result={state.result}`, `pending={state.phase === 'pending'}`, `message={state.hint ?? (state.failure ? messageFor(state.failure) : null)}`, and `Keypad` props `onKey`, `pending`.
- `Calculator.css` (import it in `Calculator.tsx`): a centered column, `width: 100%`, `max-width: 360px`, `box-sizing: border-box`, 16 px padding; `.display` right-aligned monospace with `.display-expression` (small) and `.display-result` (large), both `white-space: nowrap; overflow-x: auto` so long numbers scroll inside; `.keypad` a 4-column grid with an 8 px gap; buttons at least 48 px tall, readable size; the `0` key spans two columns (use `:nth-child` or a class you add only through CSS on the existing order: C ⌫ ± ÷ / 7 8 9 × / 4 5 6 − / 1 2 3 + / 0 . =, so `0` is the 17th button); `[aria-disabled="true"]` dimmed. In `index.css`, remove the template's centering and dark-theme rules that fight this layout; keep a neutral system font and `margin: 0` on `body`. Nothing may scroll horizontally at 375 px.
- `App.tsx` renders `<Calculator />`.

T024 — `Calculator.test.tsx` with `fetch` stubbed (`vi.stubGlobal('fetch', vi.fn(...))` returning `new Response(JSON.stringify(...), { status })`): `1 + 2 × 5 =` shows `11` and the request body is `{"expression":{"op":"add","a":1,"b":{"op":"multiply","a":2,"b":5}}}`; while a request is pending (a fetch that resolves later), the status line shows `Calculating…` and every key but "clear" has `aria-disabled="true"`; `1 + 2 =` (mock `3`) then `× 5 =` sends `{"expression":{"op":"multiply","a":3,"b":5}}`; `0.1 + 0.2 =` shows `0.3` (mocked). Click keys by accessible name (`getByRole('button', { name: 'one' })`).

T025 — physical keyboard in `Calculator.tsx`: a `keydown` listener on `window` (added and removed in a `useEffect`). Ignore events with Ctrl, Meta or Alt. If the event target is a `button` and the key is `Enter` or ` `, do nothing (the browser activates the button). Map `0`–`9` → digit, `.` → point, `+` → add, `-` → subtract, `*` and `x` → multiply, `/` → divide (call `preventDefault`), `Enter` and `=` → equals (`preventDefault`), `Backspace` → backspace, `Escape` and `Delete` → clear. Tests: typing `2+3{Enter}` shows `5` (mocked); `-5*2{Enter}` sends `{"expression":{"op":"multiply","a":-5,"b":2}}`; `Escape` clears; `Backspace` deletes the last digit; tabbing to the "seven" key and pressing Enter types `7` and does not call `fetch`.

T026 — `smoke.test.tsx`: assert `App` renders a button named "equals" instead of the old heading.

T032 — tests for errors and local hints: `5 ÷ 0 =` with a mocked 422 `DIVISION_BY_ZERO` shows `Cannot divide by zero` and the expression line still shows `5 ÷ 0`; then `⌫`, `2`, `=` (mock `2.5`) shows `2.5`; `2 + =` shows `Complete the expression` and `fetch` is not called; an 11th digit is ignored; a 33rd operator shows `Expression too long`.

T033 — tests for failures: a fetch that rejects shows `Service unavailable. Try again.`; an empty 500 shows the same; a JSON 500 `INTERNAL_ERROR` shows `Server error. Try again.`; a fetch that never resolves shows unavailable after `TIMEOUT_MS` (fake timers; advance them); `C` while pending clears the display, and after a new `=` the late first response does not replace the second result.

T034 — `npm run coverage`: `src/calculator` and `src/api` ≥ 90 % lines, overall ≥ 85 %. Add tests where short. If both pass, no commit for T034; say so.

Rules: test first. After each task, from `frontend/`: `npm run lint`, `npx tsc -b`, `npm test` and `npm run build` pass. Commit with Conventional Commits such as `feat(ui): compose the calculator`, `test(ui): check the calculator from the user's side`, `feat(ui): map the physical keyboard`, `test(ui): update the smoke test`, `test(ui): cover errors and local hints`, `test(ui): cover unavailable, timeout and cancel`. End each message with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never skip git hooks. Function components; no comments that restate code.

Reply with: your branch name (`feat-ui-calculator`), the commit hashes and messages, `npm test` and `npm run coverage` summaries, and anything you had to guess.
````

## 30–31. Reviews of the wave 2 PRs (Sonnet agents, prompt #23)

### 30. PR 10, api-calculate

````text
You are the code reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/10 (branch `feat/api-calculate`) of a take-home calculator (Go backend). Read only: do not edit files, commit, push or comment on GitHub. Repo: the current working directory; see the change with `git diff origin/main...origin/feat/api-calculate` (run `git fetch -q origin` first).

The PR implements tasks T015, T029 and T030 in `specs/001-full-stack-calculator/tasks.md`: `POST /api/v1/calculate` added as one more case of the exact-path switch in `NewHandler` (other methods → JSON 405 with `Allow: POST`; `readBody` → `decodeExpression` → `calc.Eval` → `calc.Format`; calc errors through `fromCalc`), and `catalog_test.go` with one HTTP row per reachable error code plus "validate before evaluate". Check it against those tasks, `contracts/http-api.md` (the message of example 6 now quotes the field name, `"a" must be …`, and that contract update lives on the `docs/readme-and-coverage` branch), `research.md` R1 and R6, the constitution and `CLAUDE.md`. Go module: `go 1.22`.

Try to break it end to end with `httptest` in a temporary worktree (`git worktree add /tmp/<unique-dir> origin/feat/api-calculate`; remove it when done): every status code and header, HEAD and OPTIONS on the endpoint, a body exactly at 16 384 bytes, a deep but valid tree, a long chain of divisions producing a long non-terminating result, results near 10^100, a panic path, and the order of 400 vs 422. Also judge test quality and duplication between `handler_test.go` and `catalog_test.go`.

Output: a verdict (approve, approve with nits, request changes), then numbered findings, most severe first, each with severity (blocker / should-fix / nit), file:line, the problem, a failing input if any, and the fix. Under 400 words; no praise padding.
````

### 31. PR 11, ui-calculator

````text
You are the code reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/11 (branch `feat/ui-calculator`) of a take-home calculator (React + TypeScript frontend). Read only: do not edit files, commit, push or comment on GitHub. Repo: the current working directory; see the change with `git diff origin/main...origin/feat/ui-calculator` (run `git fetch -q origin` first).

The PR implements tasks T023–T026 and T032–T034 in `specs/001-full-stack-calculator/tasks.md`: the `Calculator` component (reducer + request effect with `AbortController` + `requestId`, `Display` and `Keypad` wiring, messages), the physical keyboard handler on `window`, the CSS (375 px, long numbers scrolling inside the display), the smoke test, and user-level tests with a mocked `fetch`. Check it against those tasks, `contracts/keypad.md` (Keys, focus rules, Transitions, Messages), spec FR-008 to FR-015, research R7, the constitution and `CLAUDE.md`. The modules it composes (`keypad.ts`, `toExpression.ts`, `messages.ts`, `calculate.ts`, `Display.tsx`, `Keypad.tsx`) were already reviewed; focus on the new code and how it uses them.

Look hard for: effect correctness (dependencies, React StrictMode double-invocation sending two requests, the captured `requestId`, cleanup aborting the right request, state updates after unmount); `C` during pending; the keyboard handler (listener leaks, repeated keys, IME/composition, keys while pending, Enter on a focused key, `preventDefault` choices, typing into future inputs); accessibility (the status line, focus after `=`, the empty display state — does the display show anything before the first key?); CSS at 375 px and in dark/light schemes; and test quality (fake timers, mocks that honour the abort signal, no implementation-detail queries). You may run `npm ci`, `npm test`, `npm run lint`, `npx tsc -b`, `npm run build` in a temporary worktree (`git worktree add /tmp/<unique-dir> origin/feat/ui-calculator`, then `cd` there; remove the worktree when done).

Output: a verdict (approve, approve with nits, request changes), then numbered findings, most severe first, each with severity (blocker / should-fix / nit), file:line, the problem, a user-visible scenario if any, and the fix. Under 450 words; no praise padding.
````

## 32. Pruning review of `main` (Sonnet agent, prompt #24)

Task T040. Its findings that fit the time were applied; the rest are in the README's Next steps.

````text
You are doing the final pruning review of a take-home calculator before submission (task T040 in `specs/001-full-stack-calculator/tasks.md`). Read only: do not edit files, commit or push. Repo: the current working directory, branch `main` (fully merged: Go backend in `backend/`, React + TypeScript frontend in `frontend/`). Several agents wrote this code in parallel tracks, so look specifically for what that leaves behind.

`CLAUDE.md` ("Timebox and scope") asks before submission for: no duplicated guards, no unused types or exports, no string keys re-parsed in several places, and no comments that reference decision IDs or restate the code. Also look for: dead or unreachable code and its tests; helpers duplicated across packages or test files (for example two request builders in Go tests, two fetch mocks in TS tests); exported identifiers used only by tests; inconsistent error message wording across `decode.go`, `handler.go` and the contract (`specs/001-full-stack-calculator/contracts/http-api.md`); leftover template files or assets; constants defined twice (the 16 384 body limit, depth 64, the 10-digit and 32-operator caps, regexes for numbers in Go and TS); and anything that disagrees with the spec, the contracts or `docs/DECISIONS.md`.

Useful checks: `cd backend && go vet ./... && go test ./...`; for unused Go code, look at each unexported identifier's references with `grep -rn`; `cd frontend && npx tsc -b && npm run lint && npm test`; for unused TS exports, grep each `export` for its importers. Run `npm ci` in `frontend/` first if `node_modules` is missing.

Output: a list of concrete removals or merges, each with file:line, what to remove or merge, why (with the evidence: zero references, duplicate of X), and the risk (none / test-only / behavior). Put the safe ones first. Under 450 words; no praise.
````

## 33–35. P3 and P4 tracks (one Haiku and two Sonnet agents in worktrees, prompt #27)

### 33. P3, Docker (Haiku)

````text
You implement **P3: run everything with one command** for a calculator (Go API in `backend/`, React + Vite frontend in `frontend/`). First run `git fetch -q origin && git checkout -B feat-p3-docker origin/main` in your worktree. Touch only `backend/cmd/server/main.go`, `backend/cmd/server/main_test.go`, and new files `Dockerfile`, `.dockerignore`, `docker-compose.yml` at the repo root. Do not push or open PRs; do not edit `specs/`, `docs/` or `README.md`. `go.mod` says `go 1.22`. Read `specs/001-full-stack-calculator/research.md` (R6, R8), `specs/001-full-stack-calculator/spec.md` (User Story 3), `CLAUDE.md`, and the current `backend/cmd/server/main.go` and `backend/internal/httpapi/handler.go` (the API handler switches on exact paths and answers JSON 404 for everything else).

1. `cmd/server/main.go`: add `func newHandler(staticDir string) http.Handler`. With an empty `staticDir` it returns `httpapi.NewHandler()` unchanged. Otherwise it returns a handler that sends `/api` and every path starting with `/api/` to the API handler, and everything else to `http.FileServer` over `staticDir` with **directory listings disabled** (wrap `http.Dir` in a small `http.FileSystem` whose `Open` returns `os.ErrNotExist` for a directory that has no `index.html`). Do not use `http.ServeMux` or method patterns (a `GET /` pattern next to `/api/` panics, and ServeMux redirects unclean paths). `main` reads `STATIC_DIR` (via `envOr`, default empty) and uses `newHandler`; keep the server timeouts.
   Tests in `main_test.go` with a temporary directory holding `index.html`, `assets/app.js` and an empty `empty/` folder: `/` serves `index.html`; `/assets/app.js` serves the file; `/api/health` returns the JSON health; `/api/nope` returns the JSON 404; `/missing.js` returns 404; `/empty/` returns 404 (no listing); and with `staticDir` empty, `/` returns the JSON 404.
2. `Dockerfile` (multi-stage): stage `web` from `node:22-alpine` (`WORKDIR /web`, copy `frontend/package.json` and `frontend/package-lock.json`, `npm ci`, copy `frontend/`, `npm run build`); stage `api` from `golang:1.27-alpine` (`WORKDIR /src`, copy `backend/`, `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /server ./cmd/server`); final stage `gcr.io/distroless/static-debian12:nonroot` copying `/server` and `/web/dist` to `/static`, `ENV STATIC_DIR=/static PORT=8080`, `EXPOSE 8080`, `USER nonroot:nonroot`, `ENTRYPOINT ["/server"]`.
3. `.dockerignore`: `**/node_modules`, `frontend/dist`, `frontend/coverage`, `backend/coverage.out`, `.git`, `.github`, `.claude`, `challenge`, `specs`, `docs`, `*.md`.
4. `docker-compose.yml`: one service `calculator` built from `.`, ports `8080:8080`.
5. If `docker info` works, run `docker compose up --build -d`, check `curl -s localhost:8080/api/health`, `curl -s -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "add", "a": 2, "b": 3}}'` and that `curl -s localhost:8080/` returns HTML, then `docker compose down`. If the Docker daemon is not running, say so and skip this step (do not try to start it).

Rules: after the Go change, from `backend/`: `gofmt -l .` prints nothing, `go vet ./...` and `go test ./...` pass. Commits (Conventional): `feat(server): serve the built frontend when STATIC_DIR is set`, then `build: add a multi-stage Dockerfile and compose file`. End each message with a blank line and `Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>`. Never skip git hooks. Reply with your branch name (`feat-p3-docker`), the commit hashes, test output, and the Docker check result or why it was skipped.
````

### 34. P4 backend: power, root, percentage (Sonnet)

````text
You implement **P4 on the backend**: the operations `power`, `root` and `percentage` for an exact-arithmetic calculator API in Go. First run `git fetch -q origin && git checkout -B feat-p4-api origin/main` in your worktree. Touch only `backend/internal/calc/*` and `backend/internal/httpapi/*` (code and tests). Do not push or open PRs; do not edit `specs/`, `docs/` or `README.md`. `go.mod` says `go 1.22`: no standard-library API newer than 1.22.

Read first: `specs/001-full-stack-calculator/spec.md` (User Story 4, FR-017), `specs/001-full-stack-calculator/research.md` (R2, and R3 with the findings of an adversarial review you must address), `specs/001-full-stack-calculator/contracts/http-api.md`, `docs/DECISIONS.md` ("Roots and powers"), `CLAUDE.md`, and the current code in `backend/internal/calc/` (`expr.go`, `errors.go`, `number.go`, `eval.go`, `format.go`) and `backend/internal/httpapi/` (`errors.go`, `decode.go`, `handler.go`).

Contract (operands are `a` on the left and `b` on the right of the display):
- `percentage`: `a % of b` = `a × b / 100`, exact.
- `power`: `a ^ b`. `a = 0`: `b > 0` → 0, `b = 0` → 1, `b < 0` → `DivisionByZero`. Whole `b` gives an exact result when the work is small; any other case is computed with `float64` and marked approximate. A negative `a` with a non-integer `b` → `NoRealResult`.
- `root`: `ᵃ√b`, the `a`-th root of `b`. `a` must be a whole number ≥ 2, else `InvalidRootDegree`. `b = 0` → 0. `b < 0` with even `a` → `NoRealResult`; with odd `a` → −(|b|^(1/a)).
- New 422 codes `NO_REAL_RESULT` and `INVALID_ROOT_DEGREE` (kinds `NoRealResult`, `InvalidRootDegree`), mapped in `fromCalc` and `statuses`; `ParseOp` accepts the three new names; the `UNKNOWN_OPERATION` message lists all seven.

Approximate results (review finding): change `Eval` to `func Eval(e Expr) (*big.Rat, bool, error)` where the bool says the value went through a `float64` step (any approximate operand makes the result approximate), and `Format` to `func Format(x *big.Rat, approx bool) (string, error)`: when `approx` is true, always round to 10 significant digits (never print the binary noise of a float as exact); otherwise keep today's rule. Update `handleCalculate` and every caller and test.

Bounded work (review findings, all must hold):
- Before any power, estimate the magnitude: `est = b × log10|a|`, computing `log10|a|` as `log1p(a−1)/ln10` from the exact `a−1` when |a−1| < 0.5 (convert `a−1` to float64), else `math.Log10(|a|)`. If `est > 101` or `est < −101` → `ResultOutOfRange` without computing. After computing, the normal `InRange` check still applies (so `10 ^ -100` is accepted).
- Exact power only when `b` is a whole number with |b| ≤ 1000 and the estimated size of the exact result (bit length of numerator plus denominator of `a`, times |b|) is at most 4096 bits; a negative `b` inverts. Otherwise float: for |a−1| < 0.5 use `exp(b × log1p(a−1))`, else `math.Pow(|a|, b)`; the sign of a negative `a` with a whole `b` comes from the parity of `b` taken from the exact `big.Int` (not from float); convert with `new(big.Rat).SetFloat64` (an infinite or NaN float → `ResultOutOfRange`).
- Root: `math.Sqrt` for degree 2, `math.Cbrt` for 3, `math.Pow(|b|, 1/a)` otherwise. If the degree is at most 64, try an exact answer: parse the float result printed with 15 significant digits back into a `big.Rat` `c`; if `c^a == |b|` exactly, the result is `c` (exact); otherwise it is the float value, approximate. So `√16 = 4`, `√0.25 = 0.5` and `³√8 = 2` are exact, `√2` is approximate.

Tests (table-driven, in `calc` and `httpapi`): `2^10 = 1024`, `2^-2 = 0.25`, `0^0 = 1`, `0^-1` → `DivisionByZero`, `-8 ^ 0.5` → `NoRealResult`, `10^200` → `ResultOutOfRange`, `0.5 ^ 2000000000` → `ResultOutOfRange` in under 10 ms, `(1 + 10^-20) ^ 10^30` → `ResultOutOfRange`, `1.0000000000000000001 ^ 9999999999` → `1.000000001`, `(-1) ^ (10^20 + 1)` → `-1`, `10 ^ -100` accepted, `10 ^ 17.5` approximate and printed with 10 digits, `2 ^ 0.5` → `1.414213562`; `√16 = 4`, `√0.25 = 0.5`, `√2 = 1.414213562`, `³√8 = 2`, `³√-8 = -2`, `√-4` → `NoRealResult`, `2.5 ˣ√ 8`, `1 ˣ√ 5` and `0 ˣ√ 5` → `InvalidRootDegree`, `3 ˣ√ 0 = 0`; `15 % of 200 = 30`, `12.5 % of 8 = 1`; and one request with 9 terms of 99-digit bases raised to 1000, multiplied together, answering in under 1 s. Over HTTP: each new op succeeds, the two new codes are 422, and `{"op":"power"}` is no longer `UNKNOWN_OPERATION`.

Rules: test first. From `backend/`: `gofmt -l .` prints nothing, `go vet ./...` and `go test ./...` pass, and `go test -cover` keeps `internal/calc` ≥ 95 % and `internal/httpapi` ≥ 90 %. Small commits (Conventional), for example `feat(calc): add percentage`, `feat(calc): track approximate results through Eval and Format`, `feat(calc): add bounded powers`, `feat(calc): add roots with exact perfect roots`, `feat(httpapi): accept power, root and percentage`. End each message with a blank line and `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`. Never skip git hooks. Reply with your branch name (`feat-p4-api`), the commits, test and coverage output, timing of the bounded-work tests, and anything you had to decide.
````

### 35. P4 frontend: keys and grammar (Sonnet)

````text
You implement **P4 on the frontend**: the keys `^`, `√`, `ˣ√` and `% of` for a React + TypeScript keypad calculator. First run `git fetch -q origin && git checkout -B feat-p4-ui origin/main` in your worktree, then `cd frontend && npm ci`. Touch only files under `frontend/src/`. Do not push or open PRs; do not edit `specs/`, `docs/` or `README.md`.

Read first: `specs/001-full-stack-calculator/contracts/keypad.md` (all of it, including "Next steps (P4)"), `specs/001-full-stack-calculator/spec.md` (User Story 4, FR-017), `CLAUDE.md`, and the current code: `src/api/types.ts`, `src/calculator/tokens.ts`, `keypad.ts`, `toExpression.ts`, `messages.ts`, `src/components/Display.tsx`, `Keypad.tsx`, `Calculator.tsx`, `Calculator.css` and their tests. The backend (another agent) adds the operations `power`, `root`, `percentage` and the 422 codes `NO_REAL_RESULT` and `INVALID_ROOT_DEGREE`; on the wire `root` is `{"op":"root","a":<degree>,"b":<radicand>}` and `percentage` is `a % of b`.

Changes:
1. `types.ts`: `Op` adds `'power' | 'root' | 'percentage'`; `ErrorCode` adds `'NO_REAL_RESULT' | 'INVALID_ROOT_DEGREE'`.
2. `tokens.ts`: a prefix token `{ kind: 'sqrt' }` in `Token` and a key `{ type: 'sqrt' }` in `Key`. The other three are ordinary operator keys.
3. `keypad.ts` (pure reducer; keep every existing row passing): `√` is accepted when there are no tokens, the last token is an operator, or the last token is `√`, and is ignored after a number; `√` tokens count toward the 32-operator cap together with operators; `−` after `√` starts a negative number (as after an operator); any other operator after `√` is ignored; backspace drops a trailing `√`; `=` with a trailing `√` shows "Complete the expression"; in the `result` phase `√` starts a new expression with `√`; in `error` it edits the kept tokens. `^`, `ˣ√` and `% of` follow the existing operator rows.
4. `toExpression.ts`: level 1 `add`/`subtract`, level 2 `multiply`/`divide`/`percentage` (left grouping), level 3 `power`/`root` grouping from the right (`2 ^ 3 ^ 2` → `power(2, power(3, 2))`); `√` binds to the next operand (a number or another `√`) and builds `root(2, x)`.
5. `messages.ts`: `NO_REAL_RESULT` → `No real result`, `INVALID_ROOT_DEGREE` → `Root degree must be a whole number of 2 or more`.
6. `Display.tsx`: symbols `^`, `ˣ√`, `% of`, and `√` for the prefix token (render it attached to what follows, e.g. `2 × √16`).
7. `Keypad.tsx`: a new first row `√`, `ˣ√`, `^`, `% of` with accessible names "square root", "root", "power", "percent of"; same pending rules as the other keys.
8. `Calculator.tsx`: physical keys `^` → power, `%` → percentage.
9. `Calculator.css`: the grid now has six rows; keep it inside 375 × 812 without horizontal scroll (reduce key height a little if needed).

Tests: keypad rows for every new rule above (including the cap counting `√`, `√` after a number ignored, backspace of `√`, `=` after `√`); `toExpression` rows `2 ^ 3 ^ 2`, `2 × √ 16`, `15 % of 200 + 1`, `√ √ 16`, `3 ˣ√ 8 + 1`, `√ − 4`; messages for the two codes; Keypad finds the four new buttons by name and maps them; Calculator with a mocked `fetch`: `2 ^ 10 =` sends `{"expression":{"op":"power","a":2,"b":10}}`, `√ 16 =` sends `{"expression":{"op":"root","a":2,"b":16}}`, `15 % of 200 =` sends the percentage tree, a mocked 422 `NO_REAL_RESULT` shows `No real result`, and typing `2^3` on the physical keyboard works.

Rules: after each step, from `frontend/`: `npm run lint`, `npx tsc -b`, `npm test`, `npm run build` pass; `npm run coverage` keeps `src/calculator` and `src/api` ≥ 90 % lines. Small commits (Conventional), for example `feat(calculator): add power, root and percentage to types and messages`, `feat(keypad): handle the square-root prefix`, `feat(calculator): group powers from the right`, `feat(ui): add the optional operation keys`. End each message with a blank line and `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`. Never skip git hooks. Reply with your branch name (`feat-p4-ui`), the commits, test output, and anything you had to decide.
````

## 36–39. Reviews of PRs 12–15 (Sonnet agents, prompt #27)

### 36. PR 12, display zero

````text
You are the code reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/12 (branch `feat/ui-display-zero`) of a take-home calculator (React + TypeScript). Read only: do not edit files, commit, push or comment on GitHub. See the change with `git fetch -q origin && git diff origin/main...origin/feat/ui-display-zero`.

The author asked, after testing the app, that the result line show `0` until a calculation returns a result or a message (typed keys stay on the expression line), and that the display not change size while typing. Check `frontend/src/components/Display.tsx`, `Calculator.css`, the tests and the note in `specs/001-full-stack-calculator/contracts/keypad.md`. Look for: states where `0` is wrong (pending shows "Calculating…", errors and hints win, after `C`, continuing from a result, a result of `0`), accessibility (a `role="status"` live region now always has text: is `0` announced on every clear?), layout (reserved heights in both schemes), and test quality.

Output: a verdict (approve, approve with nits, request changes) and numbered findings with severity, file:line, the problem and the fix. Under 250 words.
````

### 37. PR 13, P3 Docker

````text
You are the code reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/13 (branch `feat/p3-docker`) of a take-home calculator. Read only: do not edit files, commit, push or comment on GitHub. See the change with `git fetch -q origin && git diff origin/main...origin/feat/p3-docker`.

The PR adds P3 (spec User Story 3, research R8): the Go server serves the built frontend when `STATIC_DIR` is set (`/api` and `/api/*` to the API, other paths to a file server without directory listings), a multi-stage `Dockerfile` (node:22-alpine → golang:1.27-alpine → distroless static nonroot), `.dockerignore` and `docker-compose.yml`. The image could not be built on the author's machine (Docker daemon down), so review the Dockerfile carefully by reading it. Check against the spec, `research.md` R6/R8, `contracts/http-api.md`, `CLAUDE.md` and the constitution. Go module: `go 1.22`.

Look for: path handling (`/api`, `/apix`, `/api/`, `..`, encoded paths), the no-listing file system (directories with and without `index.html`, `index.html` redirects), behavior of non-GET methods on static paths, the Dockerfile (layer caching, `npm ci` with the lockfile, `CGO_ENABLED=0`, file ownership and permissions for `nonroot`, whether `/static` exists and is readable, `EXPOSE`/`PORT`, image tags that exist), `.dockerignore` excluding something the build needs (for example `*.md` or files Vite needs), and compose. Run `go test ./...` in a temporary worktree (`git worktree add /tmp/<unique-dir> origin/feat/p3-docker`; remove it when done).

Output: a verdict (approve, approve with nits, request changes), then numbered findings, most severe first, with severity, file:line, the problem and the fix. Under 350 words.
````

### 38. PR 14, P4 frontend

````text
You are the code reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/14 (branch `feat/p4-ui`) of a take-home keypad calculator (React + TypeScript). Read only: do not edit files, commit, push or comment on GitHub. See the change with `git fetch -q origin && git diff origin/main...origin/feat/p4-ui`.

The PR adds the P4 keys on the frontend (`^`, `√` prefix, `ˣ√`, `% of`), following `specs/001-full-stack-calculator/contracts/keypad.md` (Transitions and "Optional operations (P4)"), spec User Story 4 and FR-017. The backend side is a separate PR; on the wire `root` is `{"op":"root","a":<degree>,"b":<radicand>}`.

Check: every new reducer rule (√ at the start, after an operator, after √, after a number; the cap counting √; `−` after √; other operators after √; backspace and `=` with a trailing √; √ in the result and error phases); grouping in `toExpression` (`2 ^ 3 ^ 2`, `2 × √ 16`, `15 % of 200 + 1`, `√ √ 16`, `3 ˣ√ 8 + 1`, `2 ^ √ 16`, `√ 16 ^ 2`); Display rendering of `√`; the new key row (names, order, focus, pending); physical keys; CSS at 375 × 812 (six rows); and test quality. Run `npm ci && npm test && npm run lint && npx tsc -b` in a temporary worktree (`git worktree add /tmp/<unique-dir> origin/feat/p4-ui`, `cd` into its `frontend/`; remove the worktree when done).

Output: a verdict (approve, approve with nits, request changes), then numbered findings, most severe first, with severity, file:line, a key sequence if any, and the fix. Under 350 words.
````

### 39. PR 15, P4 backend

````text
You are the code reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/15 (branch `feat/p4-api`) of a take-home calculator (Go backend, exact `math/big.Rat` arithmetic). Read only: do not edit files, commit, push or comment on GitHub. See the change with `git fetch -q origin && git diff origin/main...origin/feat/p4-api`.

The PR adds `power`, `root` and `percentage` (spec User Story 4, FR-017) and must address every finding of the plan review recorded in `specs/001-full-stack-calculator/research.md` R3: work bounded before computing (estimate from the exact `a − 1` near 1, ±101 decades, exact powers only for |b| ≤ 1000 within a 4096-bit budget), an "approximate" flag through `Eval` and `Format` so float results never print as exact, the sign of a negative base from the exact parity of the exponent, and `10 ^ -100` accepted. Also check `contracts/http-api.md`, `docs/DECISIONS.md` ("Roots and powers"), `CLAUDE.md` and the constitution. Go module: `go 1.22`.

Try to break it in a temporary worktree (`git worktree add /tmp/<unique-dir> origin/feat/p4-api`; remove it when done) with throwaway tests: huge or tiny bases and exponents, exponents like `0.5`, `1e-30`-scale decimals written out, negative bases with whole exponents beyond 1000 (parity), `(1/3) ^ 1000`, roots of degree 2, 3, 64 and 10^9, roots of tiny and huge radicands, `√(10^-100)`, chains mixing exact and approximate values, cancellation after roots, and any input inside 16 KB that takes more than about 100 ms or allocates a lot. Judge whether printing approximate results ≥ 10^10 as 10 significant digits followed by zeros (for example `316227766000000000`) is acceptable or misleading, and the `|a| = 1` shortcut.

Output: a verdict (approve, approve with nits, request changes), then numbered findings, most severe first, with severity, file:line, the failing input and observed output, and the fix. Under 450 words.
````

## 40–49. Final reviews, nits and last changes

### 40. Review of PR #16, docs (Sonnet, prompt #32)

````text
You are the reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/16 (branch `docs/readme-and-coverage`) of a take-home full-stack calculator (Go API + React/TypeScript keypad). It is the final documentation PR before submission. Read only: do not edit files, commit, push or comment on GitHub. See the change with `git fetch -q origin && git diff origin/main...origin/docs/readme-and-coverage` and read files with `git show origin/docs/readme-and-coverage:<path>`.

The reviewers of the assignment will read the README first, so check that what it says matches the code on `origin/main`:
1. `README.md`: every command, key, operation name, error code, HTTP status, limit (16 KB body, depth 64, 10^±100 range, 10 significant digits) and example agrees with `backend/` and `frontend/src/` on `origin/main` and with `specs/001-full-stack-calculator/contracts/http-api.md` and `contracts/keypad.md`. The five `curl` examples and their expected bodies/statuses must match what the server returns: start it with `cd backend && go run ./cmd/server` in the background (from a checkout of `origin/main`, for example `git worktree add /tmp/<unique> origin/main`), run each example, compare, then stop the server and remove the worktree.
2. `docs/COVERAGE.md` and the coverage numbers in the README agree with each other.
3. `frontend/vite.config.ts` thresholds: valid Vitest 3 syntax, and `npm run coverage` passes with them (run `npm ci` first in your worktree's `frontend/`).
4. Internal consistency: README, `docs/AI_USAGE.md` (reviewer per PR #1–#15, timeline), `docs/DECISIONS.md`, `CLAUDE.md`, `PROMPTS.md`, `specs/.../tasks.md`. Flag contradictions (for example, a scope line that says something was not built when it was, PR numbers that do not match `gh pr list --state all`, a timeline that does not add up).
5. Broken relative links in the changed Markdown files.
6. Anything private: e-mail addresses, absolute home paths, tokens.

Do not comment on writing style unless it makes something wrong or ambiguous. Output: a list of findings, each with file:line, what is wrong, the evidence, and the fix; mark each as blocking or nit. If there is nothing blocking, say so plainly. Under 400 words.
````

### 41. Whole-code review against the assignment (Opus, prompt #34)

````text
You are an adversarial reviewer playing the hiring team that will grade this take-home: a full-stack calculator (React + TypeScript keypad frontend, Go REST backend) submitted to Sezzle. Review the whole repository against the assignment. Read only: do not edit files, commit, push, or comment on GitHub.

Repo: the current working directory. Review the code on `origin/main` (run `git fetch -q origin`; the working tree is on `main`, which matches it). The assignment is `challenge/ASSIGNMENT.md` (git-ignored, read it from disk); it is the grading source of truth. The project's own rules are in `CLAUDE.md` and `.specify/memory/constitution.md`; the design is in `specs/001-full-stack-calculator/` (spec, plan, `contracts/http-api.md`, `contracts/keypad.md`), `docs/DECISIONS.md` and `docs/adr/`. A docs PR not yet merged (https://github.com/aoalejo/sezzle-calculator/pull/16, branch `origin/docs/readme-and-coverage`) adds the README, `docs/COVERAGE.md`, `docs/AI_USAGE.md` and `PROMPTS.md`; read those with `git show origin/docs/readme-and-coverage:<path>` and treat them as part of the submission.

Go through every requirement, deliverable and evaluation criterion in the assignment and answer, with evidence (file:line, a command and its output): is it met, partially met, or missing? Pay particular attention to:
- Each required and optional operation working end to end, and the error cases the assignment names (division by zero, invalid input, and anything else it lists) returning clear errors that the UI shows.
- Deliverables: README contents the assignment asks for, how to run each part, tests and how to run them, coverage, prompts shared, anything about AI usage, Docker if mentioned.
- Anything a grader would trip on in the first five minutes: a command in the README that fails as written, a confusing UI behaviour, a missing file, an inconsistency between the README and the app.

You may run things. Backend: `cd backend && go test ./...`, and the server with `PORT=8097 go run ./cmd/server` (port 8080 is taken by another process; stop your server when done). Frontend: work in a copy so you do not touch the user's `node_modules`: `git worktree add /tmp/review-assign-$$ origin/main`, then `npm ci && npm test && npm run build` in its `frontend/`, and remove the worktree at the end (`git worktree remove --force <path>`). Use `curl` against your server for the API.

Already known and documented as limitations or next steps (report them only if you think the grader would consider one a failure of a requirement, and say why): continuing from a rounded result reuses the 10 shown digits; float-based roots/non-integer powers show 10 significant digits and can leave tiny cancellation noise; no parentheses; no "Ans" memory; accessibility polish (`role="alert"`, expression live region, labels including the digit); graceful shutdown; shared test helpers; small pruning items; `√` pressed after a result starts a new expression; the Docker image build has not been verified on this machine yet.

Output, under 600 words: (1) a requirement-by-requirement table: requirement, status (met / partial / missing), evidence; (2) findings ranked by how much they would cost in grading, each with file:line, what is wrong, evidence, the smallest fix, and severity (blocking / should-fix / nit). Do not pad with praise; if something is fine, the table says so.
````

### 42. Whole-code staff-engineer review (Opus, prompt #34)

````text
You are a staff engineer doing an adversarial, whole-codebase review of a take-home full-stack calculator before it is submitted: Go REST backend (`backend/`, stdlib only, exact `math/big.Rat` arithmetic) and a React 19 + TypeScript + Vite keypad frontend (`frontend/`). Read only: do not edit files, commit, push, or comment on GitHub.

Repo: the current working directory; review `origin/main` (run `git fetch -q origin`; the working tree is on `main`, which matches it). Design and intended behaviour: `specs/001-full-stack-calculator/contracts/http-api.md` (API contract and error catalog), `contracts/keypad.md` (keypad grammar and UI rules), `spec.md`, `plan.md`, `research.md`, `docs/DECISIONS.md`, `docs/adr/0001-exact-rational-arithmetic.md`. Project rules: `CLAUDE.md`.

Read all production code and tests: `backend/cmd/server`, `backend/internal/calc`, `backend/internal/httpapi`, `frontend/src/api`, `frontend/src/calculator`, `frontend/src/components`, plus `Dockerfile`, `docker-compose.yml`, `.github/workflows/`. Look for, in this order:
1. Correctness bugs: wrong results, wrong rounding (the rule: a terminating exact value in full; otherwise 10 significant digits, halves away from zero, never fewer than the integer digits; approximate float-derived results always 10 significant digits), range checks (0 or 10^-100 ≤ |x| < 10^100 at every step), power/root edge cases (negative bases, even roots of negatives, `0^0`, `0` to a negative power, huge exponents, degree 0 or fractional degrees), decoder strictness (duplicate keys, case, `null`, exponents, `-0`, leading zeros, trailing data, depth 64, 16 384-byte limit), error status/code mismatches with the contract, the frontend keypad reducer's transitions, precedence and grouping (`^` and `ˣ√` from the right, prefix `√`), serialization of digits without going through a JS number, the `requestId`/abort/5 s timeout logic, stale responses after `C`.
2. Robustness and security: unbounded CPU or memory from a request inside the limits (try to construct one and time it), panics, header handling, static file serving in `cmd/server` (path traversal, directory listing, methods), the Docker image.
3. Contract drift: anything the code does that the contracts say otherwise, or vice versa.
4. Test quality: assertions that cannot fail, mocks that hide real behaviour, flaky timing, important behaviour with no test.
5. Maintainability: only things a senior reviewer would actually ask to change, not style preferences.

Prove what you claim. Backend: `cd backend && go test ./...`; write throwaway Go tests or programs only under `/tmp` (never in the repo); run the server with `PORT=8098 go run ./cmd/server` (port 8080 is taken; stop it when done) and probe with `curl`, timing slow requests. Frontend: use a separate checkout so you do not touch the user's `node_modules`: `git worktree add /tmp/review-staff-$$ origin/main`, `npm ci && npm test` in its `frontend/`, and remove it at the end with `git worktree remove --force <path>`.

Already known and documented (skip unless you think the documented trade-off is wrong, and say why): continuing from a rounded result reuses the 10 shown digits; float results for roots/non-integer powers can leave tiny cancellation noise; no parentheses or "Ans"; accessibility polish (`role="alert"`, expression live region, labels including the digit); graceful shutdown; duplicated test helpers between `calculate.test.ts` and `Calculator.test.tsx`; small dead branches guarded by tests (`statusFor` fallback, `Kind.String`, unreachable `default:` cases); `√` after a result starts a new expression; Docker image build not yet verified.

Output, under 700 words: findings ranked by severity (blocking / should-fix / nit), each with file:line, what is wrong, the evidence (the input, the command and its actual output), and the smallest fix. Say plainly if an area is clean. No praise padding.
````

### 43. Backend nits track (Sonnet in a worktree, prompt #33)

````text
You implement a small cleanup track **api-nits** on the Go backend of a calculator (stdlib only). First run `git fetch -q origin && git checkout -B feat-api-nits origin/main` in your worktree. Touch only files under `backend/`. Do not push or open PRs; do not edit `specs/`, `docs/` or the README. `go.mod` says `go 1.22`: use nothing newer.

Read first: `CLAUDE.md`, `backend/cmd/server/main.go` and `main_test.go`, `backend/internal/httpapi/decode.go` and `decode_test.go`, `backend/internal/calc/number.go` and `eval.go`.

Tasks, one commit each, test first where behaviour changes:

1. Graceful shutdown in `cmd/server`: on SIGINT or SIGTERM, stop accepting connections and let in-flight requests finish, within 10 s (`signal.NotifyContext`, `srv.Shutdown`). Keep `main` thin: move the loop into a function such as `serve(ctx context.Context, srv *http.Server, ln net.Listener) error` that returns nil after a clean shutdown (treat `http.ErrServerClosed` as clean) and the error otherwise. Test it with a listener on `127.0.0.1:0`: a request in flight when the context is cancelled still completes (a handler that blocks on a channel you release after cancelling), and `serve` then returns nil. Log one line when shutting down. Commit `feat(server): shut down gracefully on SIGINT and SIGTERM`.
2. `decode.go` (around line 179): the message `op must be a string` becomes `"op" must be a string`, built with `%q` like its siblings (`"a" must be a number or an operation ...`). Check every message in `decode.go` quotes field names the same way. Update the tests that assert it. Commit `fix(httpapi): quote the field name in the op type message`.
3. `decode_test.go`: `TestStringOperandMessage` (around line 109) duplicates the table row around line 65 and only adds a check of the "for example ..." suffix. Fold that check into the table test (a `wantMessage` or `wantSuffix` field on the rows that need it) and delete the separate test. Commit `test(httpapi): fold the string operand message check into the table`.
4. `calc/number.go`: `InRange` is exported but used only inside package `calc`; make it unexported (`inRange`) and update its callers and tests. Add a one-line comment next to the 16 384-byte and depth-64 limits in `httpapi/decode.go`, and next to the plain-number pattern in `calc/number.go`, naming where the frontend mirrors them (`frontend/src/calculator/keypad.ts` caps the keypad at 10 digits per number and 32 operators; `frontend/src/api/serialize.ts` checks the same number pattern). Commit `refactor(calc): unexport inRange and note the frontend mirrors`.

Rules: after each task, from `backend/`: `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass. Run `go test -cover ./...` before you start and at the end; no package's coverage may drop (`cmd/server` is about 83.8 %). Conventional Commits; end each message with a blank line and `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`. Never skip git hooks. No comments that restate code; no comments referencing decision IDs.

Reply with: your branch name (`feat-api-nits`), the commit hashes and messages, `go test -cover ./...` before and after, and anything you had to guess.
````

### 44. Frontend nits track (Sonnet in a worktree, prompt #33)

````text
You implement a small cleanup track **ui-nits** on the React 19 + TypeScript + Vite frontend of a keypad calculator. First run `git fetch -q origin && git checkout -B feat-ui-nits origin/main` in your worktree, then `cd frontend && npm ci`. Touch only files under `frontend/src/` (and `frontend/vite.config.ts` only for task 2's coverage exclude). Do not push or open PRs; do not edit `specs/`, `docs/` or the README.

Read first: `CLAUDE.md`, `frontend/src/components/Keypad.tsx`, `Keypad.test.tsx`, `Calculator.tsx`, `Calculator.test.tsx`, `Calculator.css`, `frontend/src/api/calculate.test.ts`, `frontend/src/calculator/keypad.ts`, `messages.ts`, `frontend/src/test/setup.ts`, `frontend/src/test/smoke.test.tsx`, `frontend/vite.config.ts`.

Tasks, one commit each:

1. Flaky test check. A reviewer once saw `Calculator.test.tsx` "clears the display and aborts the request when clear is pressed while pending" fail in one of three runs (before the display started showing `0` when empty; the assertion has changed since). Run `npx vitest run src/components/Calculator.test.tsx` 10 times in a loop and record the results. If any run fails, make it deterministic: await the expected state (`findBy…`, `waitFor`) instead of asserting synchronously after the click, and check the other tests that assert right after a pending request resolves or is cancelled. If all 10 pass, make no commit for this task and report the results. Commit (only if needed) `test(ui): make the cancel test deterministic`.
2. Shared fetch helpers for tests. `calculate.test.ts` and `Calculator.test.tsx` each define a `json(...)` Response builder (they differ: one sets `Content-Type`) and a never-resolving fetch that rejects on abort (`stubHangingFetch` / `abortableRequest`; the first also handles an already-aborted signal). Move one version of each into `frontend/src/test/fetch.ts`: `jsonResponse(body: unknown, status = 200)` that sets `Content-Type: application/json`, and `hangingFetch(url, init)` that rejects with an `AbortError` `DOMException` when the signal aborts, immediately if it is already aborted. Use them from both files. Make sure `src/test/**` is excluded from coverage. Commit `test(ui): share the fetch helpers`.
3. Prune. `keypad.ts` exports `MAX_DIGITS` with no importers: drop the `export`. `HINT_TOO_LONG` in `keypad.ts` is the same text as `MESSAGES.EXPRESSION_TOO_DEEP` in `messages.ts`: keep one source (import it in one direction, no import cycle); tests keep asserting the user-visible text. Delete `src/test/smoke.test.tsx` if every check in it is already covered by `Calculator.test.tsx` or `Keypad.test.tsx` (name the covering test in your reply). Commit `refactor(ui): drop unused exports and the duplicate hint`.
4. Label in Name (WCAG 2.5.3). The digit keys show `7` but their accessible name is `seven`, so a voice-control user who says "click 7" misses. Make each digit key's accessible name its visible digit (`0`…`9`); keep the descriptive names of all other keys (`add`, `square root`, `clear`, …). Update `Keypad.test.tsx`, `Calculator.test.tsx` and any helper that presses keys by name. The CSS selects the wide zero key with `button[aria-label='zero']`; select it in a way that does not depend on its accessible name (for example a `className` set from the key spec). Commit `fix(ui): name digit keys by their visible digit`.

Rules: after each task, from `frontend/`: `npm run lint`, `npx tsc -b`, `npm test`, `npm run coverage` (its thresholds must keep passing) and `npm run build` pass. Conventional Commits; end each message with a blank line and `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`. Never skip git hooks. Function components; no comments that restate code.

Reply with: your branch name (`feat-ui-nits`), the commit hashes and messages, the 10 runs' results from task 1, the `npm run coverage` summary, and anything you had to guess.
````

### 45. Review of PR #17 (Sonnet, prompt #33)

````text
You are the code reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/17 (branch `feat/api-nits`) of a take-home calculator (Go backend, stdlib only, `go 1.22` in go.mod). Read only: do not edit files, commit, push or comment on GitHub. See the change with `git fetch -q origin && git diff origin/main...origin/feat/api-nits`; read files with `git show origin/feat/api-nits:<path>`.

The PR adds graceful shutdown to `backend/cmd/server/main.go` (`run`, `serve`), quotes the field name in decode.go's `"op" must be a string` message, folds a duplicated decoder test into the table, unexports `calc.InRange`, and adds comments that the frontend mirrors some limits.

Check:
1. `serve`/`run` correctness: does an in-flight request really complete after cancellation; is every `srv.Serve` error path handled; can `serve` block forever (for example if `Shutdown` times out, or if `Serve` returns an error that is not `ErrServerClosed` after the context is cancelled); are the server timeouts (`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`) and `STATIC_DIR`/`PORT` behaviour unchanged; does the Docker image's entrypoint still work (`Dockerfile` at the repo root).
2. The new tests in `cmd/server/main_test.go`: do they prove what they claim, can they flake (timing, ports — they should listen on `127.0.0.1:0`), do they leak goroutines or listeners. Run `cd backend && go test -race -count=20 ./cmd/server/` in a worktree of the branch (`git worktree add /tmp/<unique> origin/feat/api-nits`; remove it at the end with `git worktree remove --force`).
3. That the decode message change matches `specs/001-full-stack-calculator/contracts/http-api.md` and the README on branch `origin/docs/readme-and-coverage` (anything quoting the old text?).
4. `gofmt -l .`, `go vet ./...`, `go test -cover ./...` on the branch.

Output: findings with file:line, evidence and the fix, each marked blocking or nit, and a verdict (approve / approve with nits / request changes). Under 300 words.
````

### 46. Review of PR #18 (Sonnet, prompt #33)

````text
You are the code reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/18 (branch `feat/ui-nits`) of a take-home keypad calculator (React 19 + TypeScript + Vite, Vitest + Testing Library). Read only: do not edit files, commit, push or comment on GitHub. See the change with `git fetch -q origin && git diff origin/main...origin/feat/ui-nits`; read files with `git show origin/feat/ui-nits:<path>`.

The PR renames the digit keys' accessible names from `zero`…`nine` to `0`…`9` (WCAG 2.5.3 Label in Name), styles the wide zero key by class instead of `button[aria-label='zero']`, moves the duplicated test fetch helpers into `frontend/src/test/fetch.ts`, stops exporting `MAX_DIGITS`, and gives the "Expression too long" text one source in `messages.ts`.

Check:
1. The accessible-name change: every key still has a unique, sensible name; nothing in the app, CSS or tests still depends on the old names (`git grep` the branch for `'zero'`, `'seven'`, `aria-label=` etc.); the physical keyboard mapping in `Calculator.tsx` is unaffected; the zero key still spans two columns (compare `Calculator.css` before and after). The keypad contract `specs/001-full-stack-calculator/contracts/keypad.md` says the names are "zero" to "nine": note it so the docs PR updates it.
2. The shared helpers: `hangingFetch` really rejects with an `AbortError` on abort and immediately when already aborted; the tests that used the old helpers still test the same thing (no assertion weakened, nothing that can no longer fail). One helper used to set `Content-Type: application/json; charset=utf-8` and now sets `application/json`: does any test depend on that header (look at `frontend/src/api/calculate.ts`, which may check the response's content type)?
3. The prune: no import cycle between `keypad.ts` and `messages.ts`; user-visible text unchanged.
4. Run, in a worktree of the branch (`git worktree add /tmp/<unique> origin/feat/ui-nits`, then `cd frontend && npm ci`): `npm run lint`, `npx tsc -b`, `npm test` three times, `npm run coverage`, `npm run build`. Remove the worktree at the end with `git worktree remove --force`.

Output: findings with file:line, evidence and the fix, each marked blocking or nit, and a verdict (approve / approve with nits / request changes). Under 300 words.
````

### 47. Review of PR #19 (Sonnet, prompt #35)

````text
You are the code reviewer for PR https://github.com/aoalejo/sezzle-calculator/pull/19 (branch `fix/ui-messages`) of a take-home keypad calculator (React 19 + TypeScript + Vite). Read only: do not edit files, commit, push or comment on GitHub. See the change with `git fetch -q origin && git diff origin/main...origin/fix/ui-messages` (three files: `frontend/src/components/Display.tsx`, `Display.test.tsx`, `Calculator.css`).

The bug: the result line is `white-space: nowrap; overflow-x: auto` at 2rem, and `Display.tsx` scrolls it to its end so long numbers show their last digits; error messages got the same treatment, so `Cannot divide by zero` showed as `ot divide by zero`. The fix adds a `display-message` class when a message is shown, which wraps the text at 1.25rem.

Check: the class is applied only for messages (not results, not `0`, not while pending); the CSS selector wins over `.display-result` (specificity and order); wrapped messages cannot make the page scroll horizontally or overflow the card at 375 px; the scroll-to-end effect is harmless for a wrapped message; the `aria-live`/`role="status"` semantics are unchanged; the new test can fail if the class is missing. Also check whether the open PR https://github.com/aoalejo/sezzle-calculator/pull/18 (`origin/feat/ui-nits`, which also edits `Calculator.css` and `Display`-adjacent files) will conflict textually with this one: run `git merge-tree --write-tree origin/feat/ui-nits origin/fix/ui-messages` (or a trial merge in a throwaway worktree under /tmp, removed afterwards) and report.

Output: findings with file:line, evidence and fix, each blocking or nit, and a verdict. Under 200 words.
````

### 48. `√` after a number (Sonnet in a worktree, prompt #36)

````text
You change one keypad rule in a React + TypeScript calculator. You have about 10 minutes. First run `git fetch -q origin && git checkout -B feat-ui-sqrt origin/feat/ui-nits` in your worktree, then `cd frontend && npm ci`. Touch only `frontend/src/calculator/keypad.ts`, `frontend/src/calculator/keypad.test.ts` and, if a component test needs it, `frontend/src/components/Calculator.test.tsx`. Do not push or open PRs; do not edit `specs/` or `docs/`.

Today, pressing `√` right after a number is ignored (see `keypad.ts`, the `sqrt` key handling, around line 130; a test in `keypad.test.ts` around line 179 pins that), so `1 6 √ =` shows `16`, which reads like √16 = 16. The author decided: **`√` applies to the number already typed.**
- Tokens `[…, number]` (a number being typed) become `[…, sqrt, number]`, with the same number token, still open, so a following digit keeps extending it and `⌫` behaves as it does for any `√` token (read how `⌫` removes a `sqrt` token today and keep that consistent).
- After a result is shown, `√` wraps the result the same way (the result becomes the number under the root), just as an operator after a result continues from it today. Read how operators continue from a result (`frozen` numbers) and reuse that.
- If the number is already directly preceded by `√`, follow whatever the current rules allow for consecutive prefix `√` (if `√ √ 16` can be typed today, wrapping again nests; if not, ignore the key).
- `√` still counts toward the operator cap; at the cap the key is ignored with the same hint as other operators.
- `√` with no number open behaves as today (prefix).

Tests first: update the pinned test and add table rows for: `1 6 √` → tokens show `√16` and `=` sends `root(2, 16)` (check with `toExpression` the way other tests do); a digit after the wrap extends the number; `⌫` after the wrap; `√` after a result; `√` at the operator cap. Then implement.

After the change, from `frontend/`: `npm run lint`, `npx tsc -b`, `npm test`, `npm run coverage` (thresholds pass) and `npm run build`. One commit: `feat(keypad): apply √ to the number just typed`, ending with a blank line and `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`. Never skip git hooks. No comments that restate code.

Reply with: the commit hash, the exact rules you implemented (including consecutive `√` and `⌫`), test counts, and anything you had to guess.
````

### 49. Preview after a pause (Sonnet in a worktree, prompt #37)

````text
You add one feature to a React 19 + TypeScript keypad calculator. Hard limit: about 9 minutes, so keep it small and get it green. First run `git fetch -q origin && git checkout -B feat-ui-preview origin/feat/ui-nits && git merge -q --no-edit origin/fix/ui-messages` in your worktree (the merge is clean), then `cd frontend && npm ci`. Touch only `frontend/src/components/Calculator.tsx`, `Display.tsx`, `Calculator.test.tsx`, `Display.test.tsx`. Do not touch `frontend/src/calculator/keypad.ts` (the reducer) or the API client. Do not push or open PRs.

Read first: `frontend/src/components/Calculator.tsx` (how `=` builds the expression with `toExpression`, calls `calculate` from `../api/calculate`, and uses a request id), `Display.tsx` (the result line shows `message ?? result ?? '0'`, and `<Spinner/>` plus a visually-hidden "Calculating…" while pending), `Spinner.tsx`, and the tests.

Feature (the author's decision): **while the user is typing, the result line shows the braille spinner instead of `0`, and 3 seconds after the last key the app calculates a preview of the current expression and shows it on the result line.**
- Empty display (no tokens): still `0`.
- Tokens present, state not pending, no result and no message: the result line shows `<Spinner/>` (aria-hidden, no "Calculating…" text) until a preview arrives.
- Preview: 3000 ms (`PREVIEW_DELAY_MS`) after the last change of the tokens, if `toExpression(tokens)` succeeds and contains at least one operation (not a lone number), call `calculate` with its own `AbortController`. On `ok`, show the value on the result line (same place and style as a result). On a service error, show that error's message (the same text `=` would show, via the existing message mapping). On `unavailable`, keep the spinner. If `toExpression` fails (incomplete expression), do nothing: the spinner stays.
- The preview never changes the reducer state: it lives in component state (`preview: { text: string, isMessage: boolean } | null`). Any change of the tokens clears the preview, aborts an in-flight preview request and restarts the 3 s timer. `C`, `=` and unmount also abort it and clear the timer. After `=` (pending, result, error), the existing behaviour is unchanged and takes precedence over the preview.
- The display's `display-message` class (wrapping) applies when the preview is a message.

Tests (Vitest fake timers with `userEvent.setup({ advanceTimers: vi.advanceTimersByTime })`, `fetch` mocked like the existing tests): spinner shows while typing; no request before 3 s; after 3 s of `2 + 3` a request is sent and `5` shows; typing again before 3 s sends nothing and restarts the wait; a key after a preview clears it (spinner again); an incomplete expression (`2 +`) sends nothing; a previewed `5 ÷ 0` shows "Cannot divide by zero"; `=` still works as before. Restore real timers after each test. Update existing tests that expected `0` while typing.

Checks from `frontend/`: `npm run lint`, `npx tsc -b`, `npm test`, `npm run coverage` (thresholds must pass), `npm run build`. One commit: `feat(ui): preview the result 3 s after the last key, with the spinner while typing`, ending with a blank line and `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`. Never skip git hooks. No comments that restate code.

Reply with the commit hash, test counts, and anything you had to guess. If you cannot get it green in time, reply with what is failing instead of committing.
````
