import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { calculate, TIMEOUT_MS } from './calculate'
import { serialize } from './serialize'
import type { Expression } from './types'

const num = (digits: string): Expression => ({ kind: 'number', digits })
const sum: Expression = {
  kind: 'op',
  op: 'add',
  a: num('1'),
  b: { kind: 'op', op: 'multiply', a: num('2'), b: num('5') },
}

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json; charset=utf-8' },
  })

const stubFetchResponse = (response: Response) => {
  const fetchMock = vi.fn<typeof fetch>(() => Promise.resolve(response))
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

/** A fetch that only settles when its signal aborts, like a request to a server that never answers. */
const stubHangingFetch = () => {
  const fetchMock = vi.fn(
    (_url: string, init: RequestInit) =>
      new Promise<Response>((_resolve, reject) => {
        const abortError = () => new DOMException('The operation was aborted.', 'AbortError')
        if (init.signal?.aborted) {
          reject(abortError())
          return
        }
        init.signal?.addEventListener('abort', () => reject(abortError()))
      }),
  )
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

describe('calculate', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it('returns the result of a 200 response', async () => {
    stubFetchResponse(json(200, { result: '11' }))
    await expect(calculate(sum)).resolves.toEqual({ kind: 'ok', result: '11' })
  })

  it('keeps a long decimal result as text', async () => {
    stubFetchResponse(json(200, { result: '0.3333333333' }))
    await expect(calculate(num('1'))).resolves.toEqual({ kind: 'ok', result: '0.3333333333' })
  })

  it('treats a malformed result as unavailable', async () => {
    stubFetchResponse(json(200, { result: '1e5' }))
    await expect(calculate(sum)).resolves.toEqual({ kind: 'unavailable' })
  })

  it('treats a 200 without a string result as unavailable', async () => {
    stubFetchResponse(json(200, { result: 11 }))
    await expect(calculate(sum)).resolves.toEqual({ kind: 'unavailable' })
  })

  it('returns the service error of a 422', async () => {
    stubFetchResponse(
      json(422, { error: { code: 'DIVISION_BY_ZERO', message: 'divide: division by zero' } }),
    )
    await expect(calculate(sum)).resolves.toEqual({
      kind: 'error',
      code: 'DIVISION_BY_ZERO',
      message: 'divide: division by zero',
    })
  })

  it('returns the service error of a 400', async () => {
    stubFetchResponse(
      json(400, { error: { code: 'INVALID_EXPRESSION', message: 'a must be a number' } }),
    )
    await expect(calculate(sum)).resolves.toEqual({
      kind: 'error',
      code: 'INVALID_EXPRESSION',
      message: 'a must be a number',
    })
  })

  it('returns the service error of a JSON 500', async () => {
    stubFetchResponse(json(500, { error: { code: 'INTERNAL_ERROR', message: 'internal error' } }))
    await expect(calculate(sum)).resolves.toEqual({
      kind: 'error',
      code: 'INTERNAL_ERROR',
      message: 'internal error',
    })
  })

  it('treats an empty 500 as unavailable', async () => {
    stubFetchResponse(new Response('', { status: 500 }))
    await expect(calculate(sum)).resolves.toEqual({ kind: 'unavailable' })
  })

  it('treats an HTML 502 as unavailable', async () => {
    stubFetchResponse(
      new Response('<html><body>Bad Gateway</body></html>', {
        status: 502,
        headers: { 'Content-Type': 'text/html' },
      }),
    )
    await expect(calculate(sum)).resolves.toEqual({ kind: 'unavailable' })
  })

  it('treats a JSON error with the wrong shape as unavailable', async () => {
    stubFetchResponse(json(500, { error: 'boom' }))
    await expect(calculate(sum)).resolves.toEqual({ kind: 'unavailable' })
  })

  it('treats a network error as unavailable', async () => {
    vi.stubGlobal('fetch', vi.fn(() => Promise.reject(new TypeError('Failed to fetch'))))
    await expect(calculate(sum)).resolves.toEqual({ kind: 'unavailable' })
  })

  it('aborts a request that does not answer within TIMEOUT_MS', async () => {
    stubHangingFetch()
    const pending = calculate(sum)
    await vi.advanceTimersByTimeAsync(TIMEOUT_MS - 1)
    let settled = false
    void pending.then(() => (settled = true))
    await vi.advanceTimersByTimeAsync(0)
    expect(settled).toBe(false)
    await vi.advanceTimersByTimeAsync(1)
    await expect(pending).resolves.toEqual({ kind: 'unavailable' })
  })

  it('aborts a request when the caller aborts', async () => {
    stubHangingFetch()
    const caller = new AbortController()
    const pending = calculate(sum, caller.signal)
    caller.abort()
    await expect(pending).resolves.toEqual({ kind: 'unavailable' })
  })

  it('returns unavailable at once when the caller signal is already aborted', async () => {
    const fetchMock = stubHangingFetch()
    const caller = new AbortController()
    caller.abort()
    await expect(calculate(sum, caller.signal)).resolves.toEqual({ kind: 'unavailable' })
    expect(fetchMock).not.toHaveBeenCalled()
    expect(vi.getTimerCount()).toBe(0)
  })

  it('treats a 200 with a non-JSON body as unavailable', async () => {
    stubFetchResponse(new Response('not json', { status: 200 }))
    await expect(calculate(sum)).resolves.toEqual({ kind: 'unavailable' })
  })

  it('treats a 422 with a non-JSON body as unavailable', async () => {
    stubFetchResponse(new Response('<html>Unprocessable</html>', { status: 422 }))
    await expect(calculate(sum)).resolves.toEqual({ kind: 'unavailable' })
  })

  it('treats a 204 without a body as unavailable', async () => {
    stubFetchResponse(new Response(null, { status: 204 }))
    await expect(calculate(sum)).resolves.toEqual({ kind: 'unavailable' })
  })

  it('treats a 302 without a body as unavailable', async () => {
    stubFetchResponse(new Response(null, { status: 302 }))
    await expect(calculate(sum)).resolves.toEqual({ kind: 'unavailable' })
  })

  it('treats an expression with invalid digits as unavailable without calling fetch', async () => {
    const fetchMock = stubFetchResponse(json(200, { result: '11' }))
    const invalid: Expression = { kind: 'op', op: 'add', a: num('1e5'), b: num('2') }
    await expect(calculate(invalid)).resolves.toEqual({ kind: 'unavailable' })
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('clears its timer after a completed request', async () => {
    stubFetchResponse(json(200, { result: '11' }))
    await calculate(sum)
    expect(vi.getTimerCount()).toBe(0)
  })

  it('clears its timer after a timeout', async () => {
    stubHangingFetch()
    const pending = calculate(sum)
    await vi.advanceTimersByTimeAsync(TIMEOUT_MS)
    await expect(pending).resolves.toEqual({ kind: 'unavailable' })
    expect(vi.getTimerCount()).toBe(0)
  })

  it('clears its timer after the caller aborts', async () => {
    stubHangingFetch()
    const caller = new AbortController()
    const pending = calculate(sum, caller.signal)
    caller.abort()
    await expect(pending).resolves.toEqual({ kind: 'unavailable' })
    expect(vi.getTimerCount()).toBe(0)
  })

  it('clears its timer after a network error', async () => {
    vi.stubGlobal('fetch', vi.fn(() => Promise.reject(new TypeError('Failed to fetch'))))
    await expect(calculate(sum)).resolves.toEqual({ kind: 'unavailable' })
    expect(vi.getTimerCount()).toBe(0)
  })

  it('sends a POST with the JSON header and the serialized body', async () => {
    const fetchMock = stubFetchResponse(json(200, { result: '11' }))
    await calculate(sum)
    expect(fetchMock).toHaveBeenCalledTimes(1)
    const [url, init] = fetchMock.mock.calls[0]
    expect(url).toBe('/api/v1/calculate')
    expect(init?.method).toBe('POST')
    expect(init?.headers).toEqual({ 'Content-Type': 'application/json' })
    expect(init?.body).toBe(serialize(sum))
    expect(init?.signal).toBeInstanceOf(AbortSignal)
  })
})
