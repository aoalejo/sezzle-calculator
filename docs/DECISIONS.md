# Decisions

Format: **context → decision → rejected alternative (and why)**. One entry per relevant decision; feeds the README. Each was put to the author in a `/grill-with-docs` round and recorded only after the author answered.

## API shape: one endpoint, recursive expression

- **Context:** the keypad builds expressions such as `1 + 2 × 5`, and the backend must compute everything.
- **Decision:** one calculation endpoint receives `{"expression": E}`, where `E` is a decimal string or `{"op", "a", "b"}` with `a` and `b` being expressions again. Every operation takes exactly two operands; unknown fields and wrong shapes are rejected at any depth.
- **Rejected:** one endpoint per operation (one calculation per request, repeated handlers); a value node for numbers (`{"op":"value","a":"1"}`, twice as long and `a` changes type); prefix arrays (`["add","1",…]`, opaque errors); a flat token list parsed by the backend (drops the tree and needs a precedence parser in Go).

## Error statuses

- **Context:** the constitution asks to tell apart a malformed request from one the math cannot answer.
- **Decision:** every error is `{"error": {"code", "message"}}`. Invalid request → 400; uncomputable calculation (division by zero, root with no real result, result out of range) → 422; wrong method → 405; body over 16 KB → 413; unexpected failure → 500 with no internal details.
- **Rejected:** 400 for everything (hides the difference the client needs to show the right message).

## Numbers: decimal strings

- **Decision:** decimal arithmetic with numbers as JSON strings, 16 significant digits for inexact steps, inexact results rounded to 10, exact results in full, |x| < 10^100. See [ADR 0001](adr/0001-decimal-numbers-as-json-strings.md).

## Percentage

- **Decision:** `a % of b` = `a × b / 100` (`15 % of 200 = 30`).
- **Rejected:** `a / 100` with one operand (breaks the fixed arity of two); "what percent of `b` is `a`" (`a / b × 100`, adds another division by zero).

## Root instead of square root

- **Decision:** `root` takes two operands: `ᵃ√b`, the `a`-th root of `b`, entered as `3 ˣ√ 8`. `a` is always the left operand on the display. Odd roots of negatives are real (`³√-8 = -2`); even roots of negatives and degree 0 are uncomputable.
- **Rejected:** square root only (would be the only one-operand operation); `b`-th root of `a` (mirrors `power`, but reverses the order the user types).

## Interface: calculator keypad

- **Decision:** an on-screen keypad with standard precedence (`×` `÷` before `+` `−`), no parentheses, continuing from the previous result after `=`, and keys reachable with Tab and Enter.
- **Rejected:** two inputs plus an operation selector (simpler to build, but the author wanted a dedicated calculator keypad); immediate execution like a pocket calculator (`1 + 2 × 5 = 15` instead of the `11` the author expects).
