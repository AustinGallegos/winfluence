import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import ResetPasswordPage from './ResetPasswordPage';
import api from './api';
import { useAuthState } from './context/AuthContext';
import { PASSWORD_REQUIREMENTS } from './utils/password';

vi.mock('./context/AuthContext', () => ({
  useAuthState: vi.fn(),
}));

vi.mock('./api', () => ({
  default: {
    get: vi.fn(),
    post: vi.fn(),
  },
}));

const mockNavigate = vi.fn();
const mockLocation = { search: '?token=abc', pathname: '/reset-password' };

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual('react-router-dom');
  return {
    ...actual,
    useNavigate: () => mockNavigate,
    useLocation: () => mockLocation,
    Navigate: ({ to }) => <div data-testid="navigate" data-to={to} />,
  };
});

describe('ResetPasswordPage', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockNavigate.mockReset();
    mockLocation.search = '?token=abc';
    useAuthState.mockReturnValue({ loggedIn: false });
    api.get.mockResolvedValue({});
    api.post.mockResolvedValue({});
  });

  afterEach(() => {
  });

  it('redirects home when already logged in', () => {
    useAuthState.mockReturnValue({ loggedIn: true });

    render(<ResetPasswordPage />);

    expect(screen.getByTestId('navigate')).toHaveAttribute('data-to', '/');
  });

  it('shows error when token is missing', async () => {
    mockLocation.search = '';

    render(<ResetPasswordPage />);

    expect(
      screen.getByRole('link', { name: /support@win-fluence\.com/i })
    ).toBeInTheDocument();

    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('Invalid or expired reset token.');
    });
  });

  it('verifies token and resets password successfully', async () => {
    api.get.mockResolvedValue({});
    api.post.mockResolvedValue({});

    render(<ResetPasswordPage />);

    await waitFor(() => {
      expect(api.get).toHaveBeenCalledWith('/reset-password', { params: { token: 'abc' } });
      expect(screen.queryByText('Verifying reset link…')).not.toBeInTheDocument();
    });

    fireEvent.change(screen.getByLabelText('New Password'), { target: { value: 'ValidPass1' } });
    fireEvent.change(screen.getByLabelText('Confirm New Password'), { target: { value: 'ValidPass1' } });

    fireEvent.click(screen.getByRole('button', { name: 'Reset Password' }));

    await waitFor(() => {
      expect(api.post).toHaveBeenCalledWith('/reset-password', { token: 'abc', password: 'ValidPass1' });
      expect(screen.getByRole('status')).toHaveTextContent('Your password has been reset.');
    });

    fireEvent.click(screen.getByRole('button', { name: 'Go to Sign In' }));
    expect(mockNavigate).toHaveBeenCalledWith('/login');
  });

  it('shows password validation error', async () => {
    api.get.mockResolvedValue({});

    render(<ResetPasswordPage />);

    await waitFor(() => {
      expect(api.get).toHaveBeenCalled();
      expect(screen.queryByText('Verifying reset link…')).not.toBeInTheDocument();
    });

    fireEvent.change(screen.getByLabelText('New Password'), { target: { value: 'short' } });
    fireEvent.change(screen.getByLabelText('Confirm New Password'), { target: { value: 'short' } });

    fireEvent.click(screen.getByRole('button', { name: 'Reset Password' }));

    expect(screen.getByRole('alert')).toHaveTextContent(PASSWORD_REQUIREMENTS);
  });

  it('shows mismatch error when passwords differ', async () => {
    api.get.mockResolvedValue({});

    render(<ResetPasswordPage />);

    await waitFor(() => {
      expect(api.get).toHaveBeenCalled();
    });

    fireEvent.change(screen.getByLabelText('New Password'), { target: { value: 'ValidPass1' } });
    fireEvent.change(screen.getByLabelText('Confirm New Password'), { target: { value: 'Different1' } });

    fireEvent.click(screen.getByRole('button', { name: 'Reset Password' }));

    expect(screen.getByRole('alert')).toHaveTextContent('Passwords do not match.');
  });

  it('shows API error when reset fails', async () => {
    api.get.mockResolvedValue({});
    api.post.mockRejectedValue({ response: { data: { error: 'Reset failed.' } } });

    render(<ResetPasswordPage />);

    await waitFor(() => {
      expect(api.get).toHaveBeenCalled();
    });

    fireEvent.change(screen.getByLabelText('New Password'), { target: { value: 'ValidPass1' } });
    fireEvent.change(screen.getByLabelText('Confirm New Password'), { target: { value: 'ValidPass1' } });

    fireEvent.click(screen.getByRole('button', { name: 'Reset Password' }));

    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('Reset failed.');
    });
  });

  it('offers to request new link when verification fails', async () => {
    api.get.mockRejectedValue({ response: { data: { error: 'Token expired.' } } });

    render(<ResetPasswordPage />);

    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('Token expired.');
      expect(screen.getByRole('button', { name: 'Request a new reset link' })).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole('button', { name: 'Request a new reset link' }));
    expect(mockNavigate).toHaveBeenCalledWith('/forgot-password');
  });
});
