import { useEffect, useReducer, useState } from 'react'
import { calculate } from '../api/calculate'
import { reduce } from '../calculator/keypad'
import { messageFor } from '../calculator/messages'
import { toExpression } from '../calculator/toExpression'
import { initialState, type Digit, type Key, type Token } from '../calculator/tokens'
import { Display } from './Display'
import { Keypad } from './Keypad'
import './Calculator.css'

export const PREVIEW_DELAY_MS = 3000

const DIGITS: Digit[] = ['0', '1', '2', '3', '4', '5', '6', '7', '8', '9']

const KEYBOARD = new Map<string, Key>([
  ...DIGITS.map((digit): [string, Key] => [digit, { type: 'digit', digit }]),
  ['.', { type: 'point' }],
  ['+', { type: 'operator', op: 'add' }],
  ['-', { type: 'operator', op: 'subtract' }],
  ['*', { type: 'operator', op: 'multiply' }],
  ['x', { type: 'operator', op: 'multiply' }],
  ['X', { type: 'operator', op: 'multiply' }],
  ['/', { type: 'operator', op: 'divide' }],
  ['^', { type: 'operator', op: 'power' }],
  ['%', { type: 'operator', op: 'percentage' }],
  ['Enter', { type: 'equals' }],
  ['=', { type: 'equals' }],
  ['Backspace', { type: 'backspace' }],
  ['Escape', { type: 'clear' }],
  ['Delete', { type: 'clear' }],
])

const PREVENT_DEFAULT = new Set(['/', 'Enter'])

function isEditable(target: EventTarget | null): boolean {
  return (
    target instanceof HTMLInputElement ||
    target instanceof HTMLTextAreaElement ||
    target instanceof HTMLSelectElement ||
    (target instanceof HTMLElement && target.isContentEditable)
  )
}

export function Calculator() {
  const [state, dispatch] = useReducer(reduce, initialState)
  const { phase, requestId, tokens } = state

  useEffect(() => {
    if (phase !== 'pending') return
    const controller = new AbortController()
    calculate(toExpression(tokens), controller.signal).then((outcome) => {
      dispatch({ type: 'response', requestId, outcome })
    })
    return () => controller.abort()
  }, [phase, requestId, tokens])

  const [preview, setPreview] = useState<{ text: string; isMessage: boolean } | null>(null)

  useEffect(() => {
    if (phase !== 'editing') return
    let expression
    try {
      expression = toExpression(tokens)
    } catch {
      return
    }
    if (expression.kind !== 'op') return
    const controller = new AbortController()
    const timer = window.setTimeout(() => {
      calculate(expression, controller.signal).then((outcome) => {
        if (controller.signal.aborted) return
        setPreview(
          outcome.kind === 'ok'
            ? { text: outcome.result, isMessage: false }
            : { text: messageFor(outcome), isMessage: true },
        )
      })
    }, PREVIEW_DELAY_MS)
    return () => {
      window.clearTimeout(timer)
      controller.abort()
      setPreview(null)
    }
  }, [phase, tokens])

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (event.defaultPrevented || event.isComposing || isEditable(event.target)) return
      if (event.ctrlKey || event.metaKey || event.altKey) return
      if (event.target instanceof HTMLButtonElement && (event.key === 'Enter' || event.key === ' ')) return
      const key = KEYBOARD.get(event.key)
      if (!key) return
      // Holding Enter must not resend after every failed response.
      if (event.repeat && key.type === 'equals') return
      if (PREVENT_DEFAULT.has(event.key)) event.preventDefault()
      dispatch({ type: 'key', key })
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [])

  const message = state.hint ?? (state.failure ? messageFor(state.failure) : null)

  return (
    <main className="calculator">
      <Display
        tokens={tokens}
        result={state.result}
        pending={phase === 'pending'}
        message={message}
        preview={preview ?? loneNumber(phase, tokens)}
      />
      <Keypad onKey={(key) => dispatch({ type: 'key', key })} pending={phase === 'pending'} />
    </main>
  )
}

// A lone number needs no service call: the result line shows it as typed.
function loneNumber(phase: string, tokens: Token[]): { text: string; isMessage: boolean } | null {
  const [only] = tokens
  if (phase !== 'editing' || tokens.length !== 1 || only.kind !== 'number' || !/\d/.test(only.text)) return null
  return { text: only.text, isMessage: false }
}
