import { useState } from 'react';
import api from '../api';
import { validatePassword, PASSWORD_REQUIREMENTS } from '../utils/password';

export default function ChangePasswordForm() {
  const [form, setForm] = useState({
    old_password: '',
    new_password: '',
    confirm_password: '',
  });
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    setSuccess('');
    if (!validatePassword(form.new_password)) {
      setError(PASSWORD_REQUIREMENTS);
      return;
    }
    if (form.new_password !== form.confirm_password) {
      setError('Passwords do not match.');
      return;
    }
    try {
      await api.post('/change-password', {
        old_password: form.old_password,
        new_password: form.new_password,
      });
      setSuccess('Password changed. Please log in again.');
      setForm({ old_password: '', new_password: '', confirm_password: '' });
      setTimeout(() => window.location.reload(), 1000);
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to change password');
    }
  };

  return (
    <form onSubmit={handleSubmit} className="changePasswordForm">
      <input
        type="password"
        placeholder="Current Password"
        value={form.old_password}
        onChange={(e) => setForm({ ...form, old_password: e.target.value })}
        className="authInput"
      />
      <input
        type="password"
        placeholder="New Password"
        value={form.new_password}
        onChange={(e) => setForm({ ...form, new_password: e.target.value })}
        className="authInput"
      />
      <input
        type="password"
        placeholder="Confirm New Password"
        value={form.confirm_password}
        onChange={(e) => setForm({ ...form, confirm_password: e.target.value })}
        className="authInput"
      />
      <button type="submit" className="profileBtn">
        Submit
      </button>
      {error && (
        <p className="authError" role="alert">
          {error}
        </p>
      )}
      {success && <p className="authSuccess">{success}</p>}
    </form>
  );
}
