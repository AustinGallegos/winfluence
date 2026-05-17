import { render, screen } from '@testing-library/react';
import { describe, it, expect, afterEach } from 'vitest';
import { useEffect } from 'react';
import BalanceDisplay from './BalanceDisplay';
import { AuthProvider, useAuthDispatch } from '../context/AuthContext';

function LoginWrapper({ children }) {
  const dispatch = useAuthDispatch();
  useEffect(() => {
    dispatch({
      type: 'LOGIN_SUCCESS',
      username: 'alice',
      csrfToken: 'token',
      balance: 75,
    });
  }, [dispatch]);
  return children;
}

afterEach(() => {
});

describe('BalanceDisplay', () => {
  it('shows balance when logged in', () => {
    render(
      <AuthProvider>
        <LoginWrapper>
          <BalanceDisplay />
        </LoginWrapper>
      </AuthProvider>
    );
    expect(screen.getByText('Balance')).toBeInTheDocument();
    expect(screen.getByText('$75')).toBeInTheDocument();
  });

  it('hides when logged out', () => {
    render(
      <AuthProvider>
        <BalanceDisplay />
      </AuthProvider>
    );
    expect(screen.queryByText('Balance')).toBeNull();
  });
});
