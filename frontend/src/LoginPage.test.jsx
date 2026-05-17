import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import LoginPage from './LoginPage';
import api from './api';
import { useAuthDispatch, useAuthState } from './context/AuthContext';

vi.mock('./context/AuthContext', () => ({
  useAuthDispatch: vi.fn(),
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

describe('LoginPage', () => {
  let dispatchSpy;

  beforeEach(() => {
    dispatchSpy = vi.fn();
    vi.clearAllMocks();
    mockNavigate.mockReset();
    api.post.mockReset();
    useAuthDispatch.mockReturnValue(dispatchSpy);
    useAuthState.mockReturnValue({ loggedIn: false });
    document.cookie = '';
  });

  afterEach(() => {
  });

  it('shows validation error when identifier is empty', () => {
    render(<LoginPage />);

    expect(
      screen.getByRole('link', { name: /support@win-fluence\.com/i })
    ).toBeInTheDocument();

    fireEvent.submit(screen.getByRole('button', { name: 'Sign In' }).closest('form'));

    expect(screen.getByRole('alert')).toHaveTextContent('Please enter your username or email.');
    expect(api.post).not.toHaveBeenCalled();
  });

  it('shows validation error when password is empty', () => {
    render(<LoginPage />);

    fireEvent.change(screen.getByLabelText('Username / Email'), { target: { value: 'user@example.com' } });
    fireEvent.submit(screen.getByRole('button', { name: 'Sign In' }).closest('form'));

    expect(screen.getByRole('alert')).toHaveTextContent('Please enter your password.');
    expect(api.post).not.toHaveBeenCalled();
  });

  it('dispatches login success and navigates on successful submission', async () => {
    document.cookie = 'csrf_token=csrf123';
    const payload = { username: 'Jane', email: 'jane@example.com', balance: 42 };
    api.post.mockResolvedValue({ data: payload });

    render(<LoginPage />);

    fireEvent.change(screen.getByLabelText('Username / Email'), { target: { value: '  user@example.com  ' } });
    fireEvent.change(screen.getByLabelText('Password'), { target: { value: 'secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'Sign In' }));

    await waitFor(() => {
      expect(api.post).toHaveBeenCalledWith('/login', {
        identifier: 'user@example.com',
        password: 'secret',
      });
      expect(dispatchSpy).toHaveBeenCalledWith({
        type: 'LOGIN_SUCCESS',
        username: 'Jane',
        email: 'jane@example.com',
        csrfToken: 'csrf123',
        balance: 42,
      });
      expect(mockNavigate).toHaveBeenCalledWith('/', { replace: true });
    });
  });

  it('displays API error when submission fails', async () => {
    api.post.mockRejectedValue({ response: { data: { error: 'Invalid credentials' } } });

    render(<LoginPage />);

    fireEvent.change(screen.getByLabelText('Username / Email'), { target: { value: 'user@example.com' } });
    fireEvent.change(screen.getByLabelText('Password'), { target: { value: 'secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'Sign In' }));

    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('Invalid credentials');
    });
  });

  it('renders Navigate when already logged in', () => {
    useAuthState.mockReturnValueOnce({ loggedIn: true });

    render(<LoginPage />);

    const redirect = screen.getByTestId('navigate');
    expect(redirect).toHaveAttribute('data-to', '/');
  });
});
