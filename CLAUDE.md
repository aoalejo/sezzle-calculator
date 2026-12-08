# CLAUDE.md · Full-stack calculator (Sezzle technical assessment)

Guide for Claude Code in this repo. Read it fully before writing code. The user speaks Spanish; answer in Spanish, but keep code, commits and docs in English (the reviewers are a US team).

## What this is

Technical assessment for Sezzle: a **full-stack calculator** with a **React + TypeScript frontend** and a **Go REST backend**. The frontend calls the API for every operation.

- **Full assignment:** `challenge/ASSIGNMENT.md` (source of truth for scope).
- **Non-negotiable principles:** `.specify/memory/constitution.md`.
- **Time budget:** ~2–4 hours. **Deadline: today, Tuesday Dec 8, 2026; submit by 13:00 (UTC−3).**
- **Graded on:** correctness, clarity, maintainability, tests and coverage, documentation, and **the prompts used** (they must be shared).

## Prompt logging (required by the assignment)

After every user request in this repo, append a row to `PROMPTS.md` with the prompt **verbatim**, the stage (spec, plan, tasks, implement, review, docs) and a one-line outcome plus how it was verified. Do this in the same turn, before finishing. Never paraphrase the user's prompt and never include secrets or personal data.

## How we work: Spec Kit + grill-with-docs

**Alejo validates every architecture decision.** The agent proposes (its recommendation plus the alternative it rejects) and waits for the answer; it never records a decision as made in the spec, plan, an ADR or the code. Defaults the agent takes in a spec are pending proposals until the next grill.

No feature code without spec, plan and tasks:

1. `/speckit-constitution`: already written. Change it only if a principle changes (and log why in `docs/DECISIONS.md`).
2. `/speckit-specify`: one feature, "full-stack calculator", from `challenge/ASSIGNMENT.md`. Prioritized stories: P1 basic operations end to end, P2 validation and errors, P3 optional operations, P4 Docker. Explicit **out of scope** section (history, keyboard-only expression parsing, auth, persistence).
3. `/grill-with-docs` on the spec (replaces `/speckit-clarify`): short rounds, one numbered question per decision with the agent's recommendation. Alejo's answers go into the spec right away. Keep it to the decisions that matter (API shape, error contract, number handling, percentage semantics, UI shape); this is a 2–4 h assignment.
4. `/speckit-plan`: API contract (endpoints, JSON shapes, error codes, HTTP statuses, examples), package layout, frontend component tree, test plan, coverage targets. Every architecture decision goes through `/grill-with-docs` before the plan is closed.
5. `/speckit-tasks`: small tasks (≤ 30 min), ordered so the app works end to end as early as possible.
6. `/speckit-analyze`: consistency check before implementing.
7. `/speckit-implement`: task by task, tests first where practical, one commit per task.

Never move to the next Spec Kit command without Alejo's explicit OK.

