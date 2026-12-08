import type { CalcOutcome, Op } from '../api/types'

/** A number in the display being typed, or a frozen result reused from the service. */
export type NumberToken = { kind: 'number'; text: string; frozen: boolean }

/** An operator between two numbers. */
export type OperatorToken = { kind: 'operator'; op: Op }

/** The square-root prefix: it applies to the operand that follows it. */
export type SqrtToken = { kind: 'sqrt' }

/** One element of the expression shown on the display. */
export type Token = NumberToken | OperatorToken | SqrtToken

/** A decimal digit key. */
export type Digit = '0' | '1' | '2' | '3' | '4' | '5' | '6' | '7' | '8' | '9'

/** A keypad or keyboard input, as the reducer sees it. */
export type Key =
  | { type: 'digit'; digit: Digit }
  | { type: 'point' }
  | { type: 'sign' }
  | { type: 'operator'; op: Op }
  | { type: 'sqrt' }
  | { type: 'equals' }
  | { type: 'clear' }
  | { type: 'backspace' }

/** Where the calculator is in its cycle: editing, waiting for the service, showing a result, or showing an error. */
export type Phase = 'editing' | 'pending' | 'result' | 'error'

/** A calculation outcome that is not a success. */
export type Failure = Exclude<CalcOutcome, { kind: 'ok' }>

/** Everything the calculator screen renders and the reducer changes. */
export type KeypadState = {
  tokens: Token[]
  phase: Phase
  result: string | null
  hint: string | null
  failure: Failure | null
  requestId: number
}

/** An input to the reducer: a key press, or the service's response to a request. */
export type Action =
  | { type: 'key'; key: Key }
  | { type: 'response'; requestId: number; outcome: CalcOutcome }

/** The empty calculator: no tokens, editing phase, no result, hint or failure. */
export const initialState: KeypadState = {
  tokens: [],
  phase: 'editing',
  result: null,
  hint: null,
  failure: null,
  requestId: 0,
}
