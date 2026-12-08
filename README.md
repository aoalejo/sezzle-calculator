# Full-Stack Calculator

A keypad calculator: a React + TypeScript frontend builds the expression you type and a Go REST API
evaluates it with **exact rational arithmetic**, so `0.1 + 0.2 = 0.3`, `1 ÷ 3 × 3 = 1` and
`1 − 1 ÷ 3 × 3 = 0`. It supports `+ − × ÷` with standard precedence, and the optional
exponentiation, square root (and any whole-degree root) and percentage.

## Run it

**With Docker** (only Docker needed):

```bash
docker compose up --build
```

Then open http://localhost:8080. One image serves the UI and the API on the same origin.

**For development** (Go 1.22+ and Node 22+). API on port 8080:

```bash
cd backend && go run ./cmd/server
```

UI on http://localhost:5173 (Vite proxies `/api` to port 8080):

```bash
cd frontend && npm install && npm run dev
```

## Use it

Tap the keys or type on the keyboard: digits, `.`, `+ - * /` (`x` also multiplies), `^`, `%`,
Enter or `=`, Backspace, Escape to clear. `−` with no number open starts a negative number
(`3 × − 2 = -6`); `±` toggles the sign of the number being typed. After a result, an operator
continues from it. While you type, a braille spinner runs on the result line; 3 s after your last key the
app previews the result there (you can keep typing; `=` finishes the expression). While an `=` request
is pending only `C` works (it cancels).

| Assignment operation | Key | API `op` |
|---|---|---|
| Addition, subtraction, multiplication, division | `+ − × ÷` | `add`, `subtract`, `multiply`, `divide` |
| Exponentiation | `^` (groups from the right: `2 ^ 3 ^ 2 = 512`) | `power` |
| Square root | `√` (prefix: `√16`); any whole-degree root with `ˣ√` (`3 ˣ√ 8 = 2`) | `root` with `a = 2` |
| Percentage | `% of` (`15 % of 200 = 30`) | `percentage` |

Precedence: `^ ˣ√` before `× ÷ % of` before `+ −`; no parentheses. Errors appear on the display
and keep the expression so you can fix it.

## API

`POST /api/v1/calculate` with `{"expression": E}`, where `E` is a JSON number in plain notation or
`{"op": "...", "a": E, "b": E}`. The result is a decimal string: `{"result": "11"}`. `GET /api/health`
answers `{"status":"ok"}`. Full contract: [`contracts/http-api.md`](specs/001-full-stack-calculator/contracts/http-api.md).

```bash
curl -s -w '\n%{http_code}\n' -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "add", "a": 1, "b": {"op": "multiply", "a": 2, "b": 5}}}'
```

```bash
curl -s -w '\n%{http_code}\n' -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "add", "a": 0.1, "b": 0.2}}'
```

```bash
curl -s -w '\n%{http_code}\n' -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "root", "a": 2, "b": 2}}'
```

```bash
curl -s -w '\n%{http_code}\n' -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "divide", "a": 5, "b": 0}}'
```

```bash
curl -s -w '\n%{http_code}\n' -X POST localhost:8080/api/v1/calculate -d '{"expression": {"op": "add", "a": "2", "b": 3}}'
```

| # | Body | Status |
|---|---|---|
| 1 | `{"result":"11"}` | 200 |
| 2 | `{"result":"0.3"}` | 200 |
| 3 | `{"result":"1.414213562"}` | 200 |
| 4 | `{"error":{"code":"DIVISION_BY_ZERO","message":"divide: division by zero"}}` | 422 |
| 5 | `{"error":{"code":"INVALID_EXPRESSION","message":"\"a\" must be a number or an operation, for example {\"expression\": {\"op\": \"add\", \"a\": 1, \"b\": 2}}"}}` | 400 |

Every error is `{"error": {"code", "message"}}`: **400** for an invalid request (malformed JSON,
wrong shape, unknown operation, a number with an exponent or out of range, depth over 64), **422**
for a well-formed calculation with no representable answer (division by zero, no real root, invalid
root degree, result out of range), **404**, **405** with `Allow`, **413** over 16 KB, **500** without
details. The whole tree is validated before anything is evaluated.

## Design decisions

The reasoning, with the alternatives rejected, is in [`docs/DECISIONS.md`](docs/DECISIONS.md) and
[ADR 0001](docs/adr/0001-exact-rational-arithmetic.md). In short:

- **One endpoint, a recursive expression tree.** The keypad builds the tree with precedence; the
  backend validates and computes everything (the frontend never does arithmetic).
- **Exact rationals (`math/big.Rat`) and one rounding at the end.** A terminating decimal is
  returned in full; a non-terminating one with 10 significant digits. Operands arrive as JSON
  numbers read from the raw text; results leave as strings so JavaScript never rounds them.
- **Bounded work.** Every request inside the limits below takes milliseconds; see "Why these limits".
- **Strict decoding.** A token-by-token JSON walk rejects unknown, duplicated or wrongly cased
  fields, `null`, strings as numbers and trailing data, with a code per problem.
