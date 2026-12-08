# Feature Specification: Full-Stack Calculator

**Feature Branch**: `docs/spec-full-stack-calculator`

**Created**: 2026-12-08

**Status**: Implemented. Decisions settled with the author in `/grill-with-docs` rounds after two
adversarial reviews of the spec and two of the plan. P1 and P2 were built first; P3 and P4 were
deferred (Q47) and then built once P1 and P2 were merged (see `docs/DECISIONS.md`).

**Input**: User description: "Full-stack calculator from the Sezzle assignment: a React + TypeScript
frontend that calls a Go REST API for every operation. P1 basic operations end to end, P2 validation
and errors, optional operations, Docker. Out of scope: history, keyboard-only expression parsing,
auth, persistence."

## User Scenarios & Testing *(mandatory)*

Two actors use the system:

- **User**: a person using the calculator in a web browser, on a desktop (keypad or physical
  keyboard) or a phone.
- **API consumer**: a developer (for example, a reviewer with `curl`) calling the calculation service
  directly, without the web interface.

### User Story 1 - Basic operations on the keypad (Priority: P1)

The user taps digits and the `+ − × ÷` keys (or types them) to build an expression such as
`1 + 2 × 5`, presses `=` and sees the result. The whole expression is evaluated by the calculation
service with exact arithmetic; the browser never computes. After a result, the user can keep going
from it. An API consumer can send the same expression directly and gets the result back as a decimal
string.

**Why this priority**: It is the core of the assignment. Without it there is no calculator.

**Independent Test**: Start both parts, press `1 + 2 × 5 =` and see `11`; send the same expression
to the service and receive `"11"`.

**Acceptance Scenarios**:

1. **Given** the calculator is open, **When** the user presses `2 + 3 =`, **Then** the display shows
   `5`.
2. **Given** the calculator is open, **When** the user presses `1 + 2 × 5 =` and then
   `10 − 4 ÷ 2 =`, **Then** the results are `11` and `8` (`×` and `÷` before `+` and `−`).
3. **Given** the calculator is open, **When** the user presses `0.1 + 0.2 =`, **Then** the result is
   exactly `0.3`.
4. **Given** the calculator is open, **When** the user computes `1 ÷ 3`, `1 ÷ 3 × 3` and
   `1 − 1 ÷ 3 × 3`, **Then** the results are `0.3333333333`, `1` and `0`.
5. **Given** the user typed `7`, **When** the user presses `±`, **Then** the number becomes `-7`;
   `-7 × 1.5 =` gives `-10.5`; **When** the user presses `3 × − 2 =`, **Then** the result is `-6`
   (`−` with no number open starts a negative number).
6. **Given** the display shows the result `3` of `1 + 2 =`, **When** the user presses `× 5 =`,
   **Then** the result is `15` (the expression continues from the previous result).
7. **Given** an expression is being built, **When** the user presses `⌫`, **Then** the last key's
   effect is undone (a whole operator, or one digit); **When** the user presses `C`, **Then** the
   display is cleared.
8. **Given** a desktop browser, **When** the user types `2+3` and Enter, or `-5*2` and Enter, on a
   physical keyboard, **Then** the results `5` and `-10` are shown, exactly as with the on-screen
   keys.
9. **Given** `=` was pressed, **When** the response has not arrived yet, **Then** the display shows
   "Calculating…" and every key but `C` is disabled until the response arrives or the request
   times out; `C` cancels the calculation.
10. **Given** the service is running, **When** an API consumer sends the expression for `2 + 3`,
    **Then** it receives a success response with the result `"5"`; a nested expression such as
    `1 + 2 × 5` returns `"11"`.

---

### User Story 2 - Validation and clear errors (Priority: P2)

The keypad never lets the user build an invalid number, and when an expression cannot be computed
the user sees a specific, human-readable message and keeps the expression so they can fix it. An API
consumer gets an error response with the same structure every time, a stable machine-readable code
and a human-readable message.

**Why this priority**: The assignment explicitly requires input validation and edge-case handling
(division by zero, invalid data). It is graded on correctness.

**Independent Test**: Try each failure below on the keypad and directly against the service; each
produces its specific message or error code, and a corrected expression then produces a result.

**Acceptance Scenarios**:

1. **Given** the calculator is open, **When** the user presses `5 ÷ 0 =`, **Then** the display shows
   that division by zero is not allowed, and the expression stays so the user can fix it with `⌫`.
2. **Given** the expression ends with an operator (`2 +`), **When** the user presses `=`, **Then**
   the display shows "Complete the expression" and no request is sent.
3. **Given** an expression is being built, **When** the user presses an operator other than `−` right
   after another operator, **Then** it replaces the previous one (`−` there starts a negative number
   instead); **When** the user presses `.` a
   second time in the same number or types an 11th digit, **Then** the key press is ignored.
