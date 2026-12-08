import type { Op } from '../api/types'
import {
  initialState,
  type Action,
  type Digit,
  type Key,
  type KeypadState,
  type NumberToken,
  type Token,
} from './tokens'

export const MAX_DIGITS = 10
export const MAX_OPERATORS = 32
export const HINT_INCOMPLETE = 'Complete the expression'
export const HINT_TOO_LONG = 'Expression too long'

/** Applies one input to the calculator and returns the next state. The input is never changed. */
export function reduce(state: KeypadState, action: Action): KeypadState {
  if (action.type === 'response') return state
  return pressEditing(state, action.key)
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
    case 'equals':
      return state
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
  if (last?.kind !== 'number' || !/\d/.test(last.text)) return state
  return withTokens(state, replaceLast(tokens, { ...last, text: toggleLeadingMinus(last.text) }))
}

function pressOperator(state: KeypadState, op: Op): KeypadState {
  const { tokens } = state
  const last = lastToken(tokens)
  if (isLoneMinus(last)) return state
  if (last?.kind === 'number') {
    if (countOperators(tokens) >= MAX_OPERATORS) return withHint(state, HINT_TOO_LONG)
    return withTokens(state, [...tokens, { kind: 'operator', op }])
  }
  if (op === 'subtract') return withTokens(state, [...tokens, numberToken('-')])
  if (last?.kind === 'operator') return withTokens(state, replaceLast(tokens, { kind: 'operator', op }))
  return state
}

function pressBackspace(state: KeypadState): KeypadState {
  const { tokens } = state
  const last = lastToken(tokens)
  if (!last) return state
  if (last.kind === 'operator' || last.frozen) return withTokens(state, tokens.slice(0, -1))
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

function countOperators(tokens: Token[]): number {
  return tokens.filter((token) => token.kind === 'operator').length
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
