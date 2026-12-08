# AI usage

How AI was used to build this project. Every prompt is logged verbatim in [`PROMPTS.md`](../PROMPTS.md); this file explains the process, what was verified by hand and what the agents got wrong.

## Tools and roles

- **Claude Code** as the main assistant, driving GitHub Spec Kit (spec → plan → tasks → implement).
- **Grill sessions** (`/grill-with-docs`) before closing the spec and the plan: the agent proposes, I decide.
- **Haiku** agents implement well-defined tasks; a **Sonnet** agent reviews each PR; I review every PR that touches the API contract, error handling or number validation.
- **Guardrails:** repo hooks block edits to secrets and to the original assignment, block force-push, `--no-verify` and `reset --hard`; gitleaks runs on every commit; formatting, `go vet`, type checking and lint run automatically.

## Timeline

Starting point: a repo template with tooling (Spec Kit, Claude Code hooks, gitleaks, Go module with a health check, Vite + React boilerplate, test setup) and agent guidance (an assignment-specific `CLAUDE.md` and a constitution draft). No feature code. All times are UTC−3.

| Stage | Start | End | Notes |
|---|---|---|---|
| Preparation (not timed) | 2026-12-02 | 2026-12-07 | Repo template prepared before the timed work: tooling, hooks, Go and Vite boilerplate, an assignment-specific `CLAUDE.md` and a constitution draft. The prompts of those sessions are not in `PROMPTS.md`. |
| Setup and constitution | 2026-12-08 02:28 | 2026-12-08 02:36 | Repo review, two grill rounds on setup and constitution, constitution ratified as v1.0.0, public repo created |
| Spec | 2026-12-08 02:36 | 2026-12-08 03:28 | Spec drafted with `/speckit-specify`, then five `/grill-with-docs` rounds (21 questions, Q11–Q31); glossary, ADR 0001 and decision log written |
| Spec review | 2026-12-08 03:29 | 2026-12-08 03:50 | Two adversarial review agents in parallel (assignment, staff engineer); 17 merged warnings; one grill round (Q32–Q37); number model switched to `math/big.Rat`; constitution amended to v1.1.0 |
| Plan | 2026-12-08 03:53 | 2026-12-08 04:03 | `/speckit-plan`: plan, research, data model, HTTP and keypad contracts, quickstart; one grill round (Q38–Q45) |
| Tasks | | | |
| Implementation | | | |
| Docs and submission | | | |

## Who reviewed each PR

| PR | Scope | Reviewed by |
|---|---|---|

## What I verified by hand

## Agent mistakes caught

| What the agent did | How it was caught | Fix |
|---|---|---|
| Spec promised "16 significant digits" for inexact steps, but the chosen library rounds division and square root to 16 decimal places, so `0.000000001 ÷ 3` keeps only 7 digits | Adversarial staff-engineer review agent, before the plan | Switched to exact `math/big.Rat` with one rounding at output (ADR 0001 rewritten) |
| ADR 0001 claimed the 10^100 bound stops a power or a chain of multiplications from exhausting the server; `0.5 ^ 2000000000` is tiny, passes the bound, and builds a coefficient of about 1.4 billion digits | Both adversarial review agents | Range checked at every step, a power's work estimated before computing, and the claim removed from ADR 0001 |
| FR-006 required every error to be JSON, but Go's `ServeMux` answers 404 and 405 in plain text | Both review agents; confirmed with a scratch program on Go 1.27.4 | Plan handles 404, 405, 413 and panics explicitly |
| `docs/AI_USAGE.md` described the starting point as "tooling only", but the template also had an assignment-specific `CLAUDE.md` and a constitution draft | Adversarial assignment review agent | Wording corrected |
