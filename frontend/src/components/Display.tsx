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
  const status = pending ? 'Calculating…' : (message ?? result ?? '')

  return (
    <div className="display">
      <div className="display-expression" role="group" aria-label="expression">
        {expression}
      </div>
      <div className="display-result" role="status" aria-live="polite">
        {status}
      </div>
    </div>
  )
}
