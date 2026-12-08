import type { Expression, Op } from '../api/types'
import type { Token } from './tokens'

const LEVEL: Record<Op, number> = {
  add: 1,
  subtract: 1,
  multiply: 2,
  divide: 2,
  percentage: 2,
  power: 3,
  root: 3,
}
const RIGHT_GROUPED_LEVEL = 3
const SQUARE_ROOT_DEGREE: Expression = { kind: 'number', digits: '2' }

/**
 * Builds the expression tree for tokens that alternate operand, operator, ... and end with an operand.
 * An operand is a number or a `√` prefix followed by an operand.
 * The keypad reducer only sends such token lists, so any other input is a caller bug and throws.
 * Number text is passed through unchanged: `serialize` drops a trailing point when writing the request.
 */
export function toExpression(tokens: Token[]): Expression {
  let pos = 0
  const at = (index: number): Token | undefined => tokens[index]

  function operand(): Expression {
    const token = at(pos)
    if (token?.kind === 'sqrt') {
      pos += 1
      return { kind: 'op', op: 'root', a: SQUARE_ROOT_DEGREE, b: operand() }
    }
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
      const level = LEVEL[token.op]
      const right = climb(level === RIGHT_GROUPED_LEVEL ? level : level + 1)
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
