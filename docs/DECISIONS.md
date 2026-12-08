# Decisions

Format: **context → decision → rejected alternative (and why)**. One entry per relevant decision; feeds the README. Each was put to the author in a `/grill-with-docs` round and recorded only after the author answered.

## API shape: one endpoint, recursive expression

- **Context:** the keypad builds expressions such as `1 + 2 × 5`, and the backend must compute everything.
- **Decision:** one calculation endpoint receives `{"expression": E}`, where `E` is a JSON number or `{"op", "a", "b"}` with `a` and `b` being expressions again. Every operation takes exactly two operands. The whole expression is validated before anything is evaluated; unknown or duplicated fields and wrong shapes are rejected at any depth.
- **Rejected:** one endpoint per operation (one calculation per request, repeated handlers); a value node for numbers (`{"op":"value","a":"1"}`, twice as long); prefix arrays (`["add",1,…]`, opaque errors); a flat token list parsed by the backend (drops the tree and needs a precedence parser in Go).

## Error statuses

- **Context:** the constitution asks to tell apart a malformed request from one the math cannot answer.
- **Decision:** every error is `{"error": {"code", "message"}}`, including the ones Go's router would answer in plain text. Invalid request → 400; uncomputable calculation (division by zero, result out of range, and in P4 a root or power with no real result) → 422; unknown path → 404; wrong method → 405; body over 16 KB → 413; unexpected failure or panic → 500 with no internal details.
- **Rejected:** 400 for everything (hides the difference the client needs to show the right message).

## Numbers: exact rationals

- **Decision:** `math/big.Rat`, numbers in as JSON numbers, results out as strings, one rounding at the end: terminating decimals exact at any length, otherwise 10 significant digits without invented zeros. See [ADR 0001](adr/0001-exact-rational-arithmetic.md).
- **Rejected:** exact only up to 20 significant digits (printed `9999999999³` with invented zeros).
- **Rejected:** `float64`; `shopspring/decimal`, chosen first and dropped after an adversarial review showed its decimal-place rounding loses digits on small results.

## Percentage

- **Decision:** `a % of b` = `a × b / 100` (`15 % of 200 = 30`).
- **Rejected:** `a / 100` with one operand (breaks the fixed arity of two); "what percent of `b` is `a`" (`a / b × 100`, adds another division by zero).

## Roots and powers

