import { describe, expect, it } from 'vitest'
import type { CalcOutcome, Op } from '../api/types'
import { HINT_INCOMPLETE, MAX_OPERATORS, reduce } from './keypad'
import { toExpression } from './toExpression'
import { initialState, type Action, type Digit, type Key, type KeypadState, type Token } from './tokens'

const press = (key: Key): Action => ({ type: 'key', key })
const digit = (value: Digit): Key => ({ type: 'digit', digit: value })
const operator = (op: Op): Key => ({ type: 'operator', op })
const point: Key = { type: 'point' }
const sqrt: Key = { type: 'sqrt' }
const sign: Key = { type: 'sign' }
const equals: Key = { type: 'equals' }
const clear: Key = { type: 'clear' }
const backspace: Key = { type: 'backspace' }

const num = (text: string, frozen = false): Token => ({ kind: 'number', text, frozen })
const oper = (op: Op): Token => ({ kind: 'operator', op })
const root: Token = { kind: 'sqrt' }

const stateOf = (fields: Partial<KeypadState>): KeypadState => ({ ...initialState, ...fields })

const digitsOf = (text: string): Key[] => [...text].map((ch) => digit(ch as Digit))

/** `count` operators, each followed by the number 1, starting and ending after a number. */
const withOperators = (count: number): Token[] => {
  const tokens: Token[] = [num('1')]
  for (let i = 0; i < count; i++) tokens.push(oper('add'), num('1'))
  return tokens
}

const answer = (requestId: number, outcome: CalcOutcome): Action => ({ type: 'response', requestId, outcome })
const ok = (result: string): CalcOutcome => ({ kind: 'ok', result })
const divisionByZero: CalcOutcome = { kind: 'error', code: 'DIVISION_BY_ZERO', message: 'Cannot divide by zero' }
const unavailable: CalcOutcome = { kind: 'unavailable' }

const typeKeys = (keys: Key[]): KeypadState =>
  keys.reduce((state, key) => reduce(state, press(key)), initialState)

type Row = {
  name: string
  start: Partial<KeypadState>
  action: Action
  expected: Partial<KeypadState>
}

/** Runs one row: the result must equal the expected fields over the start, and the input must not change. */
function checkRow({ start, action, expected }: Row): void {
  const input = stateOf(start)
  const before = structuredClone(input)

  expect(reduce(input, action)).toEqual(stateOf({ ...start, ...expected }))
  expect(input).toEqual(before)
}

const expressionTokens: Token[] = [num('1'), oper('add'), num('2')]

const equalsRows: Row[] = [
  { name: 'equals on an empty expression is ignored', start: {}, action: press(equals), expected: {} },
  { name: 'equals after an operator asks for the rest', start: { tokens: [num('1'), oper('add')] }, action: press(equals), expected: { hint: HINT_INCOMPLETE } },
  { name: 'equals on a lone minus asks for the rest', start: { tokens: [num('-')] }, action: press(equals), expected: { hint: HINT_INCOMPLETE } },
  { name: 'equals on a complete expression sends it', start: { tokens: expressionTokens }, action: press(equals), expected: { phase: 'pending', requestId: 1 } },
  { name: 'equals clears an earlier hint when it sends', start: { tokens: [num('1')], hint: 'Expression too long', requestId: 2 }, action: press(equals), expected: { phase: 'pending', hint: null, requestId: 3 } },
  { name: 'equals sends a frozen result alone', start: { tokens: [num('3', true)] }, action: press(equals), expected: { phase: 'pending', requestId: 1 } },
]

