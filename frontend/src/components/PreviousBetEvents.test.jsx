import { render, screen, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import PreviousBetEvents from './PreviousBetEvents';

vi.mock('../api', () => ({
  default: {
    get: vi.fn(() => Promise.resolve({ data: { events: [] } })),
  },
}));

vi.mock('../context/AuthContext', () => ({
  useAuthState: () => ({ isAdmin: false }),
}));

describe('PreviousBetEvents', () => {
  it('renders fetched events', async () => {
    const mockEvent = {
      id: 1,
      event: 'Test Event',
      winner: 'Side A',
      endTime: Date.now(),
      pools: [
        { side: 'Side A', amount: 1000 },
        { side: 'Side B', amount: 500 },
      ],
    };

    const api = (await import('../api')).default;
    api.get.mockResolvedValueOnce({ data: { events: [mockEvent] } });

    render(<PreviousBetEvents />);

    await waitFor(() => {
      expect(screen.getByText('Test Event')).toBeInTheDocument();
    });

    expect(api.get).toHaveBeenCalledWith('/previous-bet-events');
    expect(screen.getByText('Winner: Side A')).toBeInTheDocument();
    expect(screen.getByText(/Side A: \$1,000/)).toBeInTheDocument();
  });
});
