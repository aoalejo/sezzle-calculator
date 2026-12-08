import { act, render } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { Spinner } from './Spinner'

describe('Spinner', () => {
  afterEach(() => {
    vi.useRealTimers()
  })

  it('cycles through the braille frames and is hidden from assistive technology', () => {
    vi.useFakeTimers()
    const { container } = render(<Spinner />)
    const span = container.querySelector('span')!
    expect(span).toHaveAttribute('aria-hidden', 'true')
    expect(span.textContent).toBe('⠟')
    act(() => {
      vi.advanceTimersByTime(80)
    })
    expect(span.textContent).toBe('⠯')
    act(() => {
      vi.advanceTimersByTime(80 * 5)
    })
    expect(span.textContent).toBe('⠟')
  })

  it('stays on the first frame when the user prefers reduced motion', () => {
    vi.useFakeTimers()
    vi.stubGlobal('matchMedia', (query: string) => ({ matches: query.includes('reduce') }))
    const { container } = render(<Spinner />)
    act(() => {
      vi.advanceTimersByTime(400)
    })
    expect(container.textContent).toBe('⠟')
    vi.unstubAllGlobals()
  })
})
