import { useLayoutEffect, useRef } from 'react'
import type { Op } from '../api/types'
import type { Token } from '../calculator/tokens'

const symbols: Record<Op, string> = {
  add: '+',
  subtract: '−',
  multiply: '×',
  divide: '÷',
  power: '^',
  root: 'ˣ√',
  percentage: '% of',
}

function symbolOf(token: Token): string {
  switch (token.kind) {
    case 'number':
      return token.text
    case 'operator':
      return symbols[token.op]
    case 'sqrt':
      return '√'
  }
}

export function Display(props: {
  tokens: Token[]
  result: string | null
  message: string | null
  pending: boolean
}) {
  const { tokens, result, message, pending } = props
  const expression = tokens.map((token, i) => symbolOf(token) + (token.kind === 'sqrt' || i === tokens.length - 1 ? '' : ' ')).join('')
  const status = pending ? 'Calculating…' : (message ?? result ?? '')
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
