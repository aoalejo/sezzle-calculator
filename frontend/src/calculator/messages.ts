import type { ErrorCode } from '../api/types'
import type { Failure } from './tokens'

export const EXPRESSION_TOO_LONG = 'Expression too long'

const MESSAGES: Record<ErrorCode, string> = {
  DIVISION_BY_ZERO: 'Cannot divide by zero',
  RESULT_OUT_OF_RANGE: 'Result out of range',
  NO_REAL_RESULT: 'No real result',
  INVALID_ROOT_DEGREE: 'Root degree must be a whole number of 2 or more',
  NUMBER_OUT_OF_RANGE: 'Number out of range',
  EXPRESSION_TOO_DEEP: EXPRESSION_TOO_LONG,
  INVALID_EXPRESSION: 'Invalid expression',
  INVALID_NUMBER: 'Invalid number',
  UNKNOWN_OPERATION: 'Operation not supported by the server',
  INVALID_JSON: 'The server could not read the request',
  BODY_TOO_LARGE: 'Expression too large',
  NOT_FOUND: 'Calculator service not found',
  METHOD_NOT_ALLOWED: 'Request rejected by the server',
  INTERNAL_ERROR: 'Server error. Try again.',
}

const GENERIC_MESSAGE = 'Something went wrong. Try again.'
const UNAVAILABLE_MESSAGE = 'Service unavailable. Try again.'

function isErrorCode(code: string): code is ErrorCode {
  return Object.prototype.hasOwnProperty.call(MESSAGES, code)
}

/** The text shown to the user for a failed calculation. */
export function messageFor(failure: Failure): string {
  if (failure.kind === 'unavailable') {
    return UNAVAILABLE_MESSAGE
  }
  return isErrorCode(failure.code) ? MESSAGES[failure.code] : GENERIC_MESSAGE
}