- **A keypad, not a form,** with a pure reducer and table tests for every transition
  ([`contracts/keypad.md`](specs/001-full-stack-calculator/contracts/keypad.md)).

### Why these limits

| Limit | Where | Guards against |
|---|---|---|
| Body ≤ 16 KB (413 above) | API | Memory and parsing time per request: the body is read with a limit before any JSON is parsed. |
| Nesting depth ≤ 64 | API | Unbounded recursion in the decoder and the evaluator. The keypad's 32-operator cap stays well below it. |
| Every value 0 or between 10^-100 and 10^100, at every step | API | Numbers too large or too small to print in plain notation; lets powers be rejected from an estimate before computing (`10 ^ 1000` is never computed). |
| 4096 bits per exact value, then rounded to 256 bits | API | CPU from chained exact operations: each multiplication normalises with a GCD whose cost grows with operand size. 248 chained powers took 5 s before this cap and 12 ms after. |
| 10 significant digits | API output | Non-terminating values (`1 ÷ 3`) and `float64` results need a cutoff; 10 digits is what a pocket calculator shows. |
| 10 digits per number, 32 operators | Keypad | Keeps anything typed far inside the API limits. |

## Assumptions

Single anonymous user, nothing stored; English UI; a modern browser. The 400/422 split, the
percentage meaning (`a % of b`) and the root operand order (`a` is the degree, as typed) are
documented choices. `− 2 ^ 2` is `4`: the `−` that starts a number belongs to it, as the display
shows (`-2 ^ 2`); type `0 − 2 ^ 2` for `-4`.

## Known limitations

- Continuing from a rounded result reuses the 10 digits shown: `1 ÷ 3 =` then `× 3 =` gives
  `0.9999999999` (inside one expression, `1 ÷ 3 × 3` is exactly `1`).
- Roots and non-integer powers use `float64`; their results are always shown with 10 significant
  digits (large ones end in zeros, `10 ^ 17.5` → `316227766000000000`), and a later cancellation can
  show a tiny leftover (`√2 × √2 − 2`).
- Large non-terminating results look like a 10-digit calculator: `9999999999 ÷ 7` → `1428571428`.
- Exact results are printed in full, so a tiny terminating value can be long: `2 ^ -332` returns a
  334-character decimal (the display scrolls to its end).
- While an expression is incomplete (`2 +`), the result line keeps the spinner although nothing is
  being calculated: it is waiting for the next number, but it can read as loading.
- No parentheses and no scientific notation.

## Tests and coverage

```bash
cd backend && go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out
```

```bash
cd frontend && npm run coverage
```

Go: table-driven tests for every operation, rounding edge and error, `httptest` for every status
code. Frontend: Vitest + Testing Library from the user's side with a mocked `fetch`, plus a table
test for every keypad transition. CI runs format, vet, tests with coverage, lint and build on every
pull request. On the final `main`: Go 94.6 % of statements (`calc` 98.3 %, `httpapi` 94.2 %);
frontend 304 tests, 100 % lines and 97.45 % branches. Full report: [`docs/COVERAGE.md`](docs/COVERAGE.md).

## Next steps

- An "Ans" memory that keeps the full result for continued calculations, and carrying the
  "approximate" flag across requests.
- Snapping float noise after roots to zero.
- Accessibility polish: `role="alert"` for errors and a live region for the expression, without
  making screen readers announce the same text twice.
- Exact cube and higher roots of large perfect powers (today only square roots are exact for them),
  an operation name on the out-of-range error from the final rounding, and a JSON 404 for unknown
  non-API paths when the UI is served from Go.
- Parentheses.
- A retro pocket-calculator look (CSS only).

## Project structure

```text
backend/cmd/server        server wiring, timeouts, static files for Docker
backend/internal/calc     expression types, exact evaluation, formatting (no HTTP)
backend/internal/httpapi  reading, strict decoding, routing, error catalog
frontend/src/api          request serializer and API client
frontend/src/calculator   tokens, keypad reducer, expression builder, messages
frontend/src/components   Calculator, Display, Keypad, Spinner
specs/001-full-stack-calculator  spec, plan, research, contracts, tasks
```

## How it was built (AI usage)

Built with Claude Code using spec-driven development (GitHub Spec Kit): spec → plan → tasks →
implementation, with every design decision put to the author in `/grill-with-docs` rounds and four
adversarial reviews (two of the spec, two of the plan) before any code. Implementation ran in
parallel tracks: Haiku and Sonnet agents in separate git worktrees, one PR per track, each reviewed
by a Sonnet agent and, for the API contract, errors and numbers, by the author. Before submission,
two Opus agents reviewed the whole code, one against the assignment and one as a staff engineer;
their findings (a CPU-heavy request, error messages cut off in the browser) were fixed.

- Every prompt, verbatim: [`PROMPTS.md`](PROMPTS.md)
- Every brief given to a subagent: [`docs/AGENT_BRIEFS.md`](docs/AGENT_BRIEFS.md)
- Timeline, who reviewed each PR, what the agents got wrong: [`docs/AI_USAGE.md`](docs/AI_USAGE.md)