const pendingRows: Row[] = [
  { name: 'pending ignores digits', start: { phase: 'pending', tokens: expressionTokens, requestId: 1 }, action: press(digit('4')), expected: {} },
  { name: 'pending ignores equals', start: { phase: 'pending', tokens: expressionTokens, requestId: 1 }, action: press(equals), expected: {} },
  { name: 'pending ignores backspace', start: { phase: 'pending', tokens: expressionTokens, requestId: 1 }, action: press(backspace), expected: {} },
  { name: 'pending ignores operators', start: { phase: 'pending', tokens: expressionTokens, requestId: 1 }, action: press(operator('multiply')), expected: {} },
  { name: 'pending ignores point', start: { phase: 'pending', tokens: expressionTokens, requestId: 1 }, action: press(point), expected: {} },
  { name: 'pending ignores sign', start: { phase: 'pending', tokens: expressionTokens, requestId: 1 }, action: press(sign), expected: {} },
  { name: 'pending clears on clear and bumps requestId', start: { phase: 'pending', tokens: expressionTokens, requestId: 1 }, action: press(clear), expected: { phase: 'editing', tokens: [], requestId: 2 } },
  { name: 'matching ok response shows the result', start: { phase: 'pending', tokens: expressionTokens, requestId: 1 }, action: answer(1, ok('3')), expected: { phase: 'result', result: '3', failure: null } },
  { name: 'matching error response keeps the tokens', start: { phase: 'pending', tokens: expressionTokens, requestId: 1 }, action: answer(1, divisionByZero), expected: { phase: 'error', failure: divisionByZero } },
  { name: 'matching unavailable response shows the failure', start: { phase: 'pending', tokens: expressionTokens, requestId: 1 }, action: answer(1, unavailable), expected: { phase: 'error', failure: unavailable } },
  { name: 'response with another requestId is ignored', start: { phase: 'pending', tokens: expressionTokens, requestId: 3 }, action: answer(1, ok('3')), expected: {} },
  { name: 'error response with another requestId is ignored', start: { phase: 'pending', tokens: expressionTokens, requestId: 3 }, action: answer(2, divisionByZero), expected: {} },
  { name: 'response while editing is ignored', start: { tokens: expressionTokens, requestId: 1 }, action: answer(1, ok('3')), expected: {} },
  { name: 'response while showing a result is ignored', start: { phase: 'result', tokens: expressionTokens, result: '3', requestId: 1 }, action: answer(1, ok('4')), expected: {} },
]

const resultStart: Partial<KeypadState> = { phase: 'result', tokens: expressionTokens, result: '3', requestId: 1 }

const resultRows: Row[] = [
  { name: 'result: a digit starts a new expression', start: resultStart, action: press(digit('4')), expected: { phase: 'editing', tokens: [num('4')], result: null } },
  { name: 'result: point starts a new expression', start: resultStart, action: press(point), expected: { phase: 'editing', tokens: [num('0.')], result: null } },
  { name: 'result: an operator continues from the frozen result', start: resultStart, action: press(operator('add')), expected: { phase: 'editing', tokens: [num('3', true), oper('add')], result: null } },
  { name: 'result: subtract is an operator, not a sign', start: resultStart, action: press(operator('subtract')), expected: { phase: 'editing', tokens: [num('3', true), oper('subtract')], result: null } },
  { name: 'result: sign negates the frozen result', start: resultStart, action: press(sign), expected: { phase: 'editing', tokens: [num('-3', true)], result: null } },
  { name: 'result: sqrt wraps the frozen result', start: resultStart, action: press(sqrt), expected: { phase: 'editing', tokens: [root, num('3', true)], result: null } },
  { name: 'result: a new operator continues from the frozen result', start: resultStart, action: press(operator('power')), expected: { phase: 'editing', tokens: [num('3', true), oper('power')], result: null } },
  { name: 'result: backspace is ignored', start: resultStart, action: press(backspace), expected: {} },
  { name: 'result: equals is ignored', start: resultStart, action: press(equals), expected: {} },
  { name: 'result: sign on a zero result gives a frozen -0', start: { ...resultStart, result: '0' }, action: press(sign), expected: { phase: 'editing', tokens: [num('-0', true)], result: null } },
  { name: 'result: clear starts over', start: resultStart, action: press(clear), expected: { phase: 'editing', tokens: [], result: null, requestId: 2 } },
]

const errorStart: Partial<KeypadState> = { phase: 'error', tokens: expressionTokens, failure: divisionByZero, requestId: 1 }

