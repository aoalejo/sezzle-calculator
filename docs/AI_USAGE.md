# AI usage

How AI was used to build this project. Every prompt is logged verbatim in [`PROMPTS.md`](../PROMPTS.md); this file explains the process, what was verified by hand and what the agents got wrong.

## Tools and roles

- **Claude Code** as the main assistant, driving GitHub Spec Kit (spec → plan → tasks → implement).
- **Grill sessions** (`/grill-with-docs`) before closing the spec and the plan: the agent proposes, I decide.
- **Haiku** agents implement well-defined tasks (waves 0–2, P3, most review fixes); **Sonnet** agents implement the two P4 tracks (bounded powers and approximate results were too subtle for a junior brief) and review every PR; I review every PR that touches the API contract, error handling or number validation.
- **Parallel tracks:** each agent works in its own git worktree on its own branch; the main session integrates, runs the checks, opens the PR and starts the review.
- **Guardrails:** repo hooks block edits to secrets and to the original assignment, block force-push, `--no-verify` and `reset --hard`; gitleaks runs on every commit; formatting, `go vet`, type checking and lint run automatically.

## Timeline

Starting point: a repo template with tooling (Spec Kit, Claude Code hooks, gitleaks, Go module with a health check, Vite + React boilerplate, test setup) and agent guidance (an assignment-specific `CLAUDE.md` and a constitution draft). No feature code. All times are UTC−3.

