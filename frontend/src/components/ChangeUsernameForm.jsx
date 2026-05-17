import { useState } from 'react';
import api from '../api';

export default function ChangeUsernameForm({ currentUsername = '', onSuccess = () => {} }) {
  const [username, setUsername] = useState(currentUsername);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    setSuccess('');
    try {
      await api.post('/change-username', { username });
      setSuccess('Username updated.');
      onSuccess(username);
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to change username');
    }
  };

  return (
    <form onSubmit={handleSubmit} className="changePasswordForm">
      <input
        type="text"
        placeholder="New Username"
        value={username}
        onChange={(e) => setUsername(e.target.value)}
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
