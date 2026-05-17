import { useState } from 'react';
import { Navigate, useNavigate } from 'react-router-dom';
import api from './api';
import { useAuthDispatch, useAuthState } from './context/AuthContext';
import { getCookie } from './utils/cookies';
import logoMain from './assets/winfluence-logo.png';
import './LoginPage.css';
import SupportFooter from './components/SupportFooter.jsx';

function LoginPage() {
  const navigate = useNavigate();
  const dispatch = useAuthDispatch();
  const { loggedIn } = useAuthState();
  const [credentials, setCredentials] = useState({ identifier: '', password: '' });
  const [error, setError] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  if (loggedIn) {
    return <Navigate to="/" replace />;
  }

  const handleChange = (event) => {
    const { name, value } = event.target;
    setCredentials((prev) => ({ ...prev, [name]: value }));
  };

  const handleSubmit = async (event) => {
    event.preventDefault();
    const trimmedIdentifier = credentials.identifier.trim();
    if (!trimmedIdentifier) {
      setError('Please enter your username or email.');
      return;
    }
    if (!credentials.password) {
      setError('Please enter your password.');
      return;
    }

    setError('');
    setIsSubmitting(true);
    try {
      const response = await api.post('/login', {
        identifier: trimmedIdentifier,
        password: credentials.password,
      });
      const csrfToken = getCookie('csrf_token');
      const { username, email, balance, isAdmin } = response.data || {};
      dispatch({
        type: 'LOGIN_SUCCESS',
        username: username || trimmedIdentifier,
        email: email ?? null,
        csrfToken,
        balance: typeof balance === 'number' ? balance : 0,
        isAdmin,
      });
      navigate('/', { replace: true });
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to sign in.');
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="authPageLayout">
      <div className="authPage">
        <div className="authPage__formPanel">
          <form className="authPage__form" onSubmit={handleSubmit}>
            <div>
              <h1 className="authPage__title">Sign In</h1>
            </div>

          <label className="authPage__label" htmlFor="identifier">
            Username / Email
          </label>
          <input
            id="identifier"
            name="identifier"
            type="text"
            autoComplete="username"
            className="authPage__input"
            placeholder="Enter your Username or Email"
            value={credentials.identifier}
            onChange={handleChange}
            disabled={isSubmitting}
          />

          <label className="authPage__label" htmlFor="password">
            Password
          </label>
          <input
            id="password"
            name="password"
            type="password"
            autoComplete="current-password"
            className="authPage__input"
            placeholder="Enter your Password"
            value={credentials.password}
            onChange={handleChange}
            disabled={isSubmitting}
          />

          <div className="authPage__linkRow">
            <button
              type="button"
              className="authPage__linkButton authPage__link"
              onClick={() => navigate('/forgot-password')}
              disabled={isSubmitting}
            >
              Forgot Password?
            </button>
          </div>

          {error && <p className="authPage__error" role="alert">{error}</p>}

          <button
            type="submit"
            className="authPage__primaryButton"
            disabled={isSubmitting}
          >
            {isSubmitting ? 'Signing In…' : 'Sign In'}
          </button>

          <button
            type="button"
            className="authPage__secondaryButton"
            onClick={() => navigate('/signup')}
            disabled={isSubmitting}
          >
            Sign Up
          </button>
        </form>
      </div>
      <div className="authPage__visualPanel" aria-hidden="true">
        <div className="authPage__logoWrapper">
          <img src={logoMain} alt="Winfluence" className="authPage__logoImage" />
        </div>
      </div>
    </div>
    <SupportFooter tone="dark" />
  </div>
  );
}

export default LoginPage;
