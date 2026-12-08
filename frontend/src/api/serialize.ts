import type { Expression } from './types'

const DIGITS = /^-?(0|[1-9]\d*)(\.\d+)?$/

function serializeNumber(digits: string): string {
  const text = digits.endsWith('.') ? digits.slice(0, -1) : digits
  if (!DIGITS.test(text)) {
    throw new Error(`invalid number digits: ${JSON.stringify(digits)}`)
  }
  return text
}

function serializeNode(e: Expression): string {
  if (e.kind === 'number') return serializeNumber(e.digits)
  return `{"op":"${e.op}","a":${serializeNode(e.a)},"b":${serializeNode(e.b)}}`
}

/** Writes the request body `{"expression": ...}` by hand so every digit reaches the service unchanged. */
export function serialize(e: Expression): string {
  return `{"expression":${serializeNode(e)}}`
}
