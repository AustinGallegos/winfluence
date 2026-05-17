import { useState } from 'react';
import { Navigate, useNavigate } from 'react-router-dom';
import api from './api';
import { useAuthState } from './context/AuthContext';
import { validatePassword, PASSWORD_REQUIREMENTS } from './utils/password';
import logoMain from './assets/winfluence-logo.png';
import './LoginPage.css';
import SupportFooter from './components/SupportFooter.jsx';

const USERNAME_REGEX = /^[a-zA-Z0-9_]{3,20}$/;

function SignupPage() {
  const { loggedIn } = useAuthState();
  const navigate = useNavigate();
  const [form, setForm] = useState({ email: '', username: '', password: '' });
  const [errors, setErrors] = useState({ email: '', username: '', password: '' });
  const [status, setStatus] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  if (loggedIn) {
    return <Navigate to="/" replace />;
  }

  const validate = () => {
    const emailTrimmed = form.email.trim();
    const usernameTrimmed = form.username.trim();

    const newErrors = { email: '', username: '', password: '' };

    if (!emailTrimmed) {
      newErrors.email = 'Email is required.';
    } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(emailTrimmed)) {
      newErrors.email = 'Enter a valid email address.';
    }

    if (!usernameTrimmed) {
      newErrors.username = 'Username is required.';
    } else if (!USERNAME_REGEX.test(usernameTrimmed)) {
      newErrors.username = 'Username must be 3-20 letters, numbers, or underscores.';
    }

    if (!form.password) {
      newErrors.password = 'Password is required.';
    } else if (!validatePassword(form.password)) {
      newErrors.password = PASSWORD_REQUIREMENTS;
    }

    setErrors(newErrors);
    return !newErrors.email && !newErrors.username && !newErrors.password;
  };

  const handleChange = (e) => {
    const { name, value } = e.target;
    setForm((prev) => ({ ...prev, [name]: value }));
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setStatus('');

    if (!validate()) {
      return;
    }

    setIsSubmitting(true);
    try {
      await api.post('/signup', {
        email: form.email.trim(),
        username: form.username.trim(),
        password: form.password,
      });
      setStatus('Signup successful! Check your email to verify your account.');
      setForm({ email: '', username: '', password: '' });
      setErrors({ email: '', username: '', password: '' });
    } catch (err) {
      const message =
        err?.response?.data?.error ||
        err?.message ||
        'Signup failed.';
      setStatus(message);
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
              <h1 className="authPage__title">Create Account</h1>
              <p className="authPage__subtitle">Sign up and receive 1,000 bonus credits!</p>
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
            placeholder="you@example.com"
            value={form.email}
            onChange={handleChange}
            disabled={isSubmitting}
            aria-invalid={errors.email ? 'true' : 'false'}
            aria-describedby={errors.email ? 'email-error' : undefined}
          />
          {errors.email && (
            <p id="email-error" className="authPage__error" role="alert">
              {errors.email}
            </p>
          )}

          <label className="authPage__label" htmlFor="username">
            Username
          </label>
          <input
            id="username"
            name="username"
            type="text"
            autoComplete="username"
            className="authPage__input"
            placeholder="Choose a Username"
            value={form.username}
            onChange={handleChange}
            disabled={isSubmitting}
            aria-invalid={errors.username ? 'true' : 'false'}
            aria-describedby={errors.username ? 'username-error' : undefined}
          />
          {errors.username && (
            <p id="username-error" className="authPage__error" role="alert">
              {errors.username}
            </p>
          )}

          <label className="authPage__label" htmlFor="password">
            Password
          </label>
          <input
            id="password"
            name="password"
            type="password"
            autoComplete="new-password"
            className="authPage__input"
            placeholder="Create a Password"
            value={form.password}
            onChange={handleChange}
            disabled={isSubmitting}
            aria-invalid={errors.password ? 'true' : 'false'}
            aria-describedby={errors.password ? 'password-error' : undefined}
          />
          {errors.password && (
            <p id="password-error" className="authPage__error" role="alert">
              {errors.password}
            </p>
          )}

          {status && <p className="authPage__helperText">{status}</p>}

          <button
            type="submit"
            className="authPage__primaryButton"
            disabled={isSubmitting}
          >
            {isSubmitting ? 'Creating Account…' : 'Sign Up'}
          </button>

          <button
            type="button"
            className="authPage__secondaryButton"
            onClick={() => navigate('/login')}
            disabled={isSubmitting}
          >
            Back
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

export default SignupPage;
