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
