import { describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { Key } from '../calculator/tokens'
import { Keypad } from './Keypad'

const keys: { name: string; key: Key }[] = [
  { name: 'square root', key: { type: 'sqrt' } },
  { name: 'root', key: { type: 'operator', op: 'root' } },
  { name: 'power', key: { type: 'operator', op: 'power' } },
  { name: 'percent of', key: { type: 'operator', op: 'percentage' } },
  { name: 'clear', key: { type: 'clear' } },
  { name: 'backspace', key: { type: 'backspace' } },
  { name: 'toggle sign', key: { type: 'sign' } },
  { name: 'divide', key: { type: 'operator', op: 'divide' } },
  { name: 'seven', key: { type: 'digit', digit: '7' } },
  { name: 'eight', key: { type: 'digit', digit: '8' } },
  { name: 'nine', key: { type: 'digit', digit: '9' } },
  { name: 'multiply', key: { type: 'operator', op: 'multiply' } },
  { name: 'four', key: { type: 'digit', digit: '4' } },
  { name: 'five', key: { type: 'digit', digit: '5' } },
  { name: 'six', key: { type: 'digit', digit: '6' } },
  { name: 'subtract', key: { type: 'operator', op: 'subtract' } },
  { name: 'one', key: { type: 'digit', digit: '1' } },
  { name: 'two', key: { type: 'digit', digit: '2' } },
  { name: 'three', key: { type: 'digit', digit: '3' } },
  { name: 'add', key: { type: 'operator', op: 'add' } },
  { name: 'zero', key: { type: 'digit', digit: '0' } },
  { name: 'decimal point', key: { type: 'point' } },
  { name: 'equals', key: { type: 'equals' } },
]

describe('Keypad', () => {
  it('renders every key with its accessible name', () => {
    render(<Keypad onKey={() => {}} pending={false} />)

    for (const { name } of keys) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument()
    }
    expect(screen.getAllByRole('button')).toHaveLength(keys.length)
  })

  it.each(keys)('calls onKey with the key for "$name" when clicked', async ({ name, key }) => {
    const onKey = vi.fn()
    render(<Keypad onKey={onKey} pending={false} />)

    await userEvent.click(screen.getByRole('button', { name }))

    expect(onKey).toHaveBeenCalledTimes(1)
    expect(onKey).toHaveBeenCalledWith(key)
  })

  it('renders the keys inside a group named keypad', () => {
    render(<Keypad onKey={() => {}} pending={false} />)

    expect(screen.getByRole('group', { name: 'keypad' })).toBeInTheDocument()
  })

  it('marks every key but clear as aria-disabled while pending', () => {
    render(<Keypad onKey={() => {}} pending />)

    for (const { name } of keys) {
      const button = screen.getByRole('button', { name })
      if (name === 'clear') {
        expect(button).not.toHaveAttribute('aria-disabled')
      } else {
        expect(button).toHaveAttribute('aria-disabled', 'true')
      }
    }
  })

  it('does not call onKey for keys other than clear while pending', async () => {
    const onKey = vi.fn()
    render(<Keypad onKey={onKey} pending />)

    for (const { name } of keys.filter((k) => k.name !== 'clear')) {
      await userEvent.click(screen.getByRole('button', { name }))
    }

    expect(onKey).not.toHaveBeenCalled()
  })

  it('still calls onKey with clear while pending', async () => {
    const onKey = vi.fn()
    render(<Keypad onKey={onKey} pending />)

    await userEvent.click(screen.getByRole('button', { name: 'clear' }))

    expect(onKey).toHaveBeenCalledWith({ type: 'clear' })
  })

  it('prevents the default on mousedown so focus does not move to the key', () => {
    render(<Keypad onKey={() => {}} pending={false} />)

    const notCancelled = fireEvent.mouseDown(screen.getByRole('button', { name: 'seven' }))

    expect(notCancelled).toBe(false)
  })
})