4. **Given** the service cannot be reached, answers outside the contract, or does not answer within
   the timeout, **When** the user presses `=`, **Then** the display says the service is unavailable
   and to try again, and the expression is kept.
5. **Given** an expression whose result, or any intermediate result, is out of range (magnitude
   10^100 or more, or not zero and below 10^-100), **When** it is evaluated, **Then** the display
   shows that the result is out of range.
6. **Given** an error is shown, **When** the user fixes the expression and presses `=`, **Then** the
   error disappears and the result is shown.
7. **Given** the service is running, **When** an API consumer sends an unknown operation, a missing
   operand, an operand that is not a JSON number (a string, `null`, `true`), a number written with an
   exponent (`1e5`), an unknown or duplicated field, trailing data after the body, an expression
   deeper than 64 levels or a body larger than 16 KB, **Then** it receives an invalid-request error
   with a code that identifies the problem; a wrong method receives a method-not-allowed error and an
   unknown path a not-found error, both as JSON.

---

### User Story 3 - Run everything with one command (Priority: P3)

**Status**: Built after the required scope, on the author's decision once P1 and P2 were merged.

A reviewer starts the frontend and the backend together with one documented command and uses the
calculator in the browser, without installing Go or Node.

**Why this priority**: Optional in the assignment, but cheap, and it protects the reviewer from
toolchain differences. Done before the optional operations.

**Independent Test**: On a machine with a container runtime, run the documented command, open the
documented address and press `2 + 3 =`.

**Acceptance Scenarios**:

1. **Given** a container runtime is installed, **When** the reviewer runs the single documented
   command, **Then** the calculator is reachable at the documented address and computes results end
   to end.

---

### User Story 4 - Optional operations (Priority: P4)

**Status**: Built after the required scope, on the author's decision once P1 and P2 were merged,
with the plan review's findings from research R3.

The user can also raise a number to a power, take a square root or any whole-degree root, and
compute a percentage, using the `^`, `√`, `ˣ√` and `% of` keys.

**Why this priority**: Optional in the assignment. Done last, only if it fits the time budget.

**Independent Test**: Press `2 ^ 10 =`, `√ 16 =`, `3 ˣ√ 8 =` and `15 % of 200 =` on the keypad and
send the same expressions to the service; check `2 ˣ√ -4` is rejected.

**Acceptance Scenarios**:

1. **Given** the calculator is open, **When** the user presses `2 ^ 10 =` and `2 ^ 3 ^ 2 =`,
   **Then** the results are `1024` and `512` (`^` groups from the right).
2. **Given** the calculator is open, **When** the user presses `√ 16 =`, `√ 2 =` and `3 ˣ√ 8 =`,
   **Then** the results are `4`, `1.414213562` and `2`.
3. **Given** a negative radicand, **When** the degree is odd (`3 ˣ√ -8`), **Then** the result is
   `-2`; **When** the degree is even (`√ -4`), **Then** an error says the root has no real result.
4. **Given** the calculator is open, **When** the user presses `15 % of 200 =`, **Then** the result
   is `30`.
5. **Given** the calculator is open, **When** the user computes `0 ^ 0`, **Then** the result is `1`.
6. **Given** an expression with no real or defined result (`2.5 ˣ√ 8`, `0 ^ -1`, `-8 ^ 0.5` with `±`
   on the 8) or a result out of range (`10 ^ 200`, `0.5 ^ 2000000000`), **When** it is evaluated,
   **Then** a specific error is shown quickly, without the service doing the full computation.

---

### Edge Cases

- Division by zero, including `0 ÷ 0`, at any depth of the expression.
- Decimal values that binary floating point cannot represent exactly (`0.1 + 0.2` must be `0.3`).
- Cancellation (`1 − 1 ÷ 3 × 3` must be `0`).
- Non-terminating results (`1 ÷ 3`) are rounded to 10 significant digits; at 10^10 or more they are
  rounded to an integer, so no digit is invented (`9999999999 ÷ 7` gives `1428571428`).
- Terminating results are returned in full whatever their length (`9999999999 × 9999999999 ×
  9999999999`, `1 ÷ 1073741824`).
- A rounded result that reaches 10^100 is out of range.
- Continuing from a rounded result reuses the value shown (`1 ÷ 3 =` then `× 3 =` gives
  `0.9999999999`).
- Results or intermediate results out of range: magnitude 10^100 or more, or not zero and below
  10^-100.
- (P4) After a root or a non-integer power, a cancellation can leave tiny noise
  (`√2 × √2 − 2`), and exact powers must be bounded before computing (research R3).
- `=` pressed on a lone number (`5 =` returns `5`) or on an incomplete expression.
- An operator other than `−` pressed first, with no expression and no previous result, is ignored
  (`−` starts a negative number); `±` with no number being typed is ignored.
