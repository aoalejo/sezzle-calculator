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
