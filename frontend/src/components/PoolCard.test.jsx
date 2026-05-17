import { render, screen } from '@testing-library/react'
import { describe, it, expect, afterEach } from 'vitest'

import PoolCard from './PoolCard'

afterEach(() => {
})

describe('PoolCard', () => {
  it('displays current pool information', () => {
    const pool = {
      sideA: 'Team A',
      sideB: 'Team B',
      totalA: 100,
      totalB: 50,
      totalPool: 150,
      payoutA: 2,
      payoutB: 3,
    }
    render(<PoolCard pool={pool} />)
    expect(screen.getByText('Current Pool: $150')).toBeInTheDocument()
    expect(screen.getByText(/Team A:/)).toBeInTheDocument()
    expect(screen.getByText('Payout: x2.00')).toBeInTheDocument()
    const shareA = ((pool.totalA / pool.totalPool) * 100).toFixed(2)
    expect(screen.getByText(/Team B:/)).toBeInTheDocument()
    expect(screen.getByText('Payout: x3.00')).toBeInTheDocument()
    const shareB = ((pool.totalB / pool.totalPool) * 100).toFixed(2)
    expect(screen.getByText(`Share: ${shareA}%`)).toBeInTheDocument()
    expect(screen.getByText(`Share: ${shareB}%`)).toBeInTheDocument()
  })

  it('displays final pool information when final is true', () => {
    const pool = {
      sideA: 'Team A',
      sideB: 'Team B',
      totalA: 100,
      totalB: 50,
      totalPool: 150,
      payoutA: 2,
      payoutB: 3,
    }
    render(<PoolCard pool={pool} final />)
    expect(screen.getByText('Final Pool: $150')).toBeInTheDocument()
  })
})