- A number typed as `5.` (trailing point) is sent as `5`; results never have trailing zeros.
- An expression long enough to reach the service's depth limit: the keypad stops accepting
  operators first and says so.
- Request bodies that are not valid JSON, have unknown or duplicated fields at any depth, use strings
  or `null` as numbers, have trailing data, nest deeper than 64 levels or exceed 16 KB.
- Unsupported request method on the calculation endpoint, and unknown paths.
- The service is down, hangs, or answers with something outside the contract.
- Repeated key presses while a calculation is pending.

## Requirements *(mandatory)*

### API contract (settled with the author)

One calculation endpoint receives an **expression**. An expression is either a **number** (a JSON
number in plain notation, without exponent) or an **operation** object with an operation name `op`
and exactly two operands `a` (left on the display) and `b` (right), each of which is again an
expression. The request wraps it in an `expression` field; the response carries the result as a
decimal string, because a JSON number with more than about 15 digits loses precision in JavaScript.

```json
{"expression": {"op": "add", "a": 1, "b": {"op": "multiply", "a": 2, "b": 5}}}
```

returns `{"result": "11"}`; `{"expression": 5}` returns `{"result": "5"}`. Errors always have the
shape `{"error": {"code": "...", "message": "..."}}`. The endpoint path, the full list of error
codes and the examples go to the plan.

### Functional Requirements

**Calculation service**

- **FR-001**: The service MUST evaluate an expression built from numbers and the operations `add`,
  `subtract`, `multiply` and `divide` (P1), at any depth up to 64 levels (a lone number has depth 0).
- **FR-002**: The service MUST be usable on its own over HTTP with JSON bodies (assignment
  constraint), through a single calculation endpoint. Operands MUST be JSON numbers in plain
  notation, read from the request text without converting them to binary floating point. Results
  MUST be decimal strings.
- **FR-003**: The service MUST compute `add`, `subtract`, `multiply` and `divide` exactly (rational
  arithmetic) and round once, at the end: a result that is a terminating decimal MUST be returned in
  full, whatever its length; any other result MUST be rounded to 10 significant digits, halves away
  from zero, and to the nearest integer when its magnitude is 10^10 or more, so that no digit is
  invented. A rounded result that reaches 10^100 is out of range. Results MUST be written in plain
  decimal notation without trailing zeros.
- **FR-004**: The service MUST validate the whole expression before evaluating any of it, and MUST
  reject as an **invalid request** (status 400): malformed JSON, trailing data after the body,
  unknown or duplicated fields at any depth (field names are case-sensitive), a missing operand, an
  unknown operation, an operand that is neither a JSON number nor an operation object, a number with
  an exponent, an operand with magnitude 10^100 or more, and an expression deeper than 64 levels.
  Messages about the expression's shape MUST include a minimal valid example.
- **FR-005**: The service MUST reject as an **uncomputable calculation** (status 422): division by
  zero, and a result or intermediate result out of range (magnitude 10^100 or more, or not zero and
  below 10^-100). The range check MUST happen at every step.
- **FR-006**: Every error response MUST have the shape `{"error": {"code", "message"}}` with a stable
  code and a human-readable message, including: wrong method → 405 (with an `Allow` header), unknown
  path → 404, body over 16 KB → 413, unexpected failure (including a panic) → 500 with a generic
  code and no internal details. An error inside a nested operation uses the same code as at the top
  level, and its message names the operation.
- **FR-007**: The service MUST expose a health check that reports whether it is running.

**Web interface**

- **FR-008**: The interface MUST be a calculator keypad with the keys `0–9`, `.`, `±`, `+`, `−`, `×`,
  `÷`, `=`, `C` and `⌫`, and a two-line display: the expression being built and the result or error.
  The physical keyboard MUST drive the same actions (digits, `.`, `+ - * /`, Enter or `=`,
  Backspace, Escape).
- **FR-009**: The interface MUST build the expression with standard precedence (`×` and `÷` before
  `+` and `−`, grouping from the left), without parentheses, and send it on `=`. A sign set with `±`
  belongs to the number. The interface MUST NOT compute results: it shows exactly the result the
  service returns, and it sends reused results without converting them to JavaScript numbers.
- **FR-010**: The keypad MUST prevent invalid input: at most 10 digits per typed number, at most one
  `.` per number, `−` with no number open starts a negative number, any other operator after an
  operator replaces it, any other operator with no expression and no previous result is ignored, `±`
  with no number being typed is ignored, and operators stop being
  accepted (with a message) before the expression reaches the service's depth limit. `=` on an
  incomplete expression MUST show "Complete the expression" and send nothing.
- **FR-011**: After a result, pressing an operator MUST continue from that result; pressing a digit
  MUST start a new expression. `C` clears everything; `⌫` undoes the last key (a whole operator, or
  one digit); `±` toggles the sign of the number being typed.