| Stage | Start | End | Notes |
|---|---|---|---|
| Preparation (not timed) | 2026-12-02 | 2026-12-07 | Repo template prepared before the timed work: tooling, hooks, Go and Vite boilerplate, an assignment-specific `CLAUDE.md` and a constitution draft. The prompts of those sessions are not in `PROMPTS.md`. |
| Setup and constitution | 2026-12-08 02:28 | 2026-12-08 02:36 | Repo review, two grill rounds on setup and constitution, constitution ratified as v1.0.0, public repo created |
| Spec | 2026-12-08 02:36 | 2026-12-08 03:28 | Spec drafted with `/speckit-specify`, then five `/grill-with-docs` rounds (21 questions, Q11–Q31); glossary, ADR 0001 and decision log written |
| Spec review | 2026-12-08 03:29 | 2026-12-08 03:50 | Two adversarial review agents in parallel (assignment, staff engineer); 17 merged warnings; one grill round (Q32–Q37); number model switched to `math/big.Rat`; constitution amended to v1.1.0 |
| Plan | 2026-12-08 03:53 | 2026-12-08 04:04 | `/speckit-plan`: plan, research, data model, HTTP and keypad contracts, quickstart; two grill rounds (Q38–Q46) |
| Tasks and plan review | 2026-12-08 04:05 | 2026-12-08 04:27 | `/speckit-tasks` plus two adversarial plan reviews in parallel; one grill round (Q47–Q50) cut P3 and P4; tasks rewritten as 41 tasks in 12 PRs over parallel backend and frontend tracks |
| Analyze | 2026-12-08 04:28 | 2026-12-08 04:31 | `/speckit-analyze`: no critical issues; four findings fixed (a US2 scenario and an edge case contradicting Q49, an underspecified 501 stub, a drifted Result definition) |
| Implementation, P1 and P2 | 2026-12-08 04:35 | 2026-12-08 05:16 | Wave 0 (foundation): 2 Haiku agents, merged 04:43. Wave 1 from 04:45: 7 Haiku agents in parallel, one per track, then 7 Sonnet reviews and 5 Haiku fix agents in parallel; PRs #3–#9 merged 04:59–05:02. Wave 2 from 05:04: 2 Haiku agents; the integrated app was running in the browser at 05:08; PRs #10–#11 merged 05:10–05:16 |
| Author testing and UI polish | 2026-12-08 05:17 | 2026-12-08 05:34 | The author tested the app and asked for `0` on the result line until `=` and a braille spinner while calculating (PR #12) |
| P3 and P4 | 2026-12-08 05:20 | 2026-12-08 05:40 | Built on the author's decision after the required scope: 1 Haiku agent (P3) and 2 Sonnet agents (P4 backend, P4 frontend) in parallel, then 3 Sonnet reviews; PRs #13–#15 |
| Docs and final reviews | 2026-12-08 05:20 | 2026-12-08 06:18 | README, contract and decision updates, coverage thresholds and report, this file. From 05:43: Sonnet review of the docs PR; two Opus whole-code reviews in parallel (one against the assignment, one as a staff engineer); two Sonnet nit tracks (backend, frontend) and a Sonnet review per PR; fixes for the reviews' findings (PRs #17–#19); Docker image built and run. Development stopped at 06:18 to stay within the 4-hour budget. |

## Who reviewed each PR

| PR | Scope | Reviewed by |
|---|---|---|
| [#1](https://github.com/aoalejo/sezzle-calculator/pull/1) | Spec, plan, tasks, governance docs | Alejo (merged 2026-12-08 04:34) |
| [#2](https://github.com/aoalejo/sezzle-calculator/pull/2) | Foundation: shared Go and TS types, error catalog, CI (wave 0, two Haiku agents) | Sonnet (approve with nits; three should-fix applied) and Alejo (merged 2026-12-08 04:43) |
| [#3](https://github.com/aoalejo/sezzle-calculator/pull/3) | ui-shell: Display and Keypad | Sonnet (approve with nits; fixes by a Haiku agent) and Alejo (merged 05:02) |
| [#4](https://github.com/aoalejo/sezzle-calculator/pull/4) | api-calc: exact evaluation and formatting | Sonnet (approve with nits; test gaps filled by a Haiku agent) and Alejo (merged 05:01) |
| [#5](https://github.com/aoalejo/sezzle-calculator/pull/5) | api-skeleton: router, recover middleware, server | Sonnet (request changes: HTML redirects on unclean paths; fixed by the main session) and Alejo (merged 05:01) |
| [#6](https://github.com/aoalejo/sezzle-calculator/pull/6) | api-decoder: strict reading and decoding | Sonnet (approve with nits; fixes by a Haiku agent) and Alejo (merged 05:00) |
| [#7](https://github.com/aoalejo/sezzle-calculator/pull/7) | ui-client: serializer and API client | Sonnet (approve with nits; fixes by a Haiku agent) and Alejo (merged 05:00) |
| [#8](https://github.com/aoalejo/sezzle-calculator/pull/8) | ui-expression: tree builder and messages | Sonnet (raised a trailing-point concern already handled by the serializer; documented) and Alejo (merged 04:59) |
| [#9](https://github.com/aoalejo/sezzle-calculator/pull/9) | ui-keypad: keypad reducer | Sonnet (approve with nits; a contract deviation on `±` fixed by a Haiku agent) and Alejo (merged 04:59) |
| [#10](https://github.com/aoalejo/sezzle-calculator/pull/10) | api-calculate: the endpoint and the error catalog over HTTP | Sonnet (approve with nits; `Allow` check added) and Alejo (merged 05:10) |
| [#11](https://github.com/aoalejo/sezzle-calculator/pull/11) | ui-calculator: composition, keyboard, styles | Sonnet (approve with nits; long lines scrolled to the end, keyboard hardened) and Alejo (merged 05:16) |
| [#12](https://github.com/aoalejo/sezzle-calculator/pull/12) | Display: `0` until `=`, reserved heights, braille spinner (author's requests) | Sonnet (approve with nits; test added) and Alejo (merged 05:34) |
| [#13](https://github.com/aoalejo/sezzle-calculator/pull/13) | P3: static files from Go, Dockerfile, compose | Sonnet (approve with nits; JSON 405 on static paths added) and Alejo (merged 05:34) |
| [#14](https://github.com/aoalejo/sezzle-calculator/pull/14) | P4 frontend: keys, prefix `√`, grouping | Sonnet (approve with nits; conflict with #12 resolved, expression helper extracted) and Alejo (merged 05:37) |
| [#15](https://github.com/aoalejo/sezzle-calculator/pull/15) | P4 backend: power, root, percentage with bounded work | Sonnet (approve with nits; long perfect squares made exact) and Alejo (merged 05:35) |
| [#16](https://github.com/aoalejo/sezzle-calculator/pull/16) | Docs: README, coverage report, contracts, process records | Sonnet (no blocking findings; stale P3/P4 scope lines and PR references fixed) and Alejo (merged 05:48, before the last doc commits) |
| [#21](https://github.com/aoalejo/sezzle-calculator/pull/21) | Docs follow-up: the commits pushed to the docs branch after #16 was merged (final reviews, Q51–Q53, preview, briefs 40–49, prompts 35–40) | Alejo |
| [#22](https://github.com/aoalejo/sezzle-calculator/pull/22) | Docs: coverage report regenerated on the final `main`, last prompt | Alejo |
| [#23](https://github.com/aoalejo/sezzle-calculator/pull/23) | Docs: budget wording, "Why these limits", two more known limitations, `− 2 ^ 2` assumption | Alejo |
| [#17](https://github.com/aoalejo/sezzle-calculator/pull/17) | Backend: bounded exact values, graceful shutdown, pruning | Sonnet (approve with nits; 8 s shutdown under Docker's 10 s, test cleanup); the bounded-values fix from the staff review and Alejo |
| [#18](https://github.com/aoalejo/sezzle-calculator/pull/18) | Frontend: `√` after a number, digit keys named by their digit, shared test helpers | Sonnet (approve with nits) and Alejo |
| [#19](https://github.com/aoalejo/sezzle-calculator/pull/19) | Frontend: error messages wrap instead of being cut off | Sonnet (approve) and Alejo |
| [#20](https://github.com/aoalejo/sezzle-calculator/pull/20) | Frontend: preview 3 s after the last key, spinner while typing | Sonnet and Alejo |

## What I verified by hand

- I answered every grill question (Q1–Q50) and reviewed and merged every PR; I reviewed #1, #2, #4–#6, #10 and #15 for contract, errors and numbers.
- I tested the integrated app in the browser and asked for three changes, all made: `0` on the result line until `=`, no jump when the result line empties, and a retro braille spinner while calculating.
- The main session ran every quickstart row against the real Go server in the browser (P1, P2 and P4, keyboard and on-screen keys, 375 px) and every `curl` example in the README.
- Docker: `docker compose build` from `main` (`6cb21ad`) builds a 15.8 MB image (9 min 20 s with a cold cache). Running it on port 18080: `/api/health` answers `{"status":"ok"}`, `/` serves the UI as `text/html`, `1 + 2 × 5` returns `11` and `√16` returns `4`, a `POST /` gets a JSON 405, an unknown API path a JSON 404; the process runs as `nonroot`.

## Agent mistakes caught

| What the agent did | How it was caught | Fix |
|---|---|---|
| Spec promised "16 significant digits" for inexact steps, but the chosen library rounds division and square root to 16 decimal places, so `0.000000001 ÷ 3` keeps only 7 digits | Adversarial staff-engineer review agent, before the plan | Switched to exact `math/big.Rat` with one rounding at output (ADR 0001 rewritten) |
| ADR 0001 claimed the 10^100 bound stops a power or a chain of multiplications from exhausting the server; `0.5 ^ 2000000000` is tiny, passes the bound, and builds a coefficient of about 1.4 billion digits | Both adversarial review agents | Range checked at every step, a power's work estimated before computing, and the claim removed from ADR 0001 |
| FR-006 required every error to be JSON, but Go's `ServeMux` answers 404 and 405 in plain text | Both review agents; confirmed with a scratch program on Go 1.27.4 | Plan handles 404, 405, 413 and panics explicitly |
| The main session pushed the review-fix branches with `git push origin fix-$pair:feat/$pair` in zsh, where `$pair:f…` was read as a modifier; the pushes failed and the loop then deleted the local branches | The push output ("src refspec fix-at/… does not match") | Pushed the five commits by hash with braced variables; nothing was lost (the commits were still in the object store) |
| The api-skeleton track used `http.ServeMux`, which answers `//api/health` and `/api/../x` with an HTML 307 redirect, breaking the JSON-only contract; its own tests passed | Sonnet review of PR #5 | The router switches on the exact path |
| The ui-keypad track let `±` turn `0.` into `-0.`, contradicting the contract's digit rule, and pinned it with a test | Sonnet review of PR #9 | Gated on the digit count; test flipped |
| The ui-calculator track left long expressions scrolled to their start, so the digit just typed was out of view | Sonnet review of PR #11 | The display scrolls each line to its end |
| The P3 track served `POST /` and `DELETE /index.html` from the file server with 200 | Sonnet review of PR #13 | Other methods on static paths get a JSON 405 |
| The P4 backend track printed `√(1234567890123456789²)` as an approximate `1234567890000000000`, because perfect roots were only detected within 15 digits | Sonnet review of PR #15 | Square roots of perfect squares found with `big.Int.Sqrt` |
| `docs/AI_USAGE.md` described the starting point as "tooling only", but the template also had an assignment-specific `CLAUDE.md` and a constitution draft | Adversarial assignment review agent | Wording corrected |
| Research R3 claimed "no request can make the server do unbounded work"; exact powers of 99-digit bases took over 25 s inside a 1.4 KB body | Adversarial staff-engineer plan review (measured) | P4 deferred; when it was built (PR #15), every power's size is estimated before computing and exact powers are capped (exponent ≤ 1000 within 4096 bits) |
| The planned streaming decoder made the error depend on token order (a 20 KB body could get 400 instead of 413) | Adversarial staff-engineer plan review (measured) | Read with a limit, then `json.Valid`, then the walk (research R1) |
| The contract's `curl` examples used `-s` while promising status codes, and inline `#` comments that break on macOS zsh | Adversarial plan review against the assignment | Examples print the status with `-w` and list expected output in a table |
| The keypad plan let Enter on a focused button both click it and send `=`, and gave no way to type a negative number on a physical keyboard | Both plan reviews | Enter/Space left to the browser on buttons; `−` starts a negative number (Q49) |
| The per-power exact budget (4096 bits) did not bound products of powers: a 14.6 KB request took 4.6 s and returned 151 KB | Opus staff-engineer review of the whole code (measured, profiled) | Every value over 4096 bits is rounded to 256 bits; 12 ms (PR #17) |
| Error messages were scrolled like numbers, so `5 ÷ 0 =` showed "ot divide by zero"; the browser check had only read the text | Opus review against the assignment (in the browser) | Messages wrap at a smaller size (PR #19), checked at 375 px |
| `√` after a number was silently ignored, so `1 6 √ =` showed `16` | Opus review against the assignment | `√` applies to the number (PR #18) |
| The late-response component test passed even without the request-id check | Opus staff-engineer review (mutation) | The stale answer now arrives while the new request is pending (PR #18) |
