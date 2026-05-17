import { useEffect, useState } from 'react';
import api from '../api';
import { formatDollars } from '../utils/money';
import ActiveBetEvents from './ActiveBetEvents';
import PreviousBetEvents from './PreviousBetEvents';
import ChangePasswordForm from './ChangePasswordForm';
import ChangeUsernameForm from './ChangeUsernameForm';
import { useAuthDispatch } from '../context/AuthContext';
import Ledger from './Ledger';

export default function Profile({ onSelect = () => {} }) {
  const [profile, setProfile] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [tab, setTab] = useState('info');
  const [showChangePassword, setShowChangePassword] = useState(false);
  const [showChangeUsername, setShowChangeUsername] = useState(false);
  const dispatch = useAuthDispatch();

  useEffect(() => {
    const fetchProfile = async () => {
      try {
        const res = await api.get('/profile');
        setProfile(res.data);

        const updateBalance = (balance) => {
          if (typeof balance === 'number') {
            dispatch({ type: 'UPDATE_BALANCE', balance });
          }
        };

        let balanceUpdated = false;

        try {
          const sessionRes = await api.get('/session');
          const sessionBalance = sessionRes?.data?.user?.balance;
          if (typeof sessionBalance === 'number') {
            updateBalance(sessionBalance);
            balanceUpdated = true;
          }
        } catch (sessionErr) {
          console.error(sessionErr);
        }

        if (!balanceUpdated) {
          updateBalance(res?.data?.balance);
        }
      } catch (err) {
        console.error(err);
        setError('Failed to load profile');
      } finally {
        setLoading(false);
      }
    };
    fetchProfile();
  }, [dispatch]);

  if (loading) {
    return <p>Loading profile...</p>;
  }

  if (error) {
    return <p>{error}</p>;
  }

  return (
    <div className="profileCard glassCard">
      <h3>Profile</h3>
      <div className="buttonRow">
        <button className="scheduleBtn" onClick={() => setTab('info')}>
          Info
        </button>
        <button className="scheduleBtn" onClick={() => setTab('previous-bets')}>
          Previous Bets
        </button>
        <button className="scheduleBtn" onClick={() => setTab('bets')}>
          Active Bets
        </button>
        <button className="scheduleBtn" onClick={() => setTab('ledger')}>
          Ledger
        </button>
      </div>

      {tab === 'info' && (
        <>
          <p>
            <strong>Username:</strong> {profile.username}
          </p>
          <button
            className="profileBtn"
            onClick={() => setShowChangeUsername((prev) => !prev)}
          >
            Change Username
          </button>
          {showChangeUsername && (
            <ChangeUsernameForm
              currentUsername={profile.username}
              onSuccess={(newUsername) => {
                setProfile((prev) => ({ ...prev, username: newUsername }));
                dispatch({ type: 'UPDATE_USERNAME', username: newUsername });
              }}
            />
          )}
          <button
            className="profileBtn"
            onClick={() => setShowChangePassword((prev) => !prev)}
          >
            Change Password
          </button>
          {showChangePassword && <ChangePasswordForm />}
          <p>
            <strong>Email:</strong> {profile.email}
          </p>
          <p>
            <strong>Balance:</strong> {formatDollars(profile.balance)}
          </p>
        </>
      )}

      {tab === 'bets' && <ActiveBetEvents onSelect={onSelect} />}
      {tab === 'previous-bets' && <PreviousBetEvents onSelect={onSelect} />}
      {tab === 'ledger' && <Ledger />}
    </div>
  );
}