const errorRows: Row[] = [
  { name: 'error: a digit clears the message and types on the kept tokens', start: errorStart, action: press(digit('4')), expected: { phase: 'editing', tokens: [num('1'), oper('add'), num('24')], failure: null } },
  { name: 'error: equals sends the kept tokens again', start: errorStart, action: press(equals), expected: { phase: 'pending', failure: null, requestId: 2 } },
  { name: 'error: backspace edits the kept tokens', start: errorStart, action: press(backspace), expected: { phase: 'editing', tokens: [num('1'), oper('add')], failure: null } },
  { name: 'error: an ignored key still clears the message', start: { phase: 'error', tokens: [num('3', true)], failure: divisionByZero, requestId: 1 }, action: press(digit('4')), expected: { phase: 'editing', failure: null } },
  { name: 'error: sqrt edits the kept tokens', start: { ...errorStart, tokens: [num('1'), oper('add')] }, action: press(sqrt), expected: { phase: 'editing', tokens: [num('1'), oper('add'), root], failure: null } },
  { name: 'error: clear starts over', start: errorStart, action: press(clear), expected: { phase: 'editing', tokens: [], failure: null, requestId: 2 } },
  { name: 'error: a response is ignored', start: errorStart, action: answer(1, ok('3')), expected: {} },
]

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
  { name: 'sign is ignored on 0.', start: { tokens: [num('0.')] }, action: press(sign), expected: {} },
  { name: 'sign is ignored on -0.', start: { tokens: [num('-0.')] }, action: press(sign), expected: {} },
  { name: 'sign negates a frozen zero into a frozen -0', start: { tokens: [num('0', true)] }, action: press(sign), expected: { tokens: [num('-0', true)] } },
  { name: 'sign negates 0.5', start: { tokens: [num('0.5')] }, action: press(sign), expected: { tokens: [num('-0.5')] } },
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
  { name: 'operator after 32 operators is ignored with a hint', start: { tokens: withOperators(MAX_OPERATORS) }, action: press(operator('add')), expected: { hint: 'Expression too long' } },
  { name: 'operator replaces an operator even at the cap', start: { tokens: withOperators(MAX_OPERATORS).slice(0, -1) }, action: press(operator('divide')), expected: { tokens: [...withOperators(MAX_OPERATORS).slice(0, -2), oper('divide')] } },

  // backspace
  { name: 'backspace removes one character of an open number', start: { tokens: [num('12')] }, action: press(backspace), expected: { tokens: [num('1')] } },
  { name: 'backspace drops a number with one character', start: { tokens: [num('5')] }, action: press(backspace), expected: { tokens: [] } },
  { name: 'backspace on a lone minus drops it', start: { tokens: [num('-')] }, action: press(backspace), expected: { tokens: [] } },
  { name: 'backspace on a negative number leaves the minus', start: { tokens: [num('-5')] }, action: press(backspace), expected: { tokens: [num('-')] } },
  { name: 'backspace on 0. leaves 0', start: { tokens: [num('0.')] }, action: press(backspace), expected: { tokens: [num('0')] } },
  { name: 'backspace on -0. leaves -0', start: { tokens: [num('-0.')] }, action: press(backspace), expected: { tokens: [num('-0')] } },
  { name: 'backspace on -0 leaves a lone minus', start: { tokens: [num('-0')] }, action: press(backspace), expected: { tokens: [num('-')] } },
  { name: 'backspace drops a frozen number whole', start: { tokens: [num('3', true)] }, action: press(backspace), expected: { tokens: [] } },
  { name: 'backspace drops a trailing operator', start: { tokens: [num('1'), oper('add')] }, action: press(backspace), expected: { tokens: [num('1')] } },
  { name: 'backspace on an empty expression is ignored', start: {}, action: press(backspace), expected: {} },

  // square-root prefix
  { name: 'sqrt on an empty expression is pushed', start: {}, action: press(sqrt), expected: { tokens: [root] } },
  { name: 'sqrt after an operator is pushed', start: { tokens: [num('2'), oper('multiply')] }, action: press(sqrt), expected: { tokens: [num('2'), oper('multiply'), root] } },
  { name: 'sqrt after sqrt is pushed', start: { tokens: [root] }, action: press(sqrt), expected: { tokens: [root, root] } },
  { name: 'sqrt after a number wraps it', start: { tokens: [num('16')] }, action: press(sqrt), expected: { tokens: [root, num('16')] } },
  { name: 'sqrt wraps only the last number', start: { tokens: [num('2'), oper('add'), num('16')] }, action: press(sqrt), expected: { tokens: [num('2'), oper('add'), root, num('16')] } },
  { name: 'sqrt after a prefixed number nests', start: { tokens: [root, num('16')] }, action: press(sqrt), expected: { tokens: [root, root, num('16')] } },
  { name: 'sqrt wraps a negative number', start: { tokens: [num('-4')] }, action: press(sqrt), expected: { tokens: [root, num('-4')] } },
  { name: 'a digit after the wrap extends the number', start: { tokens: [root, num('16')] }, action: press(digit('5')), expected: { tokens: [root, num('165')] } },
  { name: 'backspace after the wrap trims the number', start: { tokens: [root, num('16')] }, action: press(backspace), expected: { tokens: [root, num('1')] } },
  { name: 'backspace on the last digit after the wrap leaves the sqrt', start: { tokens: [root, num('1')] }, action: press(backspace), expected: { tokens: [root] } },
  { name: 'backspace after a wrapped frozen number leaves the sqrt', start: { tokens: [root, num('3', true)] }, action: press(backspace), expected: { tokens: [root] } },
  { name: 'sqrt after a number at the cap hints', start: { tokens: [...Array.from({ length: MAX_OPERATORS }, () => root), num('4')] }, action: press(sqrt), expected: { hint: 'Expression too long' } },
  { name: 'sqrt after a number one below the cap wraps', start: { tokens: [...Array.from({ length: MAX_OPERATORS - 1 }, () => root), num('4')] }, action: press(sqrt), expected: { tokens: [...Array.from({ length: MAX_OPERATORS }, () => root), num('4')] } },
  { name: 'sqrt after a lone minus is ignored', start: { tokens: [num('-')] }, action: press(sqrt), expected: {} },
  { name: 'sqrt after a frozen number wraps it', start: { tokens: [num('2', true)] }, action: press(sqrt), expected: { tokens: [root, num('2', true)] } },
  { name: 'sqrt counts toward the cap and hints at the 33rd', start: { tokens: Array.from({ length: MAX_OPERATORS }, () => root) }, action: press(sqrt), expected: { hint: 'Expression too long' } },
  { name: 'sqrt and operators share the cap', start: { tokens: [num('1'), oper('add'), ...Array.from({ length: MAX_OPERATORS - 1 }, () => root)] }, action: press(sqrt), expected: { hint: 'Expression too long' } },
  { name: 'an operator counts sqrt tokens toward the cap', start: { tokens: [...Array.from({ length: MAX_OPERATORS }, () => root), num('4')] }, action: press(operator('add')), expected: { hint: 'Expression too long' } },
  { name: 'sqrt is pushed one below the cap', start: { tokens: Array.from({ length: MAX_OPERATORS - 1 }, () => root) }, action: press(sqrt), expected: { tokens: Array.from({ length: MAX_OPERATORS }, () => root) } },
  { name: 'subtract after sqrt starts a negative number', start: { tokens: [root] }, action: press(operator('subtract')), expected: { tokens: [root, num('-')] } },
  { name: 'add after sqrt is ignored', start: { tokens: [root] }, action: press(operator('add')), expected: {} },
  { name: 'power after sqrt is ignored', start: { tokens: [root] }, action: press(operator('power')), expected: {} },
  { name: 'a digit after sqrt starts a number', start: { tokens: [root] }, action: press(digit('9')), expected: { tokens: [root, num('9')] } },
  { name: 'point after sqrt starts 0.', start: { tokens: [root] }, action: press(point), expected: { tokens: [root, num('0.')] } },
  { name: 'sign after sqrt is ignored', start: { tokens: [root] }, action: press(sign), expected: {} },
  { name: 'backspace drops a trailing sqrt', start: { tokens: [num('2'), oper('multiply'), root] }, action: press(backspace), expected: { tokens: [num('2'), oper('multiply')] } },
  { name: 'equals after sqrt asks for the rest', start: { tokens: [root] }, action: press(equals), expected: { hint: HINT_INCOMPLETE } },
  { name: 'equals after sqrt and a number sends', start: { tokens: [root, num('16')] }, action: press(equals), expected: { phase: 'pending', requestId: 1 } },
  { name: 'an accepted sqrt clears the hint', start: { hint: HINT_INCOMPLETE }, action: press(sqrt), expected: { tokens: [root], hint: null } },

  // optional operators
  { name: 'power pushes after a number', start: { tokens: [num('2')] }, action: press(operator('power')), expected: { tokens: [num('2'), oper('power')] } },
  { name: 'root pushes after a number', start: { tokens: [num('3')] }, action: press(operator('root')), expected: { tokens: [num('3'), oper('root')] } },
  { name: 'percentage pushes after a number', start: { tokens: [num('15')] }, action: press(operator('percentage')), expected: { tokens: [num('15'), oper('percentage')] } },
  { name: 'power replaces an operator', start: { tokens: [num('2'), oper('add')] }, action: press(operator('power')), expected: { tokens: [num('2'), oper('power')] } },
  { name: 'percentage on an empty expression is ignored', start: {}, action: press(operator('percentage')), expected: {} },
  { name: 'root after a lone minus is ignored', start: { tokens: [num('-')] }, action: press(operator('root')), expected: {} },

  // clear and hints
  { name: 'clear returns to the initial state and bumps requestId', start: { tokens: [num('12'), oper('add')], hint: 'Expression too long', requestId: 4 }, action: press(clear), expected: { tokens: [], hint: null, requestId: 5 } },
  { name: 'an accepted key clears the hint', start: { tokens: [num('1')], hint: 'Expression too long' }, action: press(digit('2')), expected: { tokens: [num('12')], hint: null } },
  { name: 'an ignored key keeps the hint', start: { tokens: [num('3', true)], hint: 'Expression too long' }, action: press(digit('4')), expected: {} },
]

