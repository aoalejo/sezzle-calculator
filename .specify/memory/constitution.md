# Full-Stack Calculator Constitution

## Core Principles

### I. Correctness before features (NON-NEGOTIABLE)
The assignment asks for ~2–4 hours and to "prioritize correctness, clarity, and maintainability over
extra features". The four basic operations, input validation and edge cases (division by zero,
invalid data, results that cannot be represented) come first and MUST be fully tested.

Hard stop: the required scope (basic operations, validation, tests, README, `PROMPTS.md`) is
finished before anything else. Docker and then the optional operations (power, roots including
square root, percentage) are added only if they fit within the 4-hour budget. Anything else goes to
"Next steps" in the README, never to the code.

### II. The backend is the source of truth
All arithmetic happens in the Go API; the frontend never computes results. The backend validates
every input and returns a consistent JSON contract for both success and errors. The frontend
validates only for user experience (fast feedback), never as the only guard.

### III. One explicit API contract
The contract is defined in the plan before any code: endpoints, request and response shapes, error
codes and HTTP statuses, with examples. Every error response has the same shape, and the status
code distinguishes a malformed request from a well-formed one that cannot be computed. The concrete
shapes, codes and number handling are decided in the spec and plan, not here. The README documents
the contract with `curl` examples.

### IV. Small, idiomatic, testable units
- Go: standard library first (`net/http`, `encoding/json`, `math/big`). Pure calculation functions in
  their own package, separate from HTTP handlers. Table-driven tests. `gofmt` and `go vet` clean.
- React: TypeScript strict, function components and hooks, a typed API client isolated from
  components, no global state library. Tests with Vitest and Testing Library, testing behavior from
  the user's point of view.

### V. Tests and coverage are deliverables
Unit tests cover the calculation package (every operation and edge case), the HTTP handlers (status
codes and JSON bodies) and the frontend (validation, successful result, API error shown to the user,
loading state). Coverage reports are generated for both layers (`go test -coverprofile`,
`vitest --coverage`) and summarized in the README.

### VI. Transparent AI usage
Every prompt given to the AI assistant is appended verbatim to `PROMPTS.md`, as the assignment
requires. Generated code is reviewed and tested before it is committed.

### VII. Readable history
Conventional Commits in English (`feat(api): …`, `test(calc): …`, `docs(readme): …`), one logical
change per commit, tests passing at every commit.

### VIII. Human-owned decisions
The AI assistant proposes; the human author decides. Every architecture decision is put to the
author with the assistant's recommendation and the alternative it rejects, and is recorded only
after the author answers. The author reviews every pull request that touches the API contract,
error handling or number validation.

## Technical constraints

- Backend: Go, language version 1.22 or newer (`backend/`, module
  `github.com/aoalejo/sezzle-calculator/backend`). Default port 8080.
- Frontend: React 19 + TypeScript + Vite (`frontend/`), Vitest + Testing Library. Dev proxy
  `/api` → `http://localhost:8080`.
- Invalid numeric input and results that cannot be represented are rejected with a clear error.
  Number precision and rounding rules are documented in the README.

## Workflow

Spec-Driven Development with Spec Kit: `/speckit-specify` → `/grill-with-docs` (replaces
`/speckit-clarify`) → `/speckit-plan` → `/speckit-tasks` → `/speckit-analyze` →
`/speckit-implement`. The author approves each step before the next one starts. Definition of Done
for each task: code formatted and linted, tests green, prompt logged, commit made.

## Governance

This constitution overrides any other practice in the repo. If a task contradicts it, fix the task.
Every plan passes the Constitution Check before implementation; a justified exception goes in the
plan's Complexity Tracking table.

Amendments need the author's approval, a one-line reason in `docs/DECISIONS.md` and a version bump:
MAJOR when a principle is removed or redefined, MINOR when one is added or materially expanded,
PATCH for wording.

**Version**: 1.1.0 | **Ratified**: 2026-12-08 | **Last Amended**: 2026-12-08
