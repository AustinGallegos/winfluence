import { renderHook, act } from '@testing-library/react';
import { describe, it, expect } from 'vitest';
import { AuthProvider, useAuthState, useAuthDispatch } from './AuthContext';

describe('AuthContext', () => {
  it('dispatches LOGIN_SUCCESS, UPDATE_BALANCE, and LOGOUT actions', () => {
    const { result } = renderHook(
      () => {
        const state = useAuthState();
        const dispatch = useAuthDispatch();
        return { state, dispatch };
      },
      { wrapper: AuthProvider }
    );

    act(() => {
      result.current.dispatch({
        type: 'LOGIN_SUCCESS',
        username: 'alice',
        email: 'alice@example.com',
        csrfToken: 'token',
        balance: 50,
      });
    });

    expect(result.current.state).toEqual({
      loggedIn: true,
      username: 'alice',
      email: 'alice@example.com',
      csrfToken: 'token',
      balance: 50,
      isAdmin: false,
      isSessionChecked: true,
    });

    act(() => {
      result.current.dispatch({ type: 'UPDATE_BALANCE', balance: 75 });
    });
    expect(result.current.state.balance).toBe(75);

    act(() => {
      result.current.dispatch({ type: 'LOGOUT' });
    });

    expect(result.current.state).toEqual({
      loggedIn: false,
      username: null,
      csrfToken: null,
      email: null,
      balance: 0,
      isAdmin: false,
      isSessionChecked: true,
    });
  });

  it('throws when useAuthState is called outside AuthProvider', () => {
    expect(() => renderHook(() => useAuthState())).toThrow(
      'useAuthState must be used within an AuthProvider'
    );
  });

  it('throws when useAuthDispatch is called outside AuthProvider', () => {
    expect(() => renderHook(() => useAuthDispatch())).toThrow(
      'useAuthDispatch must be used within an AuthProvider'
    );
  });
});

