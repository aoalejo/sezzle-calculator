# AI usage

How AI was used to build this project. Every prompt is logged verbatim in [`PROMPTS.md`](../PROMPTS.md); this file explains the process, what was verified by hand and what the agents got wrong.

## Tools and roles

- **Claude Code** as the main assistant, driving GitHub Spec Kit (spec → plan → tasks → implement).
- **Grill sessions** (`/grill-with-docs`) before closing the spec and the plan: the agent proposes, I decide.
- **Haiku** agents implement well-defined tasks; a **Sonnet** agent reviews each PR; I review every PR that touches the API contract, error handling or number validation.
- **Guardrails:** repo hooks block edits to secrets and to the original assignment, block force-push, `--no-verify` and `reset --hard`; gitleaks runs on every commit; formatting, `go vet`, type checking and lint run automatically.

## Timeline

Starting point: a repo template with tooling only (Spec Kit, Claude Code hooks, gitleaks, Go module with a health check, Vite + React boilerplate, test setup). No feature code. All times are UTC−3.

| Stage | Start | End | Notes |
|---|---|---|---|
| Setup and constitution | 2026-12-08 02:28 | 2026-12-08 02:36 | Repo review, two grill rounds on setup and constitution, constitution ratified as v1.0.0, public repo created |
| Spec | 2026-12-08 02:36 | 2026-12-08 03:28 | Spec drafted with `/speckit-specify`, then five `/grill-with-docs` rounds (21 questions, Q11–Q31); glossary, ADR 0001 and decision log written |
| Plan | | | |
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
