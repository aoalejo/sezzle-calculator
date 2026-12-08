import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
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

async function expectStatus(text: string) {
  await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent(text))
}

beforeEach(() => {
  fetchMock.mockReset()
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('Calculator from the user side', () => {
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

    for (let i = 0; i < 5; i++) {
      await user.tab()
    }
    expect(button('seven')).toHaveFocus()
    await user.keyboard('{Enter}')

    expect(expression()).toHaveTextContent(/^7$/)
    expect(fetchMock).not.toHaveBeenCalled()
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
