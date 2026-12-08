import { expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import App from '../App'

it('renders the calculator', () => {
  render(<App />)
  expect(screen.getByRole('button', { name: 'equals' })).toBeInTheDocument()
})
