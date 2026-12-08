# Feature Specification: Full-Stack Calculator

**Feature Branch**: `docs/spec-full-stack-calculator`

**Created**: 2026-12-08

**Status**: Ready for planning (decisions settled with the author in five `/grill-with-docs` rounds)

**Input**: User description: "Full-stack calculator from the Sezzle assignment: a React + TypeScript
frontend that calls a Go REST API for every operation. P1 basic operations end to end, P2 validation
and errors, P3 optional operations, P4 Docker. Out of scope: history, keyboard-only expression
parsing, auth, persistence."

## User Scenarios & Testing *(mandatory)*

Two actors use the system:

- **User**: a person using the calculator keypad in a web browser, on a desktop or a phone.
- **API consumer**: a developer (for example, a reviewer with `curl`) calling the calculation service
  directly, without the web interface.

### User Story 1 - Basic operations on the keypad (Priority: P1)

The user taps digits and the `+ − × ÷` keys to build an expression such as `1 + 2 × 5`, presses
`=` and sees the result. The whole expression is evaluated by the calculation service with decimal
arithmetic; the browser never computes. After a result, the user can keep going from it. An API
consumer can send the same expression directly and gets the result back as a decimal string.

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
4. **Given** the calculator is open, **When** the user presses `1 ÷ 3 =`, **Then** the result is
   `0.3333333333` (10 significant digits); **When** the user presses `1 ÷ 3 × 3 =`, **Then** the
   result is `1`.
5. **Given** the user typed `7`, **When** the user presses `±`, **Then** the number becomes `-7`;
   `-7 × 1.5 =` gives `-10.5`.
6. **Given** the display shows the result `3` of `1 + 2 =`, **When** the user presses `× 5 =`,
   **Then** the result is `15` (the expression continues from the previous result).
7. **Given** an expression is being built, **When** the user presses `⌫`, **Then** the last character
   is removed; **When** the user presses `C`, **Then** the display is cleared.
8. **Given** `=` was pressed, **When** the response has not arrived yet, **Then** the display shows
   "Calculating…" and the keypad is disabled until it finishes.
9. **Given** the service is running, **When** an API consumer sends the expression for `2 + 3`,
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
3. **Given** an expression is being built, **When** the user presses an operator right after another
   operator, **Then** the new operator replaces the previous one; **When** the user presses `.` a
   second time in the same number or types an 11th digit, **Then** the key press is ignored.
4. **Given** the service cannot be reached, **When** the user presses `=`, **Then** the display says
   the service is unavailable and to try again, and the expression is kept.
5. **Given** an expression whose result is 10^100 or larger in magnitude, **When** it is evaluated,
   **Then** the display shows that the result is out of range.
6. **Given** an error is shown, **When** the user fixes the expression and presses `=`, **Then** the
   error disappears and the result is shown.
7. **Given** the service is running, **When** an API consumer sends an unknown operation, a missing
   operand, a number as a JSON number instead of a decimal string, a string that is not a plain
   decimal (`"1e5"`, `"abc"`), an unknown field, an expression deeper than 64 levels or a body larger
   than 16 KB, **Then** it receives an invalid-request error with a code that identifies the
   problem; a wrong method receives a method-not-allowed error.

---

### User Story 3 - Optional operations (Priority: P3)

The user can also raise a number to a power, take any root and compute a percentage, using the
`^`, `ˣ√` and `% of` keys.

**Why this priority**: Optional in the assignment. Done only after P1 and P2 are complete and tested,
and only if it fits the time budget; it is expected to move to "Next steps".

**Independent Test**: Press `2 ^ 10 =`, `3 ˣ√ 8 =` and `15 % of 200 =` on the keypad and send the
same expressions to the service; check `2 ˣ√ -4` is rejected.

**Acceptance Scenarios**:

1. **Given** the calculator is open, **When** the user presses `2 ^ 10 =`, **Then** the result is
   `1024`.
2. **Given** the calculator is open, **When** the user presses `3 ˣ√ 8 =`, `2 ˣ√ 16 =` and
   `2 ˣ√ 2 =`, **Then** the results are `2`, `4` and `1.414213562`.
3. **Given** a negative radicand, **When** the degree is an odd integer (`3 ˣ√ -8`), **Then** the
   result is `-2`; **When** the degree is even (`2 ˣ√ -4`), **Then** an error says the root has no
   real result.
