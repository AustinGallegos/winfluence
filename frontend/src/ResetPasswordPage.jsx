import { useEffect, useMemo, useState } from 'react';
import { Navigate, useLocation, useNavigate } from 'react-router-dom';
import api from './api';
import { useAuthState } from './context/AuthContext';
import logoMain from './assets/winfluence-logo.png';
import './LoginPage.css';
import SupportFooter from './components/SupportFooter.jsx';
import { validatePassword, PASSWORD_REQUIREMENTS } from './utils/password';

function ResetPasswordPage() {
  const { loggedIn } = useAuthState();
  const navigate = useNavigate();
  const location = useLocation();
  const token = useMemo(() => {
    const params = new URLSearchParams(location.search || '');
    return (params.get('token') || '').trim();
  }, [location.search]);

  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [status, setStatus] = useState('');
  const [error, setError] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [isVerifying, setIsVerifying] = useState(true);
  const [tokenValid, setTokenValid] = useState(false);
  const [resetComplete, setResetComplete] = useState(false);

  useEffect(() => {
    let isMounted = true;

    setStatus('');
    setError('');
    setResetComplete(false);
    setPassword('');
    setConfirmPassword('');

    if (!token) {
      setIsVerifying(false);
      setTokenValid(false);
      setError('Invalid or expired reset token.');
      return () => {
        isMounted = false;
      };
    }

    setIsVerifying(true);
    api
      .get('/reset-password', { params: { token } })
      .then(() => {
        if (!isMounted) return;
        setTokenValid(true);
        setIsVerifying(false);
      })
      .catch((err) => {
        if (!isMounted) return;
        setTokenValid(false);
        setIsVerifying(false);
        setError(err.response?.data?.error || 'Unable to verify reset link. Please request a new one.');
      });

    return () => {
      isMounted = false;
    };
  }, [token]);

  if (loggedIn) {
    return <Navigate to="/" replace />;
  }

  const handleSubmit = async (event) => {
    event.preventDefault();
    if (!tokenValid || resetComplete) {
      return;
    }

    if (!validatePassword(password)) {
      setError(PASSWORD_REQUIREMENTS);
      setStatus('');
      return;
    }

    if (password !== confirmPassword) {
      setError('Passwords do not match.');
      setStatus('');
      return;
    }

    setIsSubmitting(true);
    setError('');
    setStatus('');

    try {
      await api.post('/reset-password', {
        token,
        password,
      });
      setStatus('Your password has been reset. You can now sign in with your new password.');
      setResetComplete(true);
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to reset password. Please try again.');
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="authPageLayout">
      <div className="authPage">
        <div className="authPage__formPanel">
          <form className="authPage__form" onSubmit={handleSubmit} noValidate>
            <div>
              <h1 className="authPage__title">Reset your password</h1>
              <p className="authPage__subtitle">Choose a new password to secure your Winfluence account.</p>
          </div>

          {isVerifying ? (
            <p className="authPage__helperText" role="status">
              Verifying reset link…
            </p>
          ) : !tokenValid ? (
            <>
              {error && (
                <p className="authPage__error" role="alert">
                  {error}
                </p>
              )}
              <button
                type="button"
                className="authPage__primaryButton"
                onClick={() => navigate('/forgot-password')}
              >
                Request a new reset link
              </button>
              <button type="button" className="authPage__secondaryButton" onClick={() => navigate('/login')}>
                Back to Sign In
              </button>
            </>
          ) : resetComplete ? (
            <>
              {status && (
                <p className="authPage__success" role="status">
                  {status}
                </p>
              )}
              <button type="button" className="authPage__primaryButton" onClick={() => navigate('/login')}>
                Go to Sign In
              </button>
            </>
          ) : (
            <>
              <label className="authPage__label" htmlFor="password">
                New Password
              </label>
              <input
                id="password"
                name="password"
                type="password"
                autoComplete="new-password"
                className="authPage__input"
                placeholder="Enter a new password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                disabled={isSubmitting}
                aria-invalid={error ? 'true' : 'false'}
                aria-describedby={error ? 'reset-password-error' : undefined}
              />

              <label className="authPage__label" htmlFor="confirm-password">
                Confirm New Password
              </label>
              <input
                id="confirm-password"
                name="confirm-password"
                type="password"
                autoComplete="new-password"
                className="authPage__input"
                placeholder="Re-enter your new password"
                value={confirmPassword}
                onChange={(event) => setConfirmPassword(event.target.value)}
                disabled={isSubmitting}
                aria-invalid={error ? 'true' : 'false'}
                aria-describedby={error ? 'reset-password-error' : undefined}
              />

              {error && (
                <p id="reset-password-error" className="authPage__error" role="alert">
                  {error}
                </p>
              )}

              {status && (
                <p className="authPage__success" role="status">
                  {status}
                </p>
              )}

              <button type="submit" className="authPage__primaryButton" disabled={isSubmitting}>
                {isSubmitting ? 'Updating Password…' : 'Reset Password'}
              </button>

              <button
                type="button"
                className="authPage__secondaryButton"
                onClick={() => navigate('/login')}
                disabled={isSubmitting}
              >
                Back to Sign In
              </button>
            </>
          )}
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

export default ResetPasswordPage;

