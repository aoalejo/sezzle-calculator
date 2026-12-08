/** An arithmetic operator the service accepts. */
export type Op = 'add' | 'subtract' | 'multiply' | 'divide' | 'power' | 'root' | 'percentage'

/** A number leaf of an expression tree; `digits` is the decimal text sent to the service. */
export type NumberLiteral = { kind: 'number'; digits: string }

/** An operation node with two operand expressions. */
export type Operation = { kind: 'op'; op: Op; a: Expression; b: Expression }

/** An expression tree: a number or an operation over two expressions. */
export type Expression = NumberLiteral | Operation

/** Error codes the service documents in its error catalog. */
export type ErrorCode =
  | 'INVALID_JSON'
  | 'INVALID_EXPRESSION'
  | 'UNKNOWN_OPERATION'
  | 'INVALID_NUMBER'
  | 'NUMBER_OUT_OF_RANGE'
  | 'EXPRESSION_TOO_DEEP'
  | 'DIVISION_BY_ZERO'
  | 'RESULT_OUT_OF_RANGE'
  | 'NO_REAL_RESULT'
  | 'INVALID_ROOT_DEGREE'
  | 'NOT_FOUND'
  | 'METHOD_NOT_ALLOWED'
  | 'BODY_TOO_LARGE'
  | 'INTERNAL_ERROR'

/**
 * The outcome of one calculation request: a result, a service error, or an unreachable service.
 * `code` is a plain string because a newer server may send a code this client does not know;
 * `messageFor` narrows it to `ErrorCode` and shows a generic text for anything else.
 */
export type CalcOutcome =
  | { kind: 'ok'; result: string }
  | { kind: 'error'; code: string; message: string }
  | { kind: 'unavailable' }
