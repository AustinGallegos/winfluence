import { useState } from 'react';
import { Navigate, useNavigate } from 'react-router-dom';
import api from './api';
import { useAuthState } from './context/AuthContext';
import logoMain from './assets/winfluence-logo.png';
import './LoginPage.css';
import SupportFooter from './components/SupportFooter.jsx';

function ForgotPasswordPage() {
  const { loggedIn } = useAuthState();
  const navigate = useNavigate();
  const [email, setEmail] = useState('');
  const [status, setStatus] = useState('');
  const [error, setError] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  if (loggedIn) {
    return <Navigate to="/" replace />;
  }

  const handleSubmit = async (event) => {
    event.preventDefault();
    const trimmedEmail = email.trim();

    if (!trimmedEmail) {
      setError('Please enter your email.');
      setStatus('');
      return;
    }

    setIsSubmitting(true);
    setError('');
    setStatus('');

    try {
      const response = await api.post('/forgot-password', {
        email: trimmedEmail,
      });
      setStatus(
        response.data?.message ||
          "If an account exists for the provided email then you'll receive a message with steps to reset your password.",
      );
      setEmail('');
    } catch (err) {
      setError(err.response?.data?.error || 'Unable to process your request. Please try again.');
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
              <h1 className="authPage__title">Forgot Password?</h1>
              <p className="authPage__subtitle">
              Enter the email associated with your account and we’ll send you instructions to reset your password.
            </p>
          </div>

          <label className="authPage__label" htmlFor="email">
            Email
          </label>
          <input
            id="email"
            name="email"
            type="email"
            autoComplete="email"
            className="authPage__input"
            placeholder="Enter your Email"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            disabled={isSubmitting}
            aria-invalid={error ? 'true' : 'false'}
            aria-describedby={error ? 'forgot-password-error' : undefined}
          />

          {error && (
            <p id="forgot-password-error" className="authPage__error" role="alert">
              {error}
            </p>
          )}

          {status && (
            <p className="authPage__success" role="status">
              {status}
            </p>
          )}

          <button type="submit" className="authPage__primaryButton" disabled={isSubmitting}>
            {isSubmitting ? 'Sending Instructions…' : 'Send Reset Instructions'}
          </button>

          <button
            type="button"
            className="authPage__secondaryButton"
            onClick={() => navigate('/login')}
            disabled={isSubmitting}
          >
            Back to Sign In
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

export default ForgotPasswordPage;

