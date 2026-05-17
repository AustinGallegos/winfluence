import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { MemoryRouter } from 'react-router-dom';

const { authState, redirectToCheckout } = vi.hoisted(() => ({
  authState: { loggedIn: false },
  redirectToCheckout: vi.fn(),
}));

vi.mock('../context/AuthContext', () => ({
  useAuthState: () => authState,
}));

vi.mock('./HeaderAuthButtons.jsx', () => ({
  default: () => <div data-testid="header-auth-buttons" />,
}));

vi.mock('./Logo.jsx', () => ({
  default: () => <div data-testid="logo" />,
}));

vi.mock('../api', () => ({
  default: { post: vi.fn() },
}));

vi.mock('@stripe/stripe-js', () => ({
  loadStripe: () => Promise.resolve({ redirectToCheckout }),
}));

vi.mock('@stripe/react-stripe-js', () => ({
  Elements: ({ children }) => children,
}));

import api from '../api';
import BuyCreditsPage from './BuyCreditsPage';

beforeEach(() => {
  authState.loggedIn = false;
  api.post.mockReset();
  redirectToCheckout.mockReset();
});

afterEach(() => {
  vi.clearAllMocks();
});

describe('BuyCreditsPage', () => {
  it('renders purchase options', () => {
    render(
      <MemoryRouter>
        <BuyCreditsPage />
      </MemoryRouter>,
    );
    expect(
      screen.getByRole('link', { name: /support@win-fluence\.com/i })
    ).toBeInTheDocument();
    const options = [
      { credits: '1,000', price: '$0.99' },
      { credits: '3,000', price: '$1.99' },
      { credits: '10,000', price: '$4.99' },
      { credits: '25,000', price: '$9.99' },
      { credits: '100,000', price: '$19.99' },
      { credits: '1,000,000', price: '$99.99' },
    ];
    for (const { credits, price } of options) {
      expect(screen.getByText(`${credits} credits`)).toBeInTheDocument();
      expect(screen.getByText(price)).toBeInTheDocument();
    }
  });

  it('calls onBack when Events is clicked', () => {
    const onBack = vi.fn();
    render(
      <MemoryRouter>
        <BuyCreditsPage onBack={onBack} />
      </MemoryRouter>,
    );
    fireEvent.click(screen.getByRole('button', { name: /back to events/i }));
    expect(onBack).toHaveBeenCalled();
  });

  it('alerts when purchasing while logged out', () => {
    const alertSpy = vi.spyOn(window, 'alert').mockImplementation(() => {});

    render(
      <MemoryRouter>
        <BuyCreditsPage />
      </MemoryRouter>,
    );
    fireEvent.click(screen.getByRole('button', { name: /1,000 credits/i }));

    expect(alertSpy).toHaveBeenCalledWith('You must log in to purchase credits.');
    expect(api.post).not.toHaveBeenCalled();
    expect(redirectToCheckout).not.toHaveBeenCalled();

    alertSpy.mockRestore();
  });

  it('redirects to Stripe when sessionId is returned', async () => {
    authState.loggedIn = true;
    api.post.mockResolvedValueOnce({ data: { sessionId: 'sess_123' } });

    render(
      <MemoryRouter>
        <BuyCreditsPage />
      </MemoryRouter>,
    );
    const button = screen.getByRole('button', { name: /1,000 credits/i });
    fireEvent.click(button);

    await waitFor(() => {
      expect(api.post).toHaveBeenCalledWith('/create-checkout-session', { credits: 1000 });
      expect(redirectToCheckout).toHaveBeenCalledWith({ sessionId: 'sess_123' });
    });
  });

  it('navigates to provided url when returned from api', async () => {
    authState.loggedIn = true;
    api.post.mockResolvedValueOnce({ data: { url: 'https://example.com' } });

    const originalLocation = window.location;
    delete window.location;
    window.location = { href: '' };

    render(
      <MemoryRouter>
        <BuyCreditsPage />
      </MemoryRouter>,
    );
    fireEvent.click(screen.getByRole('button', { name: /1,000 credits/i }));

    await waitFor(() => {
      expect(window.location.href).toBe('https://example.com');
    });
    expect(redirectToCheckout).not.toHaveBeenCalled();

    window.location = originalLocation;
  });
});
