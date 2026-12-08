# Keypad contract

How key presses become tokens, how tokens become an expression, and what the user sees. Every row is
a test case for `frontend/src/calculator/keypad.ts`, `toExpression.ts` or `messages.ts`. Scope: P1
and P2, plus the P4 keys in "Optional operations (P4)" at the end.

## Keys

| Key | On screen | Physical keyboard |
|---|---|---|
| digit | `0`–`9` | `0`–`9` |
| point | `.` | `.` |
| sign | `±` | none (on-screen only; `-` starts a negative number instead) |
| add, subtract, multiply, divide | `+ − × ÷` | `+ - * /` (`x` also multiplies) |
| equals | `=` | Enter, `=` |
| clear | `C` | Escape, Delete |
| backspace | `⌫` | Backspace |
| power, percentage | `^`, `% of` | `^`, `%` |
| root | `ˣ√` (degree first: `3 ˣ√ 8`) | none |
| square root | `√` (prefix) | none |

Every on-screen key is a `<button>` with an accessible name. Digit keys are named by their digit, "0"
to "9", so a voice-control user says what they see (WCAG 2.5.3); the others are "decimal point",
"toggle sign", "add", "subtract", "multiply", "divide", "equals", "clear", "backspace", "square root",
"root", "power", "percent of".

The result line shows `0` when nothing has been typed. While the user types it shows the braille spinner; 3 s after the last key, if the expression is complete and has an operation, the app asks the service for a **preview** and shows its value (or the error message `=` would show) on the result line; if the service cannot be reached it shows "Service unavailable. Try again.". A lone number needs no request and shows as typed; an incomplete expression keeps the spinner. A preview does not end the expression: the next key clears it, cancels a preview request in flight and restarts the wait. `=` behaves as before and takes precedence.
result); typed keys appear on the expression line.

Focus rules: a mouse click does not move focus to a key (`mousedown` default prevented). The global
keyboard handler ignores Enter and Space when the event target is a button, so a key reached with
Tab is activated by the browser and never also triggers `=`.

## State

- `tokens`: a list of tokens. A **number token** holds its text (`"-12.5"`, or a lone `"-"` while a
  negative number is being started) and is **frozen** when it is a result reused from the service
  (it can be negated or deleted, not edited). An **operator token** holds `add`, `subtract`,
  `multiply` or `divide`.
- `phase`: `editing`, `pending`, `result` or `error`.
- `result` (in `result`); `hint`, a local message ("Complete the expression", "Expression too long");
  `failure`, the error or unavailable outcome of the last request; and `requestId` (a counter). The
  reducer stores the failure as data; the component turns it into text with `messageFor`, so the
  keypad logic and the messages live in separate files and tracks.

## Transitions

"Last" is the last token. A number is **open** when it is the last token and not frozen. "Digits"
of a number count every digit except a lone leading `0` before the point (`0.0000000001` has 10).
A hint message ("Complete the expression", "Expression too long") clears on the next accepted key.

| Phase | Key | Condition | Effect |
|---|---|---|---|
| editing | digit | open number is `0` or `-0` | Replace the `0` with the digit (keep the sign). |
| editing | digit | open number (including a lone `-`) with fewer than 10 digits | Append. |
| editing | digit | open number with 10 digits, or a frozen number | Ignore. |
| editing | digit | no tokens, or last is an operator | Push a new number. |
| editing | point | open number without `.` | Append `.` (a lone `-` becomes `-0.`). |
| editing | point | no tokens, or last is an operator | Push `0.`. |
| editing | point | otherwise | Ignore. |
| editing | sign | last is a number with at least one digit (open or frozen) | Toggle its leading `-`. |
| editing | sign | otherwise | Ignore. |
| editing | subtract | no tokens, or last is an operator | Push a lone `-` (start a negative number). |
| editing | any operator | last is a lone `-` | Ignore. |
| editing | operator | last is a number, fewer than 32 operators | Push the operator. |
| editing | operator | last is a number, 32 operators already | Ignore; message "Expression too long". |
| editing | operator other than subtract | last is an operator | Replace it. |
| editing | operator other than subtract | no tokens | Ignore. |
| editing | backspace | open number | Remove its last character; drop the token if nothing is left. |
| editing | backspace | last is a frozen number or an operator | Drop the token. |
| editing | equals | no tokens | Ignore. |
| editing | equals | last is an operator or a lone `-` | Message "Complete the expression"; send nothing. |
| editing | equals | otherwise | Phase `pending`; `requestId` + 1; the component sends `toExpression(tokens)` with that id. |
| any | clear | | Back to the initial state with `requestId` + 1; the component aborts any request. |
| pending | any other key | | Ignore (keys are disabled). |
| pending | response | `requestId` matches, outcome ok | Phase `result`; show `result`; keep the expression line. |
| pending | response | `requestId` matches, outcome error or unavailable | Phase `error`; show the message; keep the tokens. |
| any | response | `requestId` does not match | Ignore. |
| result | digit, point | | Start a new expression with that key. |
| result | operator (subtract included) | | Tokens become `[frozen result, operator]`; phase `editing`. |
| result | sign | | Tokens become `[frozen −result]`; phase `editing`. |
| result | backspace, equals | | Ignore. |
| error | any key but clear | | Clear the message, phase `editing`, then apply the key to the kept tokens. |

