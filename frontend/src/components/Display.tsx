import { useLayoutEffect, useRef } from 'react'
import type { Op } from '../api/types'
import type { Token } from '../calculator/tokens'
import { Spinner } from './Spinner'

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

// √ is attached to what follows it; every other token is separated by a space.
function formatExpression(tokens: Token[]): string {
  return tokens
    .map((token, i) => symbolOf(token) + (token.kind === 'sqrt' || i === tokens.length - 1 ? '' : ' '))
    .join('')
}

export function Display(props: {
  tokens: Token[]
  result: string | null
  message: string | null
  pending: boolean
  preview?: { text: string; isMessage: boolean } | null
}) {
  const { tokens, result, message, pending, preview = null } = props
  const expression = formatExpression(tokens)
  const settled = message ?? result
  const previewed = settled === null && !pending && preview !== null
  const typing = settled === null && !pending && !previewed && tokens.length > 0
  const status = settled ?? (previewed ? preview.text : typing ? '' : '0')
  const isMessage = message !== null || previewed && preview.isMessage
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
      <div
        className={isMessage ? 'display-result display-message' : 'display-result'}
        role="status"
        aria-live="polite"
        ref={statusRef}
      >
        {pending ? (
          <>
            <Spinner />
            <span className="visually-hidden">Calculating…</span>
          </>
        ) : typing ? (
          <Spinner />
        ) : (
          status
        )}
      </div>
    </div>
  )
}
