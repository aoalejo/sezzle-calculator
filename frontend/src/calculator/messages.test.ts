import { describe, expect, it } from 'vitest'
import type { ErrorCode } from '../api/types'
import { messageFor } from './messages'

describe('messageFor', () => {
  it.each<[ErrorCode, string]>([
    ['DIVISION_BY_ZERO', 'Cannot divide by zero'],
    ['RESULT_OUT_OF_RANGE', 'Result out of range'],
    ['NUMBER_OUT_OF_RANGE', 'Number out of range'],
    ['EXPRESSION_TOO_DEEP', 'Expression too long'],
    ['INVALID_EXPRESSION', 'Invalid expression'],
    ['INVALID_NUMBER', 'Invalid number'],
    ['UNKNOWN_OPERATION', 'Operation not supported by the server'],
    ['INVALID_JSON', 'The server could not read the request'],
    ['BODY_TOO_LARGE', 'Expression too large'],
    ['NOT_FOUND', 'Calculator service not found'],
    ['METHOD_NOT_ALLOWED', 'Request rejected by the server'],
    ['INTERNAL_ERROR', 'Server error. Try again.'],
    ['NO_REAL_RESULT', 'No real result'],
    ['INVALID_ROOT_DEGREE', 'Root degree must be a whole number of 2 or more'],
  ])('shows the text for %s', (code, text) => {
    expect(messageFor({ kind: 'error', code, message: 'server text' })).toBe(text)
  })

  it.each<[string, string]>([
    ['a code this client does not know', 'SOMETHING_NEW'],
    ['an inherited object property name', 'constructor'],
  ])('shows the generic text for %s', (_name, code) => {
    expect(messageFor({ kind: 'error', code, message: 'server text' })).toBe(
      'Something went wrong. Try again.',
    )
  })

  it('shows the unavailable text when the service cannot be reached', () => {
    expect(messageFor({ kind: 'unavailable' })).toBe('Service unavailable. Try again.')
  })
})
