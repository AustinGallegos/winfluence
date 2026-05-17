import { render, screen } from '@testing-library/react'
import { describe, it, expect, afterEach, vi } from 'vitest'

import MyBets from './MyBets'

afterEach(() => {
})

describe('MyBets', () => {
  it('shows message when there are no bets', () => {
    render(<MyBets bets={[]} />)
    expect(screen.getByText('No bets placed.')).toBeInTheDocument()
  })

  it('aggregates bets by side', () => {
    const bets = [
      { id: 1, side: 'A', amount: 10, payout: 20 },
      { id: 2, side: 'A', amount: 15, payout: 30 },
      { id: 3, side: 'B', amount: 5, payout: 8 },
    ]
    render(<MyBets bets={bets} />)
    expect(
      screen.getByText('A - $25 → To Win: $25')
    ).toBeInTheDocument()
    expect(
      screen.getByText('B - $5 → To Win: $3')
    ).toBeInTheDocument()
    expect(
      screen.queryByText('A - $10 → To win: $10')
    ).not.toBeInTheDocument()
  })

  it('renders payouts and totals for final events', () => {
    const bets = [
      { id: 1, side: 'A', amount: 10, payout: 20 },
      { id: 2, side: 'A', amount: 5, payout: 10 },
      { id: 3, side: 'B', amount: 5, payout: 8 },
    ]
    render(<MyBets bets={bets} eventFinal winner="A" />)
    expect(screen.getByText('Net Return: +$10')).toBeInTheDocument()
    expect(screen.getByText('A - $15 → Payout: $30')).toBeInTheDocument()
    expect(screen.getByText('B - $5 → Loss')).toBeInTheDocument()
  })

  it('shows TBD totals when winner is not declared', () => {
    const bets = [
      { id: 1, side: 'A', amount: 10, payout: 20 },
      { id: 2, side: 'A', amount: 5, payout: 10 },
    ]
    render(<MyBets bets={bets} eventFinal winner="TBD" />)
    expect(screen.getByText('Net Return: TBD')).toBeInTheDocument()
    expect(
      screen.getByText('A - $15 → To Win: $15')
    ).toBeInTheDocument()
  })

  it('does not warn about missing list keys', () => {
    const errorSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
    const bets = [
      { id: 1, side: 'A', amount: 10, payout: 20 },
      { id: 2, side: 'A', amount: 5, payout: 10 },
    ]
    render(<MyBets bets={bets} />)
    expect(
      errorSpy.mock.calls.some((args) =>
        args.some((msg) =>
          typeof msg === 'string' &&
          msg.includes('Each child in a list should have a unique "key"')
        )
      )
    ).toBe(false)
    errorSpy.mockRestore()
  })
})