describe('reduce: editing keys', () => {
  it.each(editingRows)('$name', checkRow)
})

describe('reduce: equals, pending, response', () => {
  it.each(equalsRows)('$name', checkRow)
  it.each(pendingRows)('$name', checkRow)
})

describe('reduce: result and error phases', () => {
  it.each(resultRows)('$name', checkRow)
  it.each(errorRows)('$name', checkRow)
})

describe('reduce: request sequences', () => {
  it('sends 1 + 2 × 5 = as one expression', () => {
    const state = typeKeys([digit('1'), operator('add'), digit('2'), operator('multiply'), digit('5'), equals])

    expect(state.phase).toBe('pending')
    expect(state.requestId).toBe(1)
    expect(state.tokens).toEqual([num('1'), oper('add'), num('2'), oper('multiply'), num('5')])
  })

  it('ignores a response for the first request after a clear and a new =', () => {
    const afterFirst = typeKeys([digit('1'), equals, clear, digit('2'), equals])
    const afterStale = reduce(afterFirst, answer(1, ok('1')))
    const afterCurrent = reduce(afterStale, answer(afterFirst.requestId, ok('2')))

    expect(afterFirst.requestId).toBe(3)
    expect(afterStale).toEqual(afterFirst)
    expect(afterCurrent.phase).toBe('result')
    expect(afterCurrent.result).toBe('2')
  })

  it('continues from a result with × 5', () => {
    const pending = typeKeys([digit('1'), operator('add'), digit('2'), equals])
    const shown = reduce(pending, answer(pending.requestId, ok('3')))
    const state = [operator('multiply'), digit('5')].reduce((s, key) => reduce(s, press(key)), shown)

    expect(state.phase).toBe('editing')
    expect(state.tokens).toEqual([num('3', true), oper('multiply'), num('5')])
  })

  it('negates a result with ±', () => {
    const pending = typeKeys([digit('1'), operator('add'), digit('2'), equals])
    const shown = reduce(pending, answer(pending.requestId, ok('3')))
    const state = reduce(shown, press(sign))

    expect(state.phase).toBe('editing')
    expect(state.tokens).toEqual([num('-3', true)])
  })
})

describe('reduce: editing sequences', () => {
  it('types 1 6 √ and sends root(2, 16)', () => {
    const typed = typeKeys([digit('1'), digit('6'), sqrt])
    const sent = reduce(typed, press(equals))

    expect(typed.tokens).toEqual([root, num('16')])
    expect(sent.phase).toBe('pending')
    expect(toExpression(sent.tokens)).toEqual({
      kind: 'op',
      op: 'root',
      a: { kind: 'number', digits: '2' },
      b: { kind: 'number', digits: '16' },
    })
  })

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
    expect(at33.hint).toBe('Expression too long')
    expect(HINT_INCOMPLETE).not.toBe('Expression too long')
  })
})
