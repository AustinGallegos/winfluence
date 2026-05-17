import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import ForgotPasswordPage from './ForgotPasswordPage';
import api from './api';
import { useAuthState } from './context/AuthContext';

vi.mock('./context/AuthContext', () => ({
  useAuthState: vi.fn(),
}));

vi.mock('./api', () => ({
  default: {
    post: vi.fn(),
  },
}));

const mockNavigate = vi.fn();

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual('react-router-dom');
  return {
    ...actual,
    useNavigate: () => mockNavigate,
    Navigate: ({ to }) => <div data-testid="navigate" data-to={to} />,
  };
});

describe('ForgotPasswordPage', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockNavigate.mockReset();
    useAuthState.mockReturnValue({ loggedIn: false });
  });

  afterEach(() => {
  });

  it('redirects to home when already logged in', () => {
    useAuthState.mockReturnValue({ loggedIn: true });

    render(<ForgotPasswordPage />);

    const redirect = screen.getByTestId('navigate');
    expect(redirect).toHaveAttribute('data-to', '/');
  });

  it('shows validation error when email is empty', () => {
    render(<ForgotPasswordPage />);

    expect(
      screen.getByRole('link', { name: /support@win-fluence\.com/i })
    ).toBeInTheDocument();

    fireEvent.submit(screen.getByRole('button', { name: 'Send Reset Instructions' }).closest('form'));

    expect(screen.getByRole('alert')).toHaveTextContent('Please enter your email.');
  });

  it('sends reset instructions on success', async () => {
    api.post.mockResolvedValue({ data: { message: 'Check your inbox.' } });

    render(<ForgotPasswordPage />);

    const emailInput = screen.getByLabelText('Email');
    fireEvent.change(emailInput, { target: { value: 'user@example.com' } });
    fireEvent.click(screen.getByRole('button', { name: 'Send Reset Instructions' }));

    await waitFor(() => {
      expect(api.post).toHaveBeenCalledWith('/forgot-password', { email: 'user@example.com' });
      expect(screen.getByRole('status')).toHaveTextContent('Check your inbox.');
      expect(screen.getByLabelText('Email')).toHaveValue('');
    });
  });

  it('shows API error when request fails', async () => {
    api.post.mockRejectedValue({ response: { data: { error: 'Unable to send email.' } } });

    render(<ForgotPasswordPage />);

    fireEvent.change(screen.getByLabelText('Email'), { target: { value: 'user@example.com' } });
    fireEvent.click(screen.getByRole('button', { name: 'Send Reset Instructions' }));

    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('Unable to send email.');
    });
  });

  it('navigates back to login when clicking secondary button', () => {
    render(<ForgotPasswordPage />);

    fireEvent.click(screen.getByRole('button', { name: 'Back to Sign In' }));

    expect(mockNavigate).toHaveBeenCalledWith('/login');
  });
});
