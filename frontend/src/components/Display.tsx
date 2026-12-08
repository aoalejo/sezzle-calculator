import { useLayoutEffect, useRef } from 'react'
import type { Op } from '../api/types'
import type { Token } from '../calculator/tokens'

const symbols: Record<Op, string> = {
  add: '+',
  subtract: '−',
  multiply: '×',
  divide: '÷',
}

export function Display(props: {
  tokens: Token[]
  result: string | null
  message: string | null
  pending: boolean
}) {
  const { tokens, result, message, pending } = props
  const expression = tokens
    .map((token) => (token.kind === 'number' ? token.text : symbols[token.op]))
    .join(' ')
  const empty = tokens.length === 0 && result === null && message === null
  const status = pending ? 'Calculating…' : (message ?? result ?? (empty ? '0' : ''))
  const expressionRef = useRef<HTMLDivElement>(null)
  const statusRef = useRef<HTMLDivElement>(null)

  // Keep the end of long lines in view: the digit just typed, the last digits of a result.
  useLayoutEffect(() => {
    for (const el of [expressionRef.current, statusRef.current]) {
      if (el) el.scrollLeft = el.scrollWidth
    }
  }, [expression, status])

  return (
    <div className="display">
      <div className="display-expression" role="group" aria-label="expression" ref={expressionRef}>
        {expression}
      </div>
      <div className="display-result" role="status" aria-live="polite" ref={statusRef}>
        {status}
      </div>
    </div>
  )
}