Grill skills come from [mattpocock/skills](https://github.com/mattpocock/skills) (MIT, pinned at commit `447ca70`): `grill-with-docs` just calls `grilling` (the interview) and `domain-modeling` (glossary and ADRs). In this repo the glossary lives in `docs/GLOSSARY.md` (not `CONTEXT.md`) and ADRs in `docs/adr/`, linked from `docs/DECISIONS.md`.

## Implementation with agents

- Each task in `tasks.md` must be defined well enough for a Haiku agent to implement it without guessing: use case, verifiable success criterion, files touched, estimated size.
- A Sonnet agent reviews each PR. **Alejo reviews every PR that touches the API contract, error handling or number validation.** Record who reviewed each PR (Alejo, Sonnet, or both) in `docs/AI_USAGE.md` at the moment it is merged, so the docs never contradict each other.
- Small iterations: each PR under 400 changed lines (excluding lockfiles and generated coverage).
- Branches and PRs: one PR for spec, plan and tasks (`docs/spec-full-stack-calculator`), then one PR per user story (`feat/p1-basic-operations`, `feat/p2-validation-errors`, `feat/p3-optional-operations`, `chore/p4-docker`), each cut from `main` and merged back into it. One commit per task inside each PR. If a story goes over 400 lines, split it into a backend PR and a frontend PR. Spec Kit tracks the active feature in `.specify/feature.json` (local, git-ignored), so branch names are free.

## Timebox and scope

- **Hard stop when the required scope is done:** basic operations + validation + tests + README + PROMPTS. Then, in order, optional operations and Docker, only if they fit within the 4 h budget. Anything else goes to "Next steps" in the README, never to the code.
- Keep an honest timeline in `docs/AI_USAGE.md` (start/end of each stage, wall-clock time, how many agents ran in parallel). Count from the first spec work, not from the first commit.
- No decision-log noise: `docs/DECISIONS.md` only records decisions a reviewer would ask about (API shape, error codes, float handling, percentage, tooling). Code comments must not reference decision IDs.
- Before each merge, prune generated code: no duplicated guards, no unused types, no string keys re-parsed in several places.

## Layout and commands

```
backend/                 Go module (github.com/aoalejo/sezzle-calculator/backend)
  cmd/server/            main: HTTP server wiring (health check already there)
  internal/calc/         pure calculation functions + table-driven tests (to create)
  internal/httpapi/      handlers, request/response types, error mapping + tests (to create)
frontend/                React 19 + TypeScript + Vite
  src/api/               typed API client (to create)
  src/components/        calculator UI (to create)
  src/test/setup.ts      Testing Library matchers
challenge/               original assignment (git-ignored)
docs/DECISIONS.md        decision log
docs/AI_USAGE.md         how AI was used, who reviewed what, honest timeline
docs/GLOSSARY.md         domain terms (created by domain-modeling when needed)
docs/adr/                ADRs (created by domain-modeling when needed)
PROMPTS.md               prompt log (deliverable)
.githooks/pre-commit     gitleaks on staged changes (core.hooksPath is set locally)
.claude/settings.json    hooks: block secrets/assignment edits and risky git; gofmt/eslint --fix on edit; vet, tsc and lint on stop
```

Previews (`.claude/launch.json`): `backend` on 8080 and `frontend` on 5173.

Backend (from `backend/`):
- `go run ./cmd/server` (port 8080, `PORT` overrides)
- `go test ./...` · `go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out`
- `gofmt -l .` must print nothing · `go vet ./...`

Frontend (from `frontend/`):
- `npm run dev` (Vite on 5173; `/api` is proxied to the Go server on 8080)
- `npm test` · `npm run coverage` · `npm run lint` · `npm run build`

Optional at the end: `Dockerfile`(s) and `docker-compose.yml` so `docker compose up` serves both.

## Design (settled in the spec grill)

Source of truth: `specs/001-full-stack-calculator/spec.md`, `docs/DECISIONS.md` and `docs/adr/`. Summary:

- **API:** one calculation endpoint (path fixed in the plan) receiving `{"expression": E}`, where `E` is a decimal string or `{"op": "...", "a": E, "b": E}`; returns `{"result": "..."}`. Operations: `add`, `subtract`, `multiply`, `divide`; P3 adds `power`, `root` (`ᵃ√b`) and `percentage` (`a % of b`). Fixed arity of two; strict about unknown fields and shapes at any depth; depth ≤ 64, body ≤ 16 KB.
- **Errors:** always `{"error": {"code": "...", "message": "..."}}`. 400 invalid request; 422 uncomputable calculation; 405 wrong method; 413 body too large; 500 generic.
- **Numbers:** `shopspring/decimal`, numbers as plain decimal strings (checked before parsing, since the library also accepts exponents); inexact steps with 16 significant digits, inexact results rounded to 10, exact results in full; |x| < 10^100. Check the divisor before dividing (the library panics on zero).
- **Frontend:** calculator keypad (`0–9 . ± + − × ÷ = C ⌫`), standard precedence without parentheses, continue from the previous result, two-line display, keypad disabled while loading, errors in the display with `aria-live`, works at 375 px.
- **Testing:** Go table-driven tests for the evaluator and `httptest` for handlers; Vitest + Testing Library for the keypad (expression building, success, API error, loading). Mock `fetch` at the API-client boundary.

## Git

- Main branch `main`. Spec Kit may create a feature branch; merge it into `main` at the end.
- Conventional Commits in English, imperative: `feat(calc): add division with zero check`, `test(api): cover invalid payloads`, `docs(readme): add curl examples`.
- One commit per task, tests green at every commit. No "wip" or "final" commits.

## Definition of done (before submitting)

- [ ] Basic operations work end to end in the browser; optional ones if done.
- [ ] Division by zero, invalid input and unknown operation return clear JSON errors and show in the UI.
- [ ] Go and frontend tests green; coverage reports generated and summarized in the README.
- [ ] `gofmt`, `go vet`, `npm run lint`, `npm run build` clean.
- [ ] README: setup, how to run each part, `curl` examples, design decisions and assumptions, coverage, AI usage and link to `PROMPTS.md`.
- [ ] `PROMPTS.md` complete.
- [ ] `docs/AI_USAGE.md` complete: timeline, who reviewed each PR, agent mistakes caught. Consistent with the PRs and the README.
- [ ] Optional: `docker compose up` works.
- [ ] Repo pushed; link submitted through the Greenhouse form in the email.

## Don'ts

- Don't add features outside the assignment before the required scope is done and tested.
- Don't compute results in the frontend.
- Don't commit `challenge/` or coverage artifacts.
