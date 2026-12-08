import { useEffect, useReducer } from 'react'
import { calculate } from '../api/calculate'
import { reduce } from '../calculator/keypad'
import { messageFor } from '../calculator/messages'
import { toExpression } from '../calculator/toExpression'
import { initialState } from '../calculator/tokens'
import { Display } from './Display'
import { Keypad } from './Keypad'
import './Calculator.css'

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

  const message = state.hint ?? (state.failure ? messageFor(state.failure) : null)

  return (
    <main className="calculator">
      <Display tokens={tokens} result={state.result} pending={phase === 'pending'} message={message} />
      <Keypad onKey={(key) => dispatch({ type: 'key', key })} pending={phase === 'pending'} />
    </main>
  )
}
