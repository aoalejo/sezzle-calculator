import { expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import App from '../App'

// Smoke test that proves the test setup works. Replace once real components exist.
it('renders the app', () => {
  render(<App />)
  expect(screen.getByRole('heading', { level: 1 })).toBeInTheDocument()
})
