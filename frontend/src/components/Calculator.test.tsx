import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { TIMEOUT_MS } from '../api/calculate'
import { Calculator } from './Calculator'

const fetchMock = vi.fn<(url: string, init: RequestInit) => Promise<Response>>()

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), { status })
}

function sentBody(call = 0): string {
  return fetchMock.mock.calls[call][1].body as string
}

function button(name: string): HTMLElement {
  return screen.getByRole('button', { name })
}

async function press(user: ReturnType<typeof userEvent.setup>, ...names: string[]) {
  for (const name of names) {
    await user.click(button(name))
  }
}

// The status text without the decorative braille spinner frames (U+2800–U+28FF).
const statusText = () => (screen.getByRole('status').textContent ?? '').replace(/[\u2800-\u28ff]/g, '')

async function expectStatus(text: string) {
  await waitFor(() => expect(statusText()).toBe(text))
}

beforeEach(() => {
  fetchMock.mockReset()
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('Calculator from the user side', () => {
  it('keeps 0 on the result line while typing and after starting a new expression', async () => {
    fetchMock.mockResolvedValueOnce(json({ result: '3' }))
    const user = userEvent.setup()
    render(<Calculator />)

    await press(user, 'one', 'add')
    expect(screen.getByRole('group', { name: 'expression' })).toHaveTextContent('1 +')
    expect(screen.getByRole('status').textContent).toBe('0')
    await press(user, 'two', 'equals')
    await expectStatus('3')
    await press(user, 'seven')
    expect(screen.getByRole('status').textContent).toBe('0')
  })

  it('evaluates 1 + 2 × 5 with multiplication first', async () => {
    fetchMock.mockResolvedValueOnce(json({ result: '11' }))
    const user = userEvent.setup()
    render(<Calculator />)

    await press(user, 'one', 'add', 'two', 'multiply', 'five', 'equals')

    await expectStatus('11')
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(fetchMock.mock.calls[0][0]).toBe('/api/v1/calculate')
    expect(sentBody()).toBe(
      '{"expression":{"op":"add","a":1,"b":{"op":"multiply","a":2,"b":5}}}',
    )
  })

  it('shows Calculating… and disables every key but clear while a request is pending', async () => {
    let answer!: (response: Response) => void
    fetchMock.mockReturnValueOnce(new Promise<Response>((resolve) => (answer = resolve)))
    const user = userEvent.setup()
    render(<Calculator />)

    await press(user, 'one', 'add', 'two', 'equals')

    await expectStatus('Calculating…')
    for (const name of ['one', 'add', 'equals', 'zero', 'backspace', 'toggle sign', 'decimal point']) {
      expect(button(name)).toHaveAttribute('aria-disabled', 'true')
    }
    expect(button('clear')).not.toHaveAttribute('aria-disabled')

    answer(json({ result: '3' }))
    await expectStatus('3')
    expect(button('one')).not.toHaveAttribute('aria-disabled')
  })

  it('keeps the first result as the left operand of the next calculation', async () => {
    fetchMock.mockResolvedValueOnce(json({ result: '3' }))
    fetchMock.mockResolvedValueOnce(json({ result: '15' }))
    const user = userEvent.setup()
    render(<Calculator />)

    await press(user, 'one', 'add', 'two', 'equals')
    await expectStatus('3')
    await press(user, 'multiply', 'five', 'equals')

    await expectStatus('15')
    expect(sentBody(1)).toBe('{"expression":{"op":"multiply","a":3,"b":5}}')
  })

  it('shows 0.3 for 0.1 + 0.2 and sends the digits as typed', async () => {
    fetchMock.mockResolvedValueOnce(json({ result: '0.3' }))
    const user = userEvent.setup()
    render(<Calculator />)

    await press(user, 'zero', 'decimal point', 'one', 'add', 'zero', 'decimal point', 'two', 'equals')

    await expectStatus('0.3')
    expect(sentBody()).toBe('{"expression":{"op":"add","a":0.1,"b":0.2}}')
  })
})

function expression(): HTMLElement {
  return screen.getByRole('group', { name: 'expression' })
}

describe('Calculator with the physical keyboard', () => {
  it('evaluates 2+3 when Enter is pressed', async () => {
    fetchMock.mockResolvedValueOnce(json({ result: '5' }))
    const user = userEvent.setup()
    render(<Calculator />)

    await user.keyboard('2+3{Enter}')

    await expectStatus('5')
    expect(sentBody()).toBe('{"expression":{"op":"add","a":2,"b":3}}')
  })

  it('sends a negative first operand typed with the keyboard', async () => {
    fetchMock.mockResolvedValueOnce(json({ result: '-10' }))
    const user = userEvent.setup()
    render(<Calculator />)

    await user.keyboard('-5*2{Enter}')

    await expectStatus('-10')
    expect(sentBody()).toBe('{"expression":{"op":"multiply","a":-5,"b":2}}')
  })

  it('maps x to multiply and = to equals', async () => {
    fetchMock.mockResolvedValueOnce(json({ result: '6' }))
    const user = userEvent.setup()
    render(<Calculator />)

    await user.keyboard('2x3=')

    await expectStatus('6')
    expect(sentBody()).toBe('{"expression":{"op":"multiply","a":2,"b":3}}')
  })

  it('clears the expression on Escape without sending anything', async () => {
    const user = userEvent.setup()
    render(<Calculator />)

    await user.keyboard('1+2')
    expect(expression()).toHaveTextContent('1 + 2')
    await user.keyboard('{Escape}')

    expect(expression()).toHaveTextContent(/^$/)
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('deletes the last digit on Backspace', async () => {
    const user = userEvent.setup()
    render(<Calculator />)

    await user.keyboard('12{Backspace}')

    expect(expression()).toHaveTextContent(/^1$/)
  })

  it('types 7 without sending when a focused key is activated with Enter', async () => {
    const user = userEvent.setup()
    render(<Calculator />)

    for (let i = 0; i < 9; i++) {
      await user.tab()
    }
    expect(button('seven')).toHaveFocus()
    await user.keyboard('{Enter}')

    expect(expression()).toHaveTextContent(/^7$/)
    expect(fetchMock).not.toHaveBeenCalled()
  })
})

describe('Calculator optional operations', () => {
  it.each<[string, string[], string]>([
    ['2 ^ 10 =', ['two', 'power', 'one', 'zero', 'equals'], '{"expression":{"op":"power","a":2,"b":10}}'],
    ['√ 16 =', ['square root', 'one', 'six', 'equals'], '{"expression":{"op":"root","a":2,"b":16}}'],
    ['3 ˣ√ 8 =', ['three', 'root', 'eight', 'equals'], '{"expression":{"op":"root","a":3,"b":8}}'],
    ['15 % of 200 =', ['one', 'five', 'percent of', 'two', 'zero', 'zero', 'equals'], '{"expression":{"op":"percentage","a":15,"b":200}}'],
  ])('sends %s as the matching tree', async (_name, keys, body) => {
    fetchMock.mockResolvedValueOnce(json({ result: '30' }))
    const user = userEvent.setup()
    render(<Calculator />)

    await press(user, ...keys)

    await expectStatus('30')
    expect(sentBody()).toBe(body)
  })

  it('shows the square root attached to its operand', async () => {
    const user = userEvent.setup()
    render(<Calculator />)

    await press(user, 'two', 'multiply', 'square root', 'one', 'six')

    expect(screen.getByRole('group', { name: 'expression' }).textContent).toBe('2 × √16')
  })

  it('shows No real result for a 422 NO_REAL_RESULT', async () => {
    fetchMock.mockResolvedValueOnce(
      json({ error: { code: 'NO_REAL_RESULT', message: 'no real result' } }, 422),
    )
    const user = userEvent.setup()
    render(<Calculator />)

    await press(user, 'square root', 'subtract', 'four', 'equals')

    await expectStatus('No real result')
  })

  it('types 2^3 on the physical keyboard', async () => {
    fetchMock.mockResolvedValueOnce(json({ result: '8' }))
    const user = userEvent.setup()
    render(<Calculator />)

    await user.keyboard('2^3{Enter}')

    await expectStatus('8')
    expect(sentBody()).toBe('{"expression":{"op":"power","a":2,"b":3}}')
  })

  it('maps % to percent of on the physical keyboard', async () => {
    fetchMock.mockResolvedValueOnce(json({ result: '30' }))
    const user = userEvent.setup()
    render(<Calculator />)

    await user.keyboard('15%200{Enter}')

    await expectStatus('30')
    expect(sentBody()).toBe('{"expression":{"op":"percentage","a":15,"b":200}}')
  })
})

describe('Calculator errors and local hints', () => {
  it('shows a service error, keeps the expression, and lets the user edit it', async () => {
    fetchMock.mockResolvedValueOnce(
      json({ error: { code: 'DIVISION_BY_ZERO', message: 'division by zero' } }, 422),
    )
    fetchMock.mockResolvedValueOnce(json({ result: '2.5' }))
    const user = userEvent.setup()
    render(<Calculator />)

    await press(user, 'five', 'divide', 'zero', 'equals')

    await expectStatus('Cannot divide by zero')
    expect(expression()).toHaveTextContent('5 ÷ 0')

    await press(user, 'backspace', 'two', 'equals')

    await expectStatus('2.5')
    expect(sentBody(1)).toBe('{"expression":{"op":"divide","a":5,"b":2}}')
  })

  it('shows Complete the expression without sending a request', async () => {
    const user = userEvent.setup()
    render(<Calculator />)

    await press(user, 'two', 'add', 'equals')

    await expectStatus('Complete the expression')
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('ignores an eleventh digit', async () => {
    const user = userEvent.setup()
    render(<Calculator />)

    await user.keyboard('12345678901')

    expect(expression()).toHaveTextContent(/^1234567890$/)
  })

  it('shows Expression too long for a 33rd operator without sending a request', async () => {
    const user = userEvent.setup()
    render(<Calculator />)

    await user.keyboard(`1${'+1'.repeat(32)}`)
    expect(screen.getByRole('status')).not.toHaveTextContent('Expression too long')
    await user.keyboard('+')

    await expectStatus('Expression too long')
    expect(fetchMock).not.toHaveBeenCalled()
  })
})

describe('Calculator when the service fails', () => {
  it('shows unavailable when the request rejects', async () => {
    fetchMock.mockRejectedValueOnce(new TypeError('Failed to fetch'))
    const user = userEvent.setup()
    render(<Calculator />)

    await press(user, 'one', 'add', 'one', 'equals')

    await expectStatus('Service unavailable. Try again.')
  })

  it('shows unavailable for an empty 500 response', async () => {
    fetchMock.mockResolvedValueOnce(new Response('', { status: 500 }))
    const user = userEvent.setup()
    render(<Calculator />)

    await press(user, 'one', 'add', 'one', 'equals')

    await expectStatus('Service unavailable. Try again.')
  })

  it('shows the server error text for a JSON 500', async () => {
    fetchMock.mockResolvedValueOnce(
      json({ error: { code: 'INTERNAL_ERROR', message: 'internal error' } }, 500),
    )
    const user = userEvent.setup()
    render(<Calculator />)

    await press(user, 'one', 'add', 'one', 'equals')

    await expectStatus('Server error. Try again.')
  })

  it('shows unavailable when the request never answers, after the timeout', async () => {
    vi.useFakeTimers()
    try {
      fetchMock.mockImplementation(abortableRequest)
      render(<Calculator />)

      for (const name of ['one', 'add', 'one', 'equals']) {
        fireEvent.click(button(name))
      }
      expect(screen.getByRole('status')).toHaveTextContent('Calculating…')

      await act(() => vi.advanceTimersByTimeAsync(TIMEOUT_MS - 1))
      expect(screen.getByRole('status')).toHaveTextContent('Calculating…')

      await act(() => vi.advanceTimersByTimeAsync(1))
      expect(screen.getByRole('status')).toHaveTextContent('Service unavailable. Try again.')
    } finally {
      vi.useRealTimers()
    }
  })
})

function abortableRequest(_url: string, init: RequestInit): Promise<Response> {
  return new Promise((_resolve, reject) => {
    init.signal?.addEventListener('abort', () => reject(new DOMException('Aborted', 'AbortError')))
  })
}

describe('Calculator cancellation', () => {
  it('clears the display and aborts the request when clear is pressed while pending', async () => {
    fetchMock.mockImplementation(abortableRequest)
    const user = userEvent.setup()
    render(<Calculator />)

    await press(user, 'one', 'add', 'one', 'equals')
    await expectStatus('Calculating…')
    await press(user, 'clear')

    expect(expression()).toHaveTextContent(/^$/)
    expect(screen.getByRole('status')).toHaveTextContent(/^0$/)
    expect(fetchMock.mock.calls[0][1].signal?.aborted).toBe(true)
  })

  it('ignores a late response to a request cancelled by clear', async () => {
    let answerFirst!: (response: Response) => void
    let answerSecond!: (response: Response) => void
    fetchMock
      .mockReturnValueOnce(new Promise<Response>((resolve) => (answerFirst = resolve)))
      .mockReturnValueOnce(new Promise<Response>((resolve) => (answerSecond = resolve)))
    const user = userEvent.setup()
    render(<Calculator />)

    await press(user, 'one', 'add', 'one', 'equals')
    await press(user, 'clear', 'three', 'equals')
    await expectStatus('Calculating…')

    await act(async () => {
      answerSecond(json({ result: '3' }))
    })
    await expectStatus('3')
    await act(async () => {
      answerFirst(json({ result: '2' }))
      await new Promise((resolve) => setTimeout(resolve, 10))
    })

    expect(screen.getByRole('status')).toHaveTextContent('3')
    expect(screen.getByRole('status')).not.toHaveTextContent('2')
  })
})
