import { useEffect } from 'react';
import { render } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { AuthProvider, useAuthDispatch } from '../context/AuthContext';

const defaultAuthState = {
  username: 'alice',
  email: 'alice@example.com',
  csrfToken: 'token',
  balance: 100,
  isAdmin: false,
};

function AuthBootstrap({ authState, children }) {
  const dispatch = useAuthDispatch();

  useEffect(() => {
    if (!authState) {
      return;
    }

    dispatch({
      type: 'LOGIN_SUCCESS',
      ...authState,
    });
  }, [authState, dispatch]);

  return children;
}

export function renderWithProviders(
  ui,
  { initialEntries = ['/'], withAuth = false, authState = null } = {},
) {
  const resolvedAuthState = authState ?? (withAuth ? defaultAuthState : null);
  return render(
    <MemoryRouter initialEntries={initialEntries}>
      <AuthProvider>
        <AuthBootstrap authState={resolvedAuthState}>{ui}</AuthBootstrap>
      </AuthProvider>
    </MemoryRouter>,
  );
}