4. **Given** the calculator is open, **When** the user presses `15 % of 200 =`, **Then** the result
   is `30`.
5. **Given** an expression with no defined result (`0 ˣ√ 5`, `0 ^ 0`, `0 ^ -1`, `(-8) ^ 0.5`) or a
   result out of range (`10 ^ 200`), **When** it is evaluated, **Then** a specific error is shown
   instead of a result.

---

### User Story 4 - Run everything with one command (Priority: P4)

A reviewer starts the frontend and the backend together with one documented command and uses the
calculator in the browser.

**Why this priority**: Optional in the assignment. Done last, only if it fits the time budget. The
system must also run without it.

**Independent Test**: On a machine with a container runtime, run the documented command, open the
documented address and press `2 + 3 =`.

**Acceptance Scenarios**:

1. **Given** a container runtime is installed, **When** the reviewer runs the single documented
   command, **Then** the calculator is reachable at the documented address and computes results end
   to end.

---

### Edge Cases

- Division by zero, including `0 ÷ 0`, at any depth of the expression.
- Decimal values that binary floating point cannot represent exactly (`0.1 + 0.2` must be `0.3`).
- Inexact results (`1 ÷ 3`, `2 ˣ√ 2`) and chained inexact steps inside one expression
  (`1 ÷ 3 × 3 = 1`).
- Exact results longer than 10 digits (`9999999999 × 9999999999`) are returned in full, not rounded.
- Continuing from an inexact result reuses the 10-digit value shown (`1 ÷ 3 =` then `× 3 =` gives
  `0.9999999999`).
- Results or operands with magnitude 10^100 or larger.
- `=` pressed on a lone number (`5 =` returns `5`) or on an incomplete expression.
- An operator pressed first, with no expression and no previous result, is ignored.
- A number typed as `5.` (trailing point) or `0.50` (trailing zero): results are shown without
  trailing zeros.
- Request bodies that are not valid JSON, have unknown fields, use JSON numbers instead of decimal
  strings, nest deeper than 64 levels or exceed 16 KB.
- Unsupported request method on the calculation endpoint.
- The service is down or answers with an unexpected error.
- Repeated key presses while a calculation is pending.

## Requirements *(mandatory)*

### API contract (settled with the author)

One calculation endpoint receives an **expression**. An expression is either a **decimal string**
or an **operation** object with an operation name `op` and exactly two operands `a` (left on the
display) and `b` (right), each of which is again an expression. The request wraps it in an
`expression` field; the response carries the result as a decimal string.

```json
{"expression": {"op": "add", "a": "1", "b": {"op": "multiply", "a": "2", "b": "5"}}}
```

returns `{"result": "11"}`; `{"expression": "5"}` returns `{"result": "5"}`. Errors always have the
shape `{"error": {"code": "...", "message": "..."}}`. The endpoint path, the full list of error
codes and the examples go to the plan.

### Functional Requirements

**Calculation service**

- **FR-001**: The service MUST evaluate an expression built from decimal numbers and the operations
  `add`, `subtract`, `multiply` and `divide` (P1), at any depth up to 64 levels.
- **FR-002**: The service MUST be usable on its own over HTTP with JSON bodies (assignment
  constraint), through a single calculation endpoint. Numbers MUST travel as decimal strings in both
  requests and results.
- **FR-003**: The service MUST use decimal arithmetic: addition, subtraction, multiplication and
  terminating divisions are exact. Inexact steps MUST be computed with 16 significant digits, and a
  result that went through any inexact step MUST be rounded to 10 significant digits. Exact results
  MUST be returned in full. Results MUST be written in plain decimal notation without trailing zeros.
- **FR-004**: The service MUST reject as an **invalid request** (status 400): malformed JSON, unknown
  fields at any depth, a missing operand, an unknown operation, an operand that is neither a decimal
  string nor an operation, a decimal string outside the plain format (optional minus sign, digits,
  optional fraction), an operand with magnitude 10^100 or larger, and an expression deeper than 64
  levels.
- **FR-005**: The service MUST reject as an **uncomputable calculation** (status 422): division by
  zero, a root with no real result or with degree 0, an undefined power, and a result with magnitude
  10^100 or larger.
- **FR-006**: Every error response MUST have the shape `{"error": {"code", "message"}}` with a stable
  code and a human-readable message. Besides 400 and 422: a wrong method → 405, a body over 16 KB →
  413, an unexpected failure → 500 with a generic code and no internal details. An error inside a
  nested operation uses the same code as at the top level, and its message names the operation.
