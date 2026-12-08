import { describe, expect, it } from 'vitest'
import type { Op } from '../api/types'
import { HINT_INCOMPLETE, HINT_TOO_LONG, MAX_OPERATORS, reduce } from './keypad'
import { initialState, type Action, type Digit, type Key, type KeypadState, type Token } from './tokens'

const press = (key: Key): Action => ({ type: 'key', key })
const digit = (value: Digit): Key => ({ type: 'digit', digit: value })
const operator = (op: Op): Key => ({ type: 'operator', op })
const point: Key = { type: 'point' }
const sign: Key = { type: 'sign' }
const clear: Key = { type: 'clear' }
const backspace: Key = { type: 'backspace' }

const num = (text: string, frozen = false): Token => ({ kind: 'number', text, frozen })
const oper = (op: Op): Token => ({ kind: 'operator', op })

const stateOf = (fields: Partial<KeypadState>): KeypadState => ({ ...initialState, ...fields })

const digitsOf = (text: string): Key[] => [...text].map((ch) => digit(ch as Digit))

/** `count` operators, each followed by the number 1, starting and ending after a number. */
const withOperators = (count: number): Token[] => {
  const tokens: Token[] = [num('1')]
  for (let i = 0; i < count; i++) tokens.push(oper('add'), num('1'))
  return tokens
}

const typeKeys = (keys: Key[]): KeypadState =>
  keys.reduce((state, key) => reduce(state, press(key)), initialState)

type Row = {
  name: string
  start: Partial<KeypadState>
  action: Action
  expected: Partial<KeypadState>
}

const editingRows: Row[] = [
  // digits
  { name: 'digit on an empty expression starts a number', start: {}, action: press(digit('5')), expected: { tokens: [num('5')] } },
  { name: 'digit after an operator starts a number', start: { tokens: [num('1'), oper('add')] }, action: press(digit('2')), expected: { tokens: [num('1'), oper('add'), num('2')] } },
  { name: 'digit replaces a lone 0', start: { tokens: [num('0')] }, action: press(digit('5')), expected: { tokens: [num('5')] } },
  { name: 'digit 0 on a lone 0 stays 0', start: { tokens: [num('0')] }, action: press(digit('0')), expected: { tokens: [num('0')] } },
  { name: 'digit replaces the 0 of a negative zero and keeps the sign', start: { tokens: [num('-0')] }, action: press(digit('7')), expected: { tokens: [num('-7')] } },
  { name: 'digit completes a lone minus', start: { tokens: [num('-')] }, action: press(digit('2')), expected: { tokens: [num('-2')] } },
  { name: 'digit appends to an open number', start: { tokens: [num('1')] }, action: press(digit('2')), expected: { tokens: [num('12')] } },
  { name: 'digit appends after the point of 0.', start: { tokens: [num('0.')] }, action: press(digit('2')), expected: { tokens: [num('0.2')] } },
  { name: 'digit makes the tenth digit', start: { tokens: [num('123456789')] }, action: press(digit('1')), expected: { tokens: [num('1234567891')] } },
  { name: 'digit is ignored at ten digits', start: { tokens: [num('1234567890')] }, action: press(digit('9')), expected: {} },
  { name: 'digit is ignored at ten digits after 0.', start: { tokens: [num('0.0000000001')] }, action: press(digit('5')), expected: {} },
  { name: 'digit after the sign does not count the sign', start: { tokens: [num('-123456789')] }, action: press(digit('9')), expected: { tokens: [num('-1234567899')] } },
  { name: 'digit is ignored on a frozen number', start: { tokens: [num('3', true)] }, action: press(digit('4')), expected: {} },

  // point
  { name: 'point appends to an open integer', start: { tokens: [num('12')] }, action: press(point), expected: { tokens: [num('12.')] } },
  { name: 'point after a lone minus gives -0.', start: { tokens: [num('-')] }, action: press(point), expected: { tokens: [num('-0.')] } },
  { name: 'point on an empty expression gives 0.', start: {}, action: press(point), expected: { tokens: [num('0.')] } },
  { name: 'point after an operator gives 0.', start: { tokens: [num('2'), oper('multiply')] }, action: press(point), expected: { tokens: [num('2'), oper('multiply'), num('0.')] } },
  { name: 'point on a lone 0 appends the point', start: { tokens: [num('0')] }, action: press(point), expected: { tokens: [num('0.')] } },
  { name: 'point is ignored when the number already has one', start: { tokens: [num('1.5')] }, action: press(point), expected: {} },
  { name: 'point is ignored on a frozen number', start: { tokens: [num('3', true)] }, action: press(point), expected: {} },

  // sign
  { name: 'sign negates an open number', start: { tokens: [num('5')] }, action: press(sign), expected: { tokens: [num('-5')] } },
  { name: 'sign makes a negative number positive', start: { tokens: [num('-5')] }, action: press(sign), expected: { tokens: [num('5')] } },
  { name: 'sign negates a frozen number and keeps it frozen', start: { tokens: [num('3', true)] }, action: press(sign), expected: { tokens: [num('-3', true)] } },
  { name: 'sign negates a number ending in the point', start: { tokens: [num('0.')] }, action: press(sign), expected: { tokens: [num('-0.')] } },
  { name: 'sign is ignored on a lone minus', start: { tokens: [num('-')] }, action: press(sign), expected: {} },
  { name: 'sign is ignored on an empty expression', start: {}, action: press(sign), expected: {} },
  { name: 'sign is ignored after an operator', start: { tokens: [num('1'), oper('add')] }, action: press(sign), expected: {} },

  // operators
  { name: 'add pushes after a number', start: { tokens: [num('1')] }, action: press(operator('add')), expected: { tokens: [num('1'), oper('add')] } },
  { name: 'subtract after a number is an operator', start: { tokens: [num('1')] }, action: press(operator('subtract')), expected: { tokens: [num('1'), oper('subtract')] } },
  { name: 'subtract on an empty expression starts a negative number', start: {}, action: press(operator('subtract')), expected: { tokens: [num('-')] } },
  { name: 'subtract after an operator starts a negative number', start: { tokens: [num('3'), oper('multiply')] }, action: press(operator('subtract')), expected: { tokens: [num('3'), oper('multiply'), num('-')] } },
  { name: 'add on an empty expression is ignored', start: {}, action: press(operator('add')), expected: {} },
  { name: 'multiply after a lone minus is ignored', start: { tokens: [num('-')] }, action: press(operator('multiply')), expected: {} },
  { name: 'subtract after a lone minus is ignored', start: { tokens: [num('-')] }, action: press(operator('subtract')), expected: {} },
  { name: 'operator after an operator replaces it', start: { tokens: [num('1'), oper('add')] }, action: press(operator('multiply')), expected: { tokens: [num('1'), oper('multiply')] } },
  { name: 'add replaces subtract after a number', start: { tokens: [num('1'), oper('subtract')] }, action: press(operator('add')), expected: { tokens: [num('1'), oper('add')] } },
  { name: 'operator is pushed after a frozen number', start: { tokens: [num('3', true)] }, action: press(operator('divide')), expected: { tokens: [num('3', true), oper('divide')] } },
  { name: 'operator is pushed while below the cap', start: { tokens: withOperators(MAX_OPERATORS - 1) }, action: press(operator('add')), expected: { tokens: [...withOperators(MAX_OPERATORS - 1), oper('add')] } },
  { name: 'operator after 32 operators is ignored with a hint', start: { tokens: withOperators(MAX_OPERATORS) }, action: press(operator('add')), expected: { hint: HINT_TOO_LONG } },
  { name: 'operator replaces an operator even at the cap', start: { tokens: withOperators(MAX_OPERATORS).slice(0, -1) }, action: press(operator('divide')), expected: { tokens: [...withOperators(MAX_OPERATORS).slice(0, -2), oper('divide')] } },

  // backspace
  { name: 'backspace removes one character of an open number', start: { tokens: [num('12')] }, action: press(backspace), expected: { tokens: [num('1')] } },
  { name: 'backspace drops a number with one character', start: { tokens: [num('5')] }, action: press(backspace), expected: { tokens: [] } },
  { name: 'backspace on a lone minus drops it', start: { tokens: [num('-')] }, action: press(backspace), expected: { tokens: [] } },
  { name: 'backspace on a negative number leaves the minus', start: { tokens: [num('-5')] }, action: press(backspace), expected: { tokens: [num('-')] } },
  { name: 'backspace on 0. leaves 0', start: { tokens: [num('0.')] }, action: press(backspace), expected: { tokens: [num('0')] } },
  { name: 'backspace drops a frozen number whole', start: { tokens: [num('3', true)] }, action: press(backspace), expected: { tokens: [] } },
  { name: 'backspace drops a trailing operator', start: { tokens: [num('1'), oper('add')] }, action: press(backspace), expected: { tokens: [num('1')] } },
  { name: 'backspace on an empty expression is ignored', start: {}, action: press(backspace), expected: {} },

  // clear and hints
  { name: 'clear returns to the initial state and bumps requestId', start: { tokens: [num('12'), oper('add')], hint: HINT_TOO_LONG, requestId: 4 }, action: press(clear), expected: { tokens: [], hint: null, requestId: 5 } },
  { name: 'an accepted key clears the hint', start: { tokens: [num('1')], hint: HINT_TOO_LONG }, action: press(digit('2')), expected: { tokens: [num('12')], hint: null } },
  { name: 'an ignored key keeps the hint', start: { tokens: [num('3', true)], hint: HINT_TOO_LONG }, action: press(digit('4')), expected: {} },
]

