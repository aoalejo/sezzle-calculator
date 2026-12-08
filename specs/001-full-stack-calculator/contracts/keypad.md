# Keypad contract

How key presses become tokens, how tokens become an expression, and what the user sees. Every row is
a test case for `frontend/src/calculator/keypad.ts` or `toExpression.ts`.

## Keys

| Key | On screen | Physical keyboard | Story |
|---|---|---|---|
| digit | `0`–`9` | `0`–`9` | P1 |
| point | `.` | `.` | P1 |
| sign | `±` | none (on-screen only) | P1 |
| add, subtract, multiply, divide | `+ − × ÷` | `+ - * /` (`x` also multiplies) | P1 |
| equals | `=` | Enter, `=` | P1 |
| clear | `C` | Escape, Delete | P1 |
| backspace | `⌫` | Backspace | P1 |
| power, percentage | `^`, `% of` | `^`, `%` | P4 |
| root | `ˣ√` | none | P4 |
| square root | `√` | none | P4 |

Every on-screen key is a `<button>` with an accessible name ("add", "subtract", "multiply",
"divide", "equals", "clear", "backspace", "toggle sign", "decimal point", "power", "root",
"square root", "percent of").

## State

- `tokens`: a list of tokens. A **number token** holds its text (`"-12.5"`), and is **frozen** when
  it is a result reused from the service (it can be negated or deleted, not edited). An
  **operator token** holds one of the seven operations. A **square-root token** (P4) is a prefix.
- `phase`: `editing`, `pending`, `result` or `error`.
- `result` (in `result`) and `message` (an error or a hint).

## Transitions

"Last" is the last token. A number is "open" when it is the last token and not frozen.

| Phase | Key | Condition | Effect |
|---|---|---|---|
| editing | digit | open number is `0` or `-0` | Replace the `0` with the digit (keep the sign). |
| editing | digit | open number with fewer than 10 digits | Append. |
| editing | digit | open number with 10 digits, or frozen number | Ignore. |
| editing | digit | no tokens, or last is an operator or `√` | Push a new number. |
| editing | point | open number without `.` | Append `.`. |
| editing | point | no tokens, or last is an operator or `√` | Push `0.`. |
| editing | point | otherwise | Ignore. |
| editing | sign | last is a number (open or frozen) | Toggle a leading `-`. |
| editing | sign | otherwise | Ignore. |
| editing | operator | last is a number, fewer than 32 operators | Push the operator. |
| editing | operator | last is a number, 32 operators already | Ignore; message "Expression too long". |
| editing | operator | last is an operator | Replace it. |
| editing | operator | no tokens, or last is `√` | Ignore. |
| editing | `√` | no tokens, or last is an operator or `√` | Push `√`. |
| editing | `√` | last is a number | Ignore. |
| editing | backspace | open number | Remove its last character; drop the token if only `""` or `-` is left. |
| editing | backspace | last is a frozen number, an operator or `√` | Drop the token. |
| editing | equals | no tokens | Ignore. |
| editing | equals | last is an operator or `√` | Message "Complete the expression"; send nothing. |
| editing | equals | otherwise | Phase `pending`; send `toExpression(tokens)`. |
| any | clear | | Back to the initial state (in `pending`, the response is ignored when it arrives). |
| pending | any other key | | Ignore (keys are disabled). |
| pending | response | success | Phase `result`; show `result`; keep the expression line. |
| pending | response | error, unavailable or timeout (5 s) | Phase `error`; show the message; keep the tokens. |
| result | digit, point, `√` | | Start a new expression with that key. |
| result | operator | | Tokens become `[frozen result, operator]`; phase `editing`. |
| result | sign | | Tokens become `[frozen −result]`; phase `editing`. |
| result | backspace, equals | | Ignore. |
| error | any key but clear | | Clear the message, phase `editing`, then apply the key to the kept tokens. |

## From tokens to an expression

Precedence climbing over the tokens:

| Level | Operators | Grouping |
|---|---|---|
| 1 | `+` `−` | left |
| 2 | `×` `÷` `% of` | left |
| 3 | `^` `ˣ√` | right |
| prefix | `√` (builds `root` with `a = 2`) | binds to the next number or `√` |

A sign set with `±` is part of the number, so `-2 ^ 2` (with `±` on the 2) is `4`. Examples:

| Keys | Expression |
|---|---|
| `1 + 2 × 5` | `add(1, multiply(2, 5))` |
| `10 − 4 − 2` | `subtract(subtract(10, 4), 2)` |
| `2 ^ 3 ^ 2` | `power(2, power(3, 2))` |
| `2 × √ 16` | `multiply(2, root(2, 16))` |
| `15 % of 200 + 1` | `add(percentage(15, 200), 1)` |

Numbers are sent as their digits: a trailing `.` is dropped (`5.` → `5`), and a frozen result is
written into the JSON text as it came from the service, never through a JavaScript `number`.

## Messages

Every code in the catalog has its own text, so the user can tell the cases apart even when they
should not happen from the keypad (they still can, for example, with a frontend and a backend from
different versions).

| Outcome | Text | Expected from the keypad? |
|---|---|---|
| `DIVISION_BY_ZERO` | Cannot divide by zero | Yes |
| `RESULT_OUT_OF_RANGE` | Result out of range | Yes |
| `NO_REAL_RESULT` | No real result | Yes (P4) |
| `INVALID_ROOT_DEGREE` | Root degree must be a whole number of 2 or more | Yes (P4) |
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