- **FR-007**: The service MUST expose a health check that reports whether it is running.

**Web interface**

- **FR-008**: The interface MUST be a calculator keypad with the keys `0–9`, `.`, `±`, `+`, `−`, `×`,
  `÷`, `=`, `C` and `⌫`, and a two-line display: the expression being built and the result or error.
- **FR-009**: The interface MUST build the expression with standard precedence (`×` and `÷` before
  `+` and `−`; in P3, `^` and `ˣ√` before `×`, `÷` and `% of`), without parentheses, and send it on
  `=`. It MUST NOT compute results: it shows exactly the result the service returns.
- **FR-010**: The keypad MUST prevent invalid numbers: at most 10 digits per typed number, at most
  one `.` per number, an operator after an operator replaces it, and an operator with no expression
  and no previous result is ignored. `=` on an incomplete expression MUST show "Complete the
  expression" and send nothing.
- **FR-011**: After a result, pressing an operator MUST continue from that result; pressing a digit
  MUST start a new expression. `C` clears everything; `⌫` removes the last character; `±` toggles
  the sign of the number being typed.
- **FR-012**: Errors MUST appear in the display, be announced by assistive technology, and keep the
  expression so the user can fix it.
- **FR-013**: While a calculation is pending, the display MUST show "Calculating…" and the keypad
  MUST be disabled.
- **FR-014**: The interface MUST show a clear message when the service is unreachable or fails
  unexpectedly.
- **FR-015**: The interface MUST work at 375 px width without horizontal page scrolling (long numbers
  scroll inside the display), every key MUST have an accessible name (for example "multiply"), and
  every key MUST be reachable and usable with Tab and Enter.

**Optional operations (P3)**

- **FR-016**: The service and the keypad MUST support `power` (`a ^ b`), `root` (`ᵃ√b`, the `a`-th
  root of `b`; a negative `b` only with an odd integer `a`; a non-integer or negative `a` only with
  `b ≥ 0`) and `percentage` (`a % of b` = `a × b / 100`).

**Packaging (P4)**

- **FR-017**: A single documented command MUST start the frontend and the backend together.

**Deliverables (from the assignment)**

- **FR-018**: The README MUST include setup, how to run each part, API examples with `curl`, design
  decisions and assumptions (linking `docs/DECISIONS.md` and the ADRs), a coverage summary and a
  link to the prompt log.
- **FR-019**: Both layers MUST have unit tests covering every operation and every listed edge case,
  with a coverage report for each layer.

### Key Entities

- **Expression**: either a decimal number or an operation applied to two expressions; what the user
  builds on the keypad and the service evaluates.
- **Operation**: `add`, `subtract`, `multiply`, `divide`, and in P3 `power`, `root`, `percentage`.
  Every operation takes exactly two operands.
- **Operand**: `a` (left on the display) or `b` (right); each one is an expression.
- **Result**: the decimal number the service returns for an expression it could evaluate.
- **Calculation error**: why an expression produced no result, with a stable code and a
  human-readable message. Two kinds: **invalid request** (what was sent is wrong) and
  **uncomputable calculation** (well-formed, but the math has no representable result).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A first-time user computes `1 + 2 × 5` on the keypad and reads the result in under
  15 seconds without instructions.
- **SC-002**: `0.1 + 0.2` shows `0.3` and `1 ÷ 3 × 3` shows `1`.
- **SC-003**: Every edge case listed above produces a specific, human-readable message or the
  documented result; none leaves a blank display or shows a raw technical error, `NaN` or
  `Infinity`.
- **SC-004**: On a local setup the result appears within 1 second of pressing `=`.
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
- Decimal arithmetic comes from a third-party library because the Go standard library has no decimal
  type (see `docs/adr/0001-decimal-numbers-as-json-strings.md`).
- Time budget of about 4 hours with a hard stop (constitution, principle I). P3 and P4 are done only
  if they fit.

## Out of Scope

- Calculation history and memory keys, including a hidden "Ans" value with extra digits (continuing
  from a result reuses the value shown).
- Parentheses, and typing expressions with a physical keyboard.
- Authentication, user accounts and persistence of any kind.
- Scientific notation in input or results, and localized number formats (comma as decimal
  separator).
- Interface translations.
- Cloud deployment, rate limiting and observability beyond the health check.
