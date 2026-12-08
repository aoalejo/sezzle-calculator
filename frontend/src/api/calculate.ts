import { serialize } from './serialize'
import type { CalcOutcome, Expression } from './types'

/** How long one calculation request may take before it is reported as unavailable. */
export const TIMEOUT_MS = 5000

const RESULT = /^-?(0|[1-9]\d*)(\.\d*[1-9])?$/

const UNAVAILABLE: CalcOutcome = { kind: 'unavailable' }

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

function outcomeFrom(status: number, body: unknown): CalcOutcome {
  if (!isRecord(body)) return UNAVAILABLE
  if (status === 200) {
    return typeof body.result === 'string' && RESULT.test(body.result)
      ? { kind: 'ok', result: body.result }
      : UNAVAILABLE
  }
  if (status >= 400 && isRecord(body.error)) {
    const { code, message } = body.error
    if (typeof code === 'string' && typeof message === 'string') {
      return { kind: 'error', code, message }
    }
  }
  return UNAVAILABLE
}

/** Sends an expression to the service; never throws, and reports every failure as an outcome. */
export async function calculate(e: Expression, signal?: AbortSignal): Promise<CalcOutcome> {
  if (signal?.aborted) return UNAVAILABLE
  const controller = new AbortController()
  const abort = () => controller.abort()
  const timer = setTimeout(abort, TIMEOUT_MS)
  signal?.addEventListener('abort', abort)
  try {
    // A serializer failure (invalid digits) is reported as unavailable on purpose, so calculate never throws.
    const response = await fetch('/api/v1/calculate', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: serialize(e),
      signal: controller.signal,
    })
    return outcomeFrom(response.status, await response.json())
  } catch {
    return UNAVAILABLE
  } finally {
    clearTimeout(timer)
    signal?.removeEventListener('abort', abort)
  }
}