describe('reduce: editing keys', () => {
  it.each(editingRows)('$name', ({ start, action, expected }) => {
    const input = stateOf(start)
    const before = structuredClone(input)

    expect(reduce(input, action)).toEqual(stateOf({ ...start, ...expected }))
    expect(input).toEqual(before)
  })
})

describe('reduce: editing sequences', () => {
  it('types 3 × − 2 as multiply by -2', () => {
    const state = typeKeys([digit('3'), operator('multiply'), operator('subtract'), digit('2')])

    expect(state.tokens).toEqual([num('3'), oper('multiply'), num('-2')])
  })

  it('types − 5 × 2 with a negative first operand', () => {
    const state = typeKeys([operator('subtract'), digit('5'), operator('multiply'), digit('2')])

    expect(state.tokens).toEqual([num('-5'), oper('multiply'), num('2')])
  })

  it('accepts ten fractional digits and ignores the eleventh', () => {
    const typed = typeKeys([digit('0'), point, ...digitsOf('0000000001')])
    const eleventh = reduce(typed, press(digit('5')))

    expect(typed.tokens).toEqual([num('0.0000000001')])
    expect(eleventh).toEqual(typed)
  })

  it('caps the expression at 32 operators and hints on the 33rd', () => {
    const keys: Key[] = [digit('1')]
    for (let i = 0; i < MAX_OPERATORS; i++) keys.push(operator('add'), digit('1'))
    const at32 = typeKeys(keys)
    const at33 = reduce(at32, press(operator('add')))

    expect(at32.tokens.filter((token) => token.kind === 'operator')).toHaveLength(MAX_OPERATORS)
    expect(at33.tokens).toEqual(at32.tokens)
    expect(at33.hint).toBe(HINT_TOO_LONG)
    expect(HINT_INCOMPLETE).not.toBe(HINT_TOO_LONG)
  })
})
