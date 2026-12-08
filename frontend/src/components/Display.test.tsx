import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import type { Token } from '../calculator/tokens'
import { Display } from './Display'

const num = (text: string): Token => ({ kind: 'number', text, frozen: false })
const op = (opName: Extract<Token, { kind: 'operator' }>['op']): Token => ({ kind: 'operator', op: opName })

describe('Display', () => {
  it('shows the expression with every operator symbol', () => {
    const tokens: Token[] = [
      num('1'),
      op('add'),
      num('2'),
      op('subtract'),
      num('3'),
      op('multiply'),
      num('4'),
      op('divide'),
      num('-5.5'),
    ]
    render(<Display tokens={tokens} result={null} message={null} pending={false} />)

    expect(screen.getByRole('group', { name: 'expression' })).toHaveTextContent('1 + 2 − 3 × 4 ÷ -5.5')
  })

  it('shows the result on the second line', () => {
    render(<Display tokens={[num('2')]} result="11" message={null} pending={false} />)

    expect(screen.getByRole('status')).toHaveTextContent('11')
  })

  it('shows the message instead of the result when both are set', () => {
    render(<Display tokens={[num('1')]} result="11" message="Cannot divide by zero" pending={false} />)

    expect(screen.getByRole('status')).toHaveTextContent('Cannot divide by zero')
    expect(screen.queryByText('11')).not.toBeInTheDocument()
  })

  it('marks a message so it wraps instead of scrolling like a number', () => {
    const { rerender } = render(<Display tokens={[num('5')]} result="11" message={null} pending={false} />)
    expect(screen.getByRole('status')).not.toHaveClass('display-message')

    rerender(<Display tokens={[num('5')]} result={null} message="Cannot divide by zero" pending={false} />)
    expect(screen.getByRole('status')).toHaveClass('display-message')
  })

  it('shows Calculating while pending', () => {
    render(<Display tokens={[num('1')]} result="11" message={null} pending />)

    expect(screen.getByRole('status')).toHaveTextContent('Calculating…')
    expect(screen.getByRole('status').querySelector('[aria-hidden="true"]')).not.toBeNull()
    expect(screen.queryByText('11')).not.toBeInTheDocument()
  })

  it('marks the result line as a polite live status', () => {
    render(<Display tokens={[]} result="0.3" message={null} pending={false} />)

    const status = screen.getByRole('status')
    expect(status).toHaveTextContent('0.3')
    expect(status).toHaveAttribute('aria-live', 'polite')
  })

  it('shows 0 when nothing has been typed', () => {
    render(<Display tokens={[]} result={null} message={null} pending={false} />)
    expect(screen.getByRole('group', { name: 'expression' })).toHaveTextContent(/^$/)
    expect(screen.getByRole('status')).toHaveTextContent(/^0$/)
  })

  it('shows the spinner instead of 0 while typing, and a preview when there is one', () => {
    const { rerender } = render(<Display tokens={[num('1')]} result={null} message={null} pending={false} />)
    const status = screen.getByRole('status')
    expect(status.querySelector('[aria-hidden="true"]')).not.toBeNull()
    expect(status).not.toHaveTextContent('Calculating…')

    rerender(<Display tokens={[num('1')]} result={null} message={null} pending={false} preview={{ text: '7', isMessage: false }} />)
    expect(status).toHaveTextContent(/^7$/)
    expect(status).not.toHaveClass('display-message')

    rerender(<Display tokens={[num('1')]} result={null} message={null} pending={false} preview={{ text: 'Oops', isMessage: true }} />)
    expect(status).toHaveClass('display-message')

    rerender(<Display tokens={[num('1')]} result="3" message={null} pending={false} preview={{ text: '7', isMessage: false }} />)
    expect(status).toHaveTextContent(/^3$/)
  })
})
