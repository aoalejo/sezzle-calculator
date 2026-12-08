import { describe, expect, it } from 'vitest'
import { serialize } from './serialize'
import type { Expression } from './types'

const num = (digits: string): Expression => ({ kind: 'number', digits })

describe('serialize', () => {
  it('serializes a lone number', () => {
    expect(serialize(num('7'))).toBe('{"expression":7}')
  })

  it('serializes 1 + 2 × 5 exactly', () => {
    const e: Expression = {
      kind: 'op',
      op: 'add',
      a: num('1'),
      b: { kind: 'op', op: 'multiply', a: num('2'), b: num('5') },
    }
    expect(serialize(e)).toBe(
      '{"expression":{"op":"add","a":1,"b":{"op":"multiply","a":2,"b":5}}}',
    )
  })

  it('drops a trailing decimal point', () => {
    expect(serialize(num('5.'))).toBe('{"expression":5}')
  })

  it('keeps the sign of a negative zero', () => {
    expect(serialize(num('-0.'))).toBe('{"expression":-0}')
  })

  it('keeps a 30-digit number digit for digit', () => {
    const digits = '123456789012345678901234567890.123456789'
    expect(serialize(num(digits))).toBe(`{"expression":${digits}}`)
  })

  it('serializes a negative number', () => {
    expect(serialize(num('-42.5'))).toBe('{"expression":-42.5}')
  })

  it.each(['', '-', '-.', '1e5', '01', '.5', '1.2.3', '1..', 'NaN', 'Infinity', '+1', ' 1'])(
    'throws on invalid digits %j',
    (digits) => {
      expect(() => serialize(num(digits))).toThrow(Error)
    },
  )

  it('throws when an invalid number is nested in an operation', () => {
    const e: Expression = {
      kind: 'op',
      op: 'divide',
      a: num('1'),
      b: num('2e3'),
    }
    expect(() => serialize(e)).toThrow(Error)
  })

  it('writes output that JSON.parse accepts', () => {
    const e: Expression = {
      kind: 'op',
      op: 'subtract',
      a: num('-0.'),
      b: { kind: 'op', op: 'divide', a: num('10'), b: num('0.25') },
    }
    const parsed: unknown = JSON.parse(serialize(e))
    expect(parsed).toEqual({
      expression: {
        op: 'subtract',
        a: -0,
        b: { op: 'divide', a: 10, b: 0.25 },
      },
    })
  })
})