- **FR-012**: Errors MUST appear in the display, be announced by assistive technology, and keep the
  expression so the user can fix it.
- **FR-013**: While a calculation is pending, the display MUST show "Calculating…" and every key but
  `C` MUST be disabled; `C` cancels the calculation. The request MUST time out after 5 seconds.
- **FR-014**: The interface MUST show "service unavailable" when the service is unreachable, times
  out, or answers with anything outside the contract, and MUST show its own text for every
  error code in the catalog.
- **FR-015**: The interface MUST work at 375 px width without horizontal page scrolling (long numbers
  scroll inside the display), every key MUST have an accessible name (for example "multiply"), and
  every key MUST be reachable and usable with Tab and Enter.

**Packaging (P3, built after P1 and P2)**

- **FR-016**: A single documented command MUST start the frontend and the backend together.

**Optional operations (P4, built after P1 and P2)**

- **FR-017**: The service and the keypad MUST support:
  - `power` (`a ^ b`, grouping from the right): exact for whole exponents; any other exponent only
    with a positive base, computed approximately; `0 ^ 0 = 1`; `0` to a negative power is division by
    zero. The service MUST bound the work before computing (estimated magnitude and exponent size).
  - `root` (`ᵃ√b`, the `a`-th root of `b`): the degree must be a whole number of 2 or more; a negative
    `b` only with an odd degree; computed approximately. The `√` key builds a root of degree 2.
  - `percentage` (`a % of b` = `a × b / 100`, with the precedence of `×`).
  Violations are uncomputable calculations.

**Deliverables (from the assignment)**

- **FR-018**: The README MUST include setup, how to run each part, API examples with `curl`, how the
  assignment's operation names map to keys and operations, design decisions and assumptions
  (linking `docs/DECISIONS.md` and the ADRs), known limitations, a coverage summary and a link to
  the prompt log.
- **FR-019**: Both layers MUST have unit tests covering every operation and every listed edge case,
  with a coverage report for each layer.

### Key Entities

- **Expression**: either a number or an operation applied to two expressions; what the user builds
  on the keypad and the service evaluates.
- **Operation**: `add`, `subtract`, `multiply`, `divide`, and in P4 `power`, `root`, `percentage`.
  Every operation takes exactly two operands.
- **Operand**: `a` (left on the display) or `b` (right); each one is an expression.
- **Result**: the decimal number the service returns for an expression it could evaluate; exact when
  it is a terminating decimal, otherwise rounded to 10 significant digits (to the nearest integer
  from 10^10 up).
- **Calculation error**: why an expression produced no result, with a stable code and a
  human-readable message. Two kinds: **invalid request** (what was sent is wrong) and
  **uncomputable calculation** (well-formed, but the math has no representable result).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A first-time user computes `1 + 2 × 5` on the keypad and reads the result in under
  15 seconds without instructions.
- **SC-002**: `0.1 + 0.2` shows `0.3`, `1 ÷ 3 × 3` shows `1` and `1 − 1 ÷ 3 × 3` shows `0`.
- **SC-003**: Every edge case listed above produces a specific, human-readable message or the
  documented result; none leaves a blank display or shows a raw technical error, `NaN` or
  `Infinity`.
- **SC-004**: On a local setup the result, or the error, appears within 1 second of pressing `=`,
  including for expressions the service rejects for size or range.
- **SC-005**: At 375 px width every key and the display are visible and usable without horizontal
  page scrolling or zooming.
- **SC-006**: A reviewer goes from a fresh clone to a working calculator by following the README in
  under 5 minutes, excluding dependency downloads.
- **SC-007**: Every operation and every listed edge case is covered by at least one automated test
  in each layer where it applies, and both coverage reports are generated and summarized in the
  README.
- **SC-008**: Every API example in the README produces the documented response when run as written.

## Assumptions

- Single anonymous user on a local machine; every calculation is independent and nothing is stored.
- A modern evergreen browser on desktop or mobile.
- The interface text is in English.
- Assignment constraints, not design choices: React with TypeScript for the frontend, Go for the
  backend, a REST API returning JSON, an optional Docker setup.
- Exact arithmetic uses the Go standard library's rational numbers (see
  `docs/adr/0001-exact-rational-arithmetic.md`).
- Time budget of about 4 hours with a hard stop (constitution, principle I). P1 and P2 came first to
  protect the required scope; Docker (P3) and the optional operations (P4) waited until P1 and P2 were
  merged and were then built inside the budget.

## Out of Scope

- Calculation history and memory keys, including a hidden "Ans" value with extra digits (continuing
  from a result reuses the value shown).
- Parentheses.
- Authentication, user accounts and persistence of any kind.
- Scientific notation in input or results, and localized number formats (comma as decimal
  separator).
- Interface translations.
- Cloud deployment, rate limiting and observability beyond the health check.
