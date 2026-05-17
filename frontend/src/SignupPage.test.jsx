import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';

const { authState, postMock } = vi.hoisted(() => ({
  authState: { loggedIn: false },
  postMock: vi.fn(),
}));

vi.mock('./context/AuthContext', () => ({
  useAuthState: () => authState,
}));

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual('react-router-dom');
  return {
    ...actual,
    Navigate: ({ to }) => <div data-testid="navigate" data-to={to} />,
  };
});

vi.mock('./api', () => ({
  default: { post: postMock },
}));

import { MemoryRouter } from 'react-router-dom';
import SignupPage from './SignupPage.jsx';
import { PASSWORD_REQUIREMENTS } from './utils/password.js';

function renderSignupPage() {
  return render(
    <MemoryRouter initialEntries={[{ pathname: '/signup' }]}>
      <SignupPage />
    </MemoryRouter>,
  );
}

describe('SignupPage', () => {
  beforeEach(() => {
    authState.loggedIn = false;
    postMock.mockReset();
  });

  afterEach(() => {
  });

  it('shows validation errors when required fields are empty', () => {
    renderSignupPage();

    expect(
      screen.getByRole('link', { name: /support@win-fluence\.com/i })
    ).toBeInTheDocument();

    fireEvent.submit(screen.getByRole('button', { name: 'Sign Up' }).closest('form'));

    expect(screen.getByText('Email is required.')).toBeInTheDocument();
    expect(screen.getByText('Username is required.')).toBeInTheDocument();
    expect(screen.getByText('Password is required.')).toBeInTheDocument();
    expect(postMock).not.toHaveBeenCalled();
  });

  it('validates email and username formats', () => {
    renderSignupPage();

    fireEvent.change(screen.getByLabelText('Email'), { target: { value: 'invalid-email' } });
    fireEvent.change(screen.getByLabelText('Username'), { target: { value: 'ab' } });
    fireEvent.change(screen.getByLabelText('Password'), { target: { value: 'ValidPass1' } });

    fireEvent.click(screen.getByRole('button', { name: 'Sign Up' }));

    expect(screen.getByText('Enter a valid email address.')).toBeInTheDocument();
    expect(
      screen.getByText('Username must be 3-20 letters, numbers, or underscores.'),
    ).toBeInTheDocument();
    expect(postMock).not.toHaveBeenCalled();
  });

  it('shows the password requirements when validation fails', () => {
    renderSignupPage();

    fireEvent.change(screen.getByLabelText('Email'), { target: { value: 'user@example.com' } });
    fireEvent.change(screen.getByLabelText('Username'), { target: { value: 'valid_user' } });
    fireEvent.change(screen.getByLabelText('Password'), { target: { value: 'weakpass' } });

    fireEvent.click(screen.getByRole('button', { name: 'Sign Up' }));

    expect(screen.getByText(PASSWORD_REQUIREMENTS)).toBeInTheDocument();
    expect(postMock).not.toHaveBeenCalled();
  });

  it('submits trimmed values, resets the form, and shows confirmation copy on success', async () => {
    postMock.mockResolvedValue({ data: {} });

    renderSignupPage();

    fireEvent.change(screen.getByLabelText('Email'), {
      target: { value: '  user@example.com  ' },
    });
    fireEvent.change(screen.getByLabelText('Username'), {
      target: { value: '  NewUser  ' },
    });
    fireEvent.change(screen.getByLabelText('Password'), {
      target: { value: 'ValidPass1' },
    });

    fireEvent.click(screen.getByRole('button', { name: 'Sign Up' }));

    await waitFor(() => {
      expect(postMock).toHaveBeenCalledWith('/signup', {
        email: 'user@example.com',
        username: 'NewUser',
        password: 'ValidPass1',
      });
      expect(
        screen.getByText('Signup successful! Check your email to verify your account.'),
      ).toBeInTheDocument();
    });

    expect(screen.getByLabelText('Email')).toHaveValue('');
    expect(screen.getByLabelText('Username')).toHaveValue('');
    expect(screen.getByLabelText('Password')).toHaveValue('');
  });

  it('shows server error messages when the API request fails', async () => {
    postMock.mockRejectedValueOnce({
      response: { data: { error: 'Email already in use.' } },
    });

    renderSignupPage();

    fireEvent.change(screen.getByLabelText('Email'), {
      target: { value: 'user@example.com' },
    });
    fireEvent.change(screen.getByLabelText('Username'), {
      target: { value: 'ValidUser' },
    });
    fireEvent.change(screen.getByLabelText('Password'), {
      target: { value: 'ValidPass1' },
    });

    fireEvent.click(screen.getByRole('button', { name: 'Sign Up' }));

    await waitFor(() =>
      expect(screen.getByText(/email already in use/i)).toBeInTheDocument(),
    );
  });

  it('redirects home when the user is already logged in', () => {
    authState.loggedIn = true;

    renderSignupPage();

    expect(screen.getByTestId('navigate')).toHaveAttribute('data-to', '/');
  });
});
