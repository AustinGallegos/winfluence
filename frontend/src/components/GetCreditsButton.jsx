import { useEffect, useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { useAuthState, useAuthDispatch } from '../context/AuthContext';
import api from '../api';

export default function GetCreditsButton() {
  const { loggedIn } = useAuthState();
  const dispatch = useAuthDispatch();
  const [loading, setLoading] = useState(false);
  const [remaining, setRemaining] = useState(null);
  const [next, setNext] = useState(null);
  const navigate = useNavigate();
  const location = useLocation();

  const fetchStatus = async () => {
    try {
      const res = await api.get('/reward');
      setRemaining(res.data.remaining);
      setNext(res.data.next ? new Date(res.data.next) : null);
    } catch (err) {
      console.error(err);
    }
  };

  useEffect(() => {
    if (loggedIn) fetchStatus();
  }, [loggedIn]);

  useEffect(() => {
    if (!next) return;
    const timeout = next.getTime() - Date.now();
    if (timeout <= 0) {
      fetchStatus();
      return;
    }
    const id = setTimeout(fetchStatus, timeout);
    return () => clearTimeout(id);
  }, [next]);

  if (!loggedIn) return null;

  const handleClick = () => {
    if (loading || (typeof remaining === 'number' && remaining <= 0)) {
      return;
    }
    setLoading(true);
    (async () => {
      try {
        await new Promise((resolve) => setTimeout(resolve, 3000));
        const res = await api.post('/reward');
        dispatch({ type: 'UPDATE_BALANCE', balance: res.data.balance });
        setRemaining(res.data.remaining);
        setNext(res.data.next ? new Date(res.data.next) : null);
      } catch (err) {
        console.error(err);
        await fetchStatus();
      } finally {
        setLoading(false);
      }
    })();
  };

  let label;
  if (loading) {
    label = 'Depositing credits…';
  } else if (remaining > 0) {
    label = `Get Free Credits (${remaining} left)`;
  } else if (next) {
    const time = next.toLocaleTimeString('en-US', {
      hour: 'numeric',
      minute: '2-digit',
      hour12: true,
    });
    label = `Next Reward at ${time}`;
  } else {
    label = 'Get Free Credits';
  }

  const handleBuy = () => {
    const from = `${location.pathname}${location.search || ''}${location.hash || ''}`;
    navigate('/credits', { state: { from } });
  };

  const isDisabled = loading || (typeof remaining === 'number' && remaining <= 0);

  return (
    <section className="creditsCard glassCard">
      <p className="creditsCard__eyebrow">Daily Boost</p>
      <h4 className="creditsCard__title">Earn Free Credits</h4>
      <p className="creditsCard__copy">
        Collect bonus credits or purchase a
        bundle instantly.
      </p>
      <div className="creditsCard__actions">
        <button
          type="button"
          className="creditsCard__primary"
          onClick={handleClick}
          disabled={isDisabled}
        >
          {label}
        </button>
        <button
          type="button"
          className="creditsCard__secondary"
          onClick={handleBuy}
          disabled={loading}
        >
          Buy Credits
        </button>
      </div>
    </section>
  );
}
