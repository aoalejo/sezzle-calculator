import type { Expression, Op } from '../api/types'
import type { Token } from './tokens'

const LEVEL: Record<Op, number> = { add: 1, subtract: 1, multiply: 2, divide: 2 }

/**
 * Builds the expression tree for tokens that alternate number, operator, ... and end with a number.
 * The keypad reducer only sends such token lists, so any other input is a caller bug and throws.
 * Number text is passed through unchanged: `serialize` drops a trailing point when writing the request.
 */
export function toExpression(tokens: Token[]): Expression {
  let pos = 0
  const at = (index: number): Token | undefined => tokens[index]

  function operand(): Expression {
    const token = at(pos)
    if (token?.kind !== 'number' || token.text === '-') {
      throw new Error(`expected a number at token ${pos}`)
    }
    pos += 1
    return { kind: 'number', digits: token.text }
  }

  function climb(minLevel: number): Expression {
    let left = operand()
    let token = at(pos)
    while (token?.kind === 'operator' && LEVEL[token.op] >= minLevel) {
      pos += 1
      const right = climb(LEVEL[token.op] + 1)
      left = { kind: 'op', op: token.op, a: left, b: right }
      token = at(pos)
    }
    return left
  }

  const tree = climb(1)
  if (pos !== tokens.length) {
    throw new Error(`unexpected token at ${pos}`)
  }
  return tree
}
