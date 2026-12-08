import { describe, expect, it } from 'vitest'
import type { Expression, Op } from '../api/types'
import { toExpression } from './toExpression'
import type { Token } from './tokens'

const num = (text: string, frozen = false): Token => ({ kind: 'number', text, frozen })
const op = (o: Op): Token => ({ kind: 'operator', op: o })
const sqrt: Token = { kind: 'sqrt' }
const lit = (digits: string): Expression => ({ kind: 'number', digits })
const bin = (o: Op, a: Expression, b: Expression): Expression => ({ kind: 'op', op: o, a, b })

describe('toExpression', () => {
  it.each<[string, Token[], Expression]>([
    ['a lone number', [num('42')], lit('42')],
    ['a trailing decimal point keeps its text', [num('5.')], lit('5.')],
    [
      'multiplication binds tighter than addition',
      [num('1'), op('add'), num('2'), op('multiply'), num('5')],
      bin('add', lit('1'), bin('multiply', lit('2'), lit('5'))),
    ],
    [
      'subtraction groups from the left',
      [num('10'), op('subtract'), num('4'), op('subtract'), num('2')],
      bin('subtract', bin('subtract', lit('10'), lit('4')), lit('2')),
    ],
    [
      'division groups from the left',
      [num('8'), op('divide'), num('2'), op('divide'), num('2')],
      bin('divide', bin('divide', lit('8'), lit('2')), lit('2')),
    ],
    [
      'two products around a sum',
      [num('2'), op('multiply'), num('3'), op('add'), num('4'), op('multiply'), num('5')],
      bin('add', bin('multiply', lit('2'), lit('3')), bin('multiply', lit('4'), lit('5'))),
    ],
    [
      'a sum of differences stays left-grouped',
      [num('1'), op('subtract'), num('2'), op('add'), num('3')],
      bin('add', bin('subtract', lit('1'), lit('2')), lit('3')),
    ],
    [
      'a negative number is one operand',
      [num('3'), op('multiply'), num('-2')],
      bin('multiply', lit('3'), lit('-2')),
    ],
    [
      'a negative first number',
      [num('-5'), op('multiply'), num('2')],
      bin('multiply', lit('-5'), lit('2')),
    ],
    [
      'a frozen result is an operand',
      [num('-12.5', true), op('add'), num('1')],
      bin('add', lit('-12.5'), lit('1')),
    ],
    [
      'powers group from the right',
      [num('2'), op('power'), num('3'), op('power'), num('2')],
      bin('power', lit('2'), bin('power', lit('3'), lit('2'))),
    ],
    [
      'a square root binds to the next number',
      [num('2'), op('multiply'), sqrt, num('16')],
      bin('multiply', lit('2'), bin('root', lit('2'), lit('16'))),
    ],
    [
      'percentage shares the level of multiplication',
      [num('15'), op('percentage'), num('200'), op('add'), num('1')],
      bin('add', bin('percentage', lit('15'), lit('200')), lit('1')),
    ],
    [
      'percentage and division group from the left',
      [num('8'), op('divide'), num('2'), op('percentage'), num('50')],
      bin('percentage', bin('divide', lit('8'), lit('2')), lit('50')),
    ],
    [
      'a square root binds to another square root',
      [sqrt, sqrt, num('16')],
      bin('root', lit('2'), bin('root', lit('2'), lit('16'))),
    ],
    [
      'a root with a degree',
      [num('3'), op('root'), num('8'), op('add'), num('1')],
      bin('add', bin('root', lit('3'), lit('8')), lit('1')),
    ],
    [
      'a square root of a negative number',
      [sqrt, num('-4')],
      bin('root', lit('2'), lit('-4')),
    ],
    [
      'a square root binds tighter than a power',
      [sqrt, num('16'), op('power'), num('2')],
      bin('power', bin('root', lit('2'), lit('16')), lit('2')),
    ],
    [
      'a power binds tighter than multiplication',
      [num('2'), op('multiply'), num('3'), op('power'), num('2')],
      bin('multiply', lit('2'), bin('power', lit('3'), lit('2'))),
    ],
  ])('builds the tree for %s', (_name, tokens, expected) => {
    expect(toExpression(tokens)).toEqual(expected)
  })

  it.each<[string, Token[]]>([
    ['no tokens', []],
    ['a number that ends with an operator', [num('1'), op('add')]],
    ['a lone minus at the end', [num('1'), op('multiply'), num('-')]],
    ['a lone minus alone', [num('-')]],
    ['two numbers in a row', [num('1'), num('2')]],
    ['two operators in a row', [num('1'), op('add'), op('multiply'), num('2')]],
    ['an operator at the start', [op('add'), num('1')]],
    ['a square root at the end', [num('1'), op('add'), sqrt]],
    ['a square root after a number', [num('1'), sqrt, num('2')]],
  ])('throws for %s', (_name, tokens) => {
    expect(() => toExpression(tokens)).toThrow(Error)
  })
})
