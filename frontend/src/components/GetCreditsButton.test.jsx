import { render, screen, fireEvent, act } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { useEffect } from 'react';
import { MemoryRouter, useLocation } from 'react-router-dom';

import api, {
  resetApiMock,
  mockGetOnce,
  mockPostOnce,
  mockPostErrorOnce,
} from '../test/mocks/apiMock';
import { renderWithProviders } from '../test/renderWithProviders';
import GetCreditsButton from './GetCreditsButton';
import BalanceDisplay from './BalanceDisplay';
import { AuthProvider } from '../context/AuthContext';

function LocationTracker({ onChange }) {
  const location = useLocation();
  useEffect(() => {
    if (onChange) onChange(location);
  }, [location, onChange]);
  return null;
}

beforeEach(() => {
  localStorage.clear();
  vi.useFakeTimers();
  vi.setSystemTime(new Date('2024-01-01T00:00:00'));
});

afterEach(() => {
  vi.clearAllTimers();
  vi.useRealTimers();
  vi.clearAllMocks();
  resetApiMock();
  localStorage.clear();
});

async function findButton(name, { enabled = true } = {}) {
  for (let i = 0; i < 100; i++) {
    const button = screen.queryByRole('button', { name });
    if (button && (!enabled || !button.disabled)) return button;
    await vi.advanceTimersByTimeAsync(50);
  }
  throw new Error(`Button ${name} not found`);
}

describe('GetCreditsButton', () => {
  it('does not render when logged out', () => {
    render(
      <MemoryRouter>
        <AuthProvider>
          <GetCreditsButton />
        </AuthProvider>
      </MemoryRouter>
    );
    expect(screen.queryByRole('button', { name: /get free credits/i })).toBeNull();
    expect(screen.queryByRole('button', { name: /buy credits/i })).toBeNull();
  });

  it('plays ad and updates balance', async () => {
    mockGetOnce({ data: { remaining: 3 } });
    mockPostOnce({ data: { balance: 120, remaining: 2 } });

    renderWithProviders(
      <>
        <GetCreditsButton />
        <BalanceDisplay />
      </>,
      { initialEntries: ['/profile'], withAuth: true }
    );

    const button = await findButton(/get free credits \(3 left\)/i);
    expect(screen.getByRole('button', { name: /buy credits/i })).toBeInTheDocument();

    await act(async () => {
      fireEvent.click(button);
    });

    expect(button.disabled).toBe(true);
    expect(button).toHaveTextContent('Depositing credits…');

    await act(async () => {
      await vi.advanceTimersByTimeAsync(3000);
    });

    expect(button.disabled).toBe(false);
    expect(api.post).toHaveBeenCalledWith('/reward');
    expect(button).toHaveTextContent('Get Free Credits (2 left)');
    expect(screen.getByText('Balance')).toBeInTheDocument();
    expect(screen.getByText('$120')).toBeInTheDocument();
  });

  it('navigates to /credits when Buy Credits is clicked', async () => {
    mockGetOnce({ data: { remaining: 3 } });
    const locationSpy = vi.fn();

    renderWithProviders(
      <>
        <LocationTracker onChange={locationSpy} />
        <GetCreditsButton />
      </>,
      { initialEntries: ['/profile'], withAuth: true }
    );

    await findButton(/get free credits \(3 left\)/i);
    await act(async () => {
      fireEvent.click(screen.getByRole('button', { name: /buy credits/i }));
    });

    expect(locationSpy).toHaveBeenLastCalledWith(
      expect.objectContaining({
        pathname: '/credits',
        state: expect.objectContaining({ from: '/profile' }),
      })
    );
  });

  it('preserves search and hash in from state when navigating to Buy Credits', async () => {
    mockGetOnce({ data: { remaining: 3 } });
    const locationSpy = vi.fn();

    renderWithProviders(
      <>
        <LocationTracker onChange={locationSpy} />
        <GetCreditsButton />
      </>,
      {
        initialEntries: [
          {
            pathname: '/profile',
            search: '?tab=active',
            hash: '#stats',
          },
        ],
        withAuth: true,
      }
    );

    await findButton(/get free credits \(3 left\)/i);
    await act(async () => {
      fireEvent.click(screen.getByRole('button', { name: /buy credits/i }));
    });

    expect(locationSpy).toHaveBeenLastCalledWith(
      expect.objectContaining({
        pathname: '/credits',
        state: expect.objectContaining({
          from: '/profile?tab=active#stats',
        }),
      })
    );
  });

  it('does not update balance on api error', async () => {
    mockGetOnce({ data: { remaining: 3 } });
    mockPostErrorOnce(new Error('Network error'));
    mockGetOnce({ data: { remaining: 3 } });
    const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

    renderWithProviders(
      <>
        <GetCreditsButton />
        <BalanceDisplay />
      </>,
      { initialEntries: ['/profile'], withAuth: true }
    );

    const button = await findButton(/get free credits \(3 left\)/i);

    await act(async () => {
      fireEvent.click(button);
    });

    expect(button).toHaveTextContent('Depositing credits…');

    await act(async () => {
      await vi.advanceTimersByTimeAsync(3000);
    });

    expect(api.post).toHaveBeenCalledWith('/reward');
    expect(button).toHaveTextContent('Get Free Credits (3 left)');
    expect(screen.getByText('Balance')).toBeInTheDocument();
    expect(screen.getByText('$100')).toBeInTheDocument();
    expect(consoleErrorSpy).toHaveBeenCalled();

    consoleErrorSpy.mockRestore();
  });

  it('disables after three claims and re-enables after eight hours', async () => {
    mockGetOnce({ data: { remaining: 3 } });
    mockPostOnce({ data: { balance: 120, remaining: 2 } });
    mockPostOnce({ data: { balance: 120, remaining: 1 } });
    mockPostOnce({
      data: {
        balance: 120,
        remaining: 0,
        next: '2024-01-01T16:00:00Z',
      },
    });
    mockGetOnce({ data: { remaining: 1 } });

    renderWithProviders(<GetCreditsButton />, {
      initialEntries: ['/profile'],
      withAuth: true,
    });

    let button = await findButton(/get free credits \(3 left\)/i);

    const claim = async () => {
      await act(async () => {
        fireEvent.click(button);
        await vi.advanceTimersByTimeAsync(3000);
      });
    };

    await claim();
    expect(button).toHaveTextContent('Get Free Credits (2 left)');
    await claim();
    expect(button).toHaveTextContent('Get Free Credits (1 left)');
    await claim();

    const next = new Date('2024-01-01T16:00:00Z').toLocaleTimeString('en-US', {
      hour: 'numeric',
      minute: '2-digit',
      hour12: true,
    });
    button = await findButton(`Next Reward at ${next}`, { enabled: false });
    expect(button).toBeDisabled();
    expect(button).toHaveTextContent(`Next Reward at ${next}`);

    const EIGHT_HOURS = 8 * 60 * 60 * 1000;
    await act(async () => {
      await vi.advanceTimersByTimeAsync(EIGHT_HOURS - 3 * 3000);
    });

    button = await findButton(/get free credits \(1 left\)/i);
    expect(button).not.toBeDisabled();
    expect(button).toHaveTextContent('Get Free Credits (1 left)');
  });
});
