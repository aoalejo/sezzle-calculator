export function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

/** A fetch that only settles when its signal aborts, like a request to a server that never answers. */
export function hangingFetch(_url: string, init: RequestInit): Promise<Response> {
  return new Promise((_resolve, reject) => {
    const abortError = () => new DOMException('The operation was aborted.', 'AbortError')
    if (init.signal?.aborted) {
      reject(abortError())
      return
    }
    init.signal?.addEventListener('abort', () => reject(abortError()))
  })
}