## From tokens to an expression

Precedence climbing over the tokens:

| Level | Operators | Grouping |
|---|---|---|
| 1 | `+` `−` | left |
| 2 | `×` `÷` | left |

A negative number is one token, so `3 × -2` is `multiply(3, -2)`, and `− 2 ^ 2` is `power(-2, 2)` = `4`:
the `−` belongs to the typed number, as the display shows (`-2 ^ 2`). Examples:

| Keys | Expression |
|---|---|
| `1 + 2 × 5` | `add(1, multiply(2, 5))` |
| `10 − 4 − 2` | `subtract(subtract(10, 4), 2)` |
| `8 ÷ 2 ÷ 2` | `divide(divide(8, 2), 2)` |
| `3 × − 2` | `multiply(3, -2)` |
| `− 5 × 2` | `multiply(-5, 2)` |

Numbers are sent as their digits: a trailing `.` is dropped (`5.` → `5`), and a frozen result is
written into the JSON text as it came from the service, never through a JavaScript `number`.

## Messages

Every code in the catalog has its own text, so the user can tell the cases apart even when they
should not happen from the keypad (they still can, for example with a frontend and a backend from
different versions).

| Outcome | Text | Expected from the keypad? |
|---|---|---|
| `DIVISION_BY_ZERO` | Cannot divide by zero | Yes |
| `RESULT_OUT_OF_RANGE` | Result out of range | Yes |
| `NUMBER_OUT_OF_RANGE` | Number out of range | No |
| `EXPRESSION_TOO_DEEP` | Expression too long | No (capped at 32 operators) |
| `INVALID_EXPRESSION` | Invalid expression | No |
| `INVALID_NUMBER` | Invalid number | No |
| `UNKNOWN_OPERATION` | Operation not supported by the server | Only with mismatched versions |
| `INVALID_JSON` | The server could not read the request | No |
| `BODY_TOO_LARGE` | Expression too large | No |
| `NOT_FOUND` | Calculator service not found | Only if misconfigured |
| `METHOD_NOT_ALLOWED` | Request rejected by the server | Only if misconfigured |
| `INTERNAL_ERROR` | Server error. Try again. | Only on a server bug |
| any other code | Something went wrong. Try again. | No |
| unreachable, timeout, response outside the contract | Service unavailable. Try again. | Yes |

## Optional operations (P4)

`^` and `% of` behave like the other operators. `√` is a prefix: accepted with no tokens, after an
operator or after another `√`; after a number it applies to that number (`1 6 √` becomes `√16`, and
the number stays open); `−` after it starts a negative number; any
other operator after it is ignored; it counts toward the 32-operator cap; backspace drops it; `=`
after it shows "Complete the expression"; in `result` it applies to the result (`√` then the result). Grouping: level 2
gains `% of`; level 3 holds `^` and `ˣ√`, grouping from the right; `√` builds `root(2, x)` and binds
to the next number or `√`. Messages: `NO_REAL_RESULT` → "No real result", `INVALID_ROOT_DEGREE` →
"Root degree must be a whole number of 2 or more".
