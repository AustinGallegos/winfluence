import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import HeaderAuthButtons from './HeaderAuthButtons';
import api from '../api';
import { useAuthState, useAuthDispatch } from '../context/AuthContext';

vi.mock('../context/AuthContext', () => ({
  useAuthState: vi.fn(),
  useAuthDispatch: vi.fn(),
}));

vi.mock('./BalanceDisplay', () => ({
  default: () => <div data-testid="balance-display" />,
}));

vi.mock('./NotificationsBell.jsx', () => ({
  default: () => <div data-testid="notifications-bell" />,
}));

vi.mock('../api', () => ({
  default: {
    post: vi.fn(() => Promise.resolve()),
  },
}));

const mockNavigate = vi.fn();
const mockLocation = { pathname: '/current' };

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual('react-router-dom');
  return {
    ...actual,
    useNavigate: () => mockNavigate,
    useLocation: () => mockLocation,
  };
});

describe('HeaderAuthButtons', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockNavigate.mockClear();
    useAuthDispatch.mockReturnValue(vi.fn());
  });

  afterEach(() => {
  });

  it('renders sign in and sign up buttons when logged out', () => {
    useAuthState.mockReturnValue({ loggedIn: false });

    render(<HeaderAuthButtons />);

    expect(screen.getByRole('button', { name: 'Sign In' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Sign Up' })).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: 'Sign In' }));
    expect(mockNavigate).toHaveBeenCalledWith('/login');

    fireEvent.click(screen.getByRole('button', { name: 'Sign Up' }));
    expect(mockNavigate).toHaveBeenCalledWith('/signup');
  });

  it('renders profile and logout buttons when logged in', async () => {
    const mockDispatch = vi.fn();
    useAuthDispatch.mockReturnValue(mockDispatch);
    useAuthState.mockReturnValue({ loggedIn: true, username: 'Dana' });

    render(<HeaderAuthButtons />);

    expect(
      screen.getByText((_, element) => element?.textContent === 'Signed in as Dana'),
    ).toBeInTheDocument();
    expect(screen.getByTestId('balance-display')).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: 'Profile' }));
    expect(mockNavigate).toHaveBeenCalledWith('/profile', { state: { from: '/current' } });

    fireEvent.click(screen.getByRole('button', { name: 'Logout' }));

    await waitFor(() => {
      expect(api.post).toHaveBeenCalledWith('/logout');
      expect(mockDispatch).toHaveBeenCalledWith({ type: 'LOGOUT' });
      expect(mockNavigate).toHaveBeenCalledWith('/', { replace: true });
    });
  });

  it('uses provided handlers when supplied', async () => {
    const onProfileAction = vi.fn();
    const onLogout = vi.fn(() => Promise.resolve());

    useAuthState.mockReturnValue({ loggedIn: true, username: 'Player' });
    useAuthDispatch.mockReturnValue(vi.fn());

    render(
      <HeaderAuthButtons onProfileAction={onProfileAction} onLogout={onLogout} profileButtonText="Open Profile" />,
    );

    fireEvent.click(screen.getByRole('button', { name: 'Open Profile' }));
    expect(onProfileAction).toHaveBeenCalledTimes(1);
    expect(mockNavigate).not.toHaveBeenCalledWith('/profile', expect.anything());

    fireEvent.click(screen.getByRole('button', { name: 'Logout' }));

    await waitFor(() => {
      expect(onLogout).toHaveBeenCalledTimes(1);
    });

    expect(api.post).not.toHaveBeenCalled();
  });
});