- **Decision:** `root` takes two operands, `ᵃ√b`, the `a`-th root of `b`, with a whole degree of 2 or more; odd roots of negatives are real (`³√-8 = -2`). A `√` key builds a root of degree 2, so the assignment's "Square Root" is one key away. `power` is exact for whole exponents up to 1000 whose exact result fits a 4096-bit budget, approximate otherwise (a negative base needs a whole exponent), `0 ^ 0 = 1`, and its work is bounded before computing. Perfect roots are exact (`√16`, `³√8`, and square roots of perfect squares at any length).
- **Known limitation:** roots and non-integer powers go through `float64`, so a later cancellation can show noise (`√2 × √2 − 2` → `0.0000000000000002734323463`). Documented in the README; snapping to zero goes to "Next steps".
- **Rejected:** square root only (the only one-operand operation); any real degree (contradictory rules for negative radicands, and no exact result anyway); `0 ^ 0` as an error (most calculators and Go's `math.Pow` give 1).

## Interface: calculator keypad

- **Decision:** an on-screen keypad, also driven by the physical keyboard, with standard precedence (`×` `÷` before `+` `−`), no parentheses, and continuing from the previous result after `=`.
- **Rejected:** two inputs plus an operation selector (simpler to build, but the author wanted a dedicated calculator keypad); immediate execution like a pocket calculator (`1 + 2 × 5 = 15` instead of the `11` the author expects).

## Delivery order: Docker before optional operations

- **Decision:** Docker (P3) comes before the optional operations (P4), and `go.mod` declares Go 1.22, the oldest version with `Rat.FloatPrec`, which the formatter uses.
- **Constitution v1.1.0** (MINOR): principle I now orders Docker before the optional operations; the constraints name `math/big`, Go 1.22+ and documented rounding rules instead of `math`, Go 1.27 and floating-point behavior. Reason: the adversarial review and the switch to exact rationals.
- **Rejected:** optional operations first (Docker is cheaper and spares reviewers a toolchain download).

## Plan: decoding, Docker and CI

- **Decision:** a strict token-by-token JSON decoder (rejects nested unknown fields, wrong case, duplicates, `null` and trailing data, which Go's struct decoding accepts); every error code has its own UI text; one multi-stage Docker image where Go serves the built frontend and the API on one origin (`docker compose up --build`); a GitHub Actions workflow runs format, vet, tests, lint and build on every PR. Details in `specs/001-full-stack-calculator/plan.md` and `research.md`.
- **Rejected:** structs with `DisallowUnknownFields` (misses those cases); one generic UI message for unexpected codes (the author wants them told apart); two containers with nginx (more pieces for the same result).

## Scope cut and parallel tracks

- **Context:** the spec, the plan and four adversarial reviews took the first two hours of the 4-hour budget (02:28 → 04:27) (constitution, principle I); the required scope had to be safe before anything optional.
- **Decision:** build P1 and P2 only; Docker (P3) and the optional operations (P4) become "Next steps", with the plan review's findings recorded in research R3 and R8. The work is split into a small foundation PR with every shared type, then parallel backend and frontend tracks in disjoint files, then two integration PRs.
- **Rejected:** building P3 within a 30-minute box after P2 (more risk to the required scope for an optional item); one PR per story (P1 alone would be about 1 500 lines and serial).

## Keypad: negative numbers

- **Decision:** `−` with no number open starts a negative number, on screen and on the physical keyboard, so `3 × − 2 = -6` and `-5*2` gives `-10`; any other operator after an operator still replaces it.
- **Rejected:** `±` only (the physical keyboard has no `±`, so typed negatives gave wrong results).

## Building P3 and P4 after the required scope

- **Context:** P3 (Docker) and P4 (optional operations) had been deferred to "Next steps" (Q47) to protect P1 and P2. P1 and P2 were merged at 05:16 with about an hour of the 4-hour budget left, so the author asked to build them, in that order, followed by the review nits.
- **Decision:** P3 serves the built frontend from the Go server when `STATIC_DIR` is set (one image, `docker compose up --build`). P4 adds `power`, `root` and `percentage` with every finding of the plan review: work bounded before computing (magnitude estimate from the exact `a − 1`, exact powers only under a size budget), results that went through `float64` always rounded to 10 digits, and the exponent's parity taken from the exact integer. They were built from 05:20 to 05:40, inside the 4-hour budget (02:28 → 06:18; see the timeline in `docs/AI_USAGE.md`).
- **Rejected:** leaving both in "Next steps" (the author preferred to deliver them while time remained).

## Bounding exact values (staff-engineer review)

- **Context:** the exact-power budget (4096 bits) applied per power, so a 14.6 KB request multiplying 248 exact powers took about 5 s of CPU and returned a 151 KB result.
- **Decision (author, Q51):** after every operation, a value whose numerator and denominator need more than 4096 bits together is rounded to 256 bits and the result is approximate (10 significant digits). The same request takes about 12 ms.
- **Rejected:** a request-wide budget for powers only (leaves long chains of other operations unbounded and the rule harder to explain).

## Keypad: `√` after a number, and `− 2 ^ 2`

- **Decision (author, Q52):** `√` pressed after a number applies to that number (`1 6 √` → `√16`); after a result it applies to the result. Before, it was ignored and `1 6 √ =` showed `16`.
- **Decision (author, Q53):** `− 2 ^ 2` is `4`: the `−` that starts a number is part of the typed number, as the display shows. Documented in the keypad contract rather than changing the grammar.
- **Rejected:** a hint ("Press √ before the number"); parsing `−` as negating the whole power.

## Keypad: preview after a pause

- **Decision (author):** while the user types, the result line shows the braille spinner instead of `0`, and 3 s after the last key the app previews the current expression's result there.
- **Detail (agent's proposal, kept):** the preview does not end the expression the way `=` does, so a pause never changes precedence (`2 + 3`, pause, `× 4` is still `2 + 3 × 4`); any key clears it and cancels a preview request in flight.
- **Rejected:** showing `0` until `=` (looked like the input was not registered); auto-pressing `=` after the pause (would continue from the result and change precedence).
