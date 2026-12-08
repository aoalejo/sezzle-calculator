import type { CalcOutcome, Op } from '../api/types'
import {
  initialState,
  type Action,
  type Digit,
  type Key,
  type KeypadState,
  type NumberToken,
  type Token,
} from './tokens'
import { EXPRESSION_TOO_LONG } from './messages'

const MAX_DIGITS = 10
export const MAX_OPERATORS = 32
export const HINT_INCOMPLETE = 'Complete the expression'

/** Applies one input to the calculator and returns the next state. The input is never changed. */
export function reduce(state: KeypadState, action: Action): KeypadState {
  if (action.type === 'response') return respond(state, action.requestId, action.outcome)
  switch (state.phase) {
    case 'editing':
      return pressEditing(state, action.key)
    case 'pending':
      return action.key.type === 'clear' ? clear(state) : state
    case 'result':
      return pressResult(state, state.result!, action.key)
    case 'error':
      return pressEditing({ ...state, phase: 'editing', failure: null }, action.key)
  }
}

function respond(state: KeypadState, requestId: number, outcome: CalcOutcome): KeypadState {
  if (state.phase !== 'pending' || requestId !== state.requestId) return state
  if (outcome.kind === 'ok') return { ...state, phase: 'result', result: outcome.result, failure: null }
  return { ...state, phase: 'error', failure: outcome }
}

function pressResult(state: KeypadState, result: string, key: Key): KeypadState {
  switch (key.type) {
    case 'digit':
    case 'point':
      return pressEditing({ ...state, phase: 'editing', tokens: [], result: null, failure: null }, key)
    case 'operator':
      return continueWith(state, [numberToken(result, true), { kind: 'operator', op: key.op }])
    case 'sqrt':
      return continueWith(state, [{ kind: 'sqrt' }, numberToken(result, true)])
    case 'sign':
      return continueWith(state, [numberToken(toggleLeadingMinus(result), true)])
    case 'clear':
      return clear(state)
    case 'backspace':
    case 'equals':
      return state
  }
}

/** Leaves the result phase with the given tokens, so the next key edits them. */
function continueWith(state: KeypadState, tokens: Token[]): KeypadState {
  return { ...state, phase: 'editing', tokens, result: null, failure: null, hint: null }
}

function pressEquals(state: KeypadState): KeypadState {
  const last = lastToken(state.tokens)
  if (!last) return state
  if (last.kind !== 'number' || isLoneMinus(last)) return withHint(state, HINT_INCOMPLETE)
  return { ...state, phase: 'pending', result: null, failure: null, hint: null, requestId: state.requestId + 1 }
}

function pressEditing(state: KeypadState, key: Key): KeypadState {
  switch (key.type) {
    case 'digit':
      return typeDigit(state, key.digit)
    case 'point':
      return typePoint(state)
    case 'sign':
      return toggleSign(state)
    case 'operator':
      return pressOperator(state, key.op)
    case 'sqrt':
      return pressSqrt(state)
    case 'equals':
      return pressEquals(state)
    case 'backspace':
      return pressBackspace(state)
    case 'clear':
      return clear(state)
  }
}

function typeDigit(state: KeypadState, digit: Digit): KeypadState {
  const { tokens } = state
  const last = lastToken(tokens)
  if (last?.kind === 'number' && last.frozen) return state
  if (last?.kind !== 'number') return withTokens(state, [...tokens, numberToken(digit)])
  if (last.text === '0' || last.text === '-0') {
    return withTokens(state, replaceLast(tokens, { ...last, text: last.text.slice(0, -1) + digit }))
  }
  if (countDigits(last.text) >= MAX_DIGITS) return state
  return withTokens(state, replaceLast(tokens, { ...last, text: last.text + digit }))
}

function typePoint(state: KeypadState): KeypadState {
  const { tokens } = state
  const last = lastToken(tokens)
  if (last?.kind !== 'number') return withTokens(state, [...tokens, numberToken('0.')])
  if (last.frozen || last.text.includes('.')) return state
  const text = last.text === '-' ? '-0.' : `${last.text}.`
  return withTokens(state, replaceLast(tokens, { ...last, text }))
}

function toggleSign(state: KeypadState): KeypadState {
  const { tokens } = state
  const last = lastToken(tokens)
  if (last?.kind !== 'number' || countDigits(last.text) === 0) return state
  return withTokens(state, replaceLast(tokens, { ...last, text: toggleLeadingMinus(last.text) }))
}

function pressOperator(state: KeypadState, op: Op): KeypadState {
  const { tokens } = state
  const last = lastToken(tokens)
  if (isLoneMinus(last)) return state
  if (last?.kind === 'number') {
    if (countOperators(tokens) >= MAX_OPERATORS) return withHint(state, EXPRESSION_TOO_LONG)
    return withTokens(state, [...tokens, { kind: 'operator', op }])
  }
  if (op === 'subtract') return withTokens(state, [...tokens, numberToken('-')])
  if (last?.kind === 'operator') return withTokens(state, replaceLast(tokens, { kind: 'operator', op }))
  return state
}

function pressSqrt(state: KeypadState): KeypadState {
  const { tokens } = state
  const last = lastToken(tokens)
  if (isLoneMinus(last)) return state
  if (countOperators(tokens) >= MAX_OPERATORS) return withHint(state, EXPRESSION_TOO_LONG)
  if (last?.kind === 'number') return withTokens(state, [...tokens.slice(0, -1), { kind: 'sqrt' }, last])
  return withTokens(state, [...tokens, { kind: 'sqrt' }])
}

function pressBackspace(state: KeypadState): KeypadState {
  const { tokens } = state
  const last = lastToken(tokens)
  if (!last) return state
  if (last.kind !== 'number' || last.frozen) return withTokens(state, tokens.slice(0, -1))
  const text = last.text.slice(0, -1)
  return withTokens(state, text === '' ? tokens.slice(0, -1) : replaceLast(tokens, { ...last, text }))
}

function clear(state: KeypadState): KeypadState {
  return { ...initialState, requestId: state.requestId + 1 }
}

/** Accepted key: new tokens, and any hint is cleared. */
function withTokens(state: KeypadState, tokens: Token[]): KeypadState {
  return { ...state, tokens, hint: null }
}

function withHint(state: KeypadState, hint: string): KeypadState {
  return { ...state, hint }
}

function numberToken(text: string, frozen = false): NumberToken {
  return { kind: 'number', text, frozen }
}

function lastToken(tokens: Token[]): Token | undefined {
  return tokens[tokens.length - 1]
}

function replaceLast(tokens: Token[], token: Token): Token[] {
  return [...tokens.slice(0, -1), token]
}

function isLoneMinus(token: Token | undefined): boolean {
  return token?.kind === 'number' && token.text === '-'
}

/** Operators and square-root prefixes both count toward the cap. */
function countOperators(tokens: Token[]): number {
  return tokens.filter((token) => token.kind !== 'number').length
}

/** Digits of a number's text, not counting the sign or a lone leading 0 before the point. */
function countDigits(text: string): number {
  const unsigned = text.replace(/^-/, '')
  const significant = unsigned.startsWith('0.') ? unsigned.slice(1) : unsigned
  return significant.replace(/\D/g, '').length
}

function toggleLeadingMinus(text: string): string {
  return text.startsWith('-') ? text.slice(1) : `-${text}`
}
