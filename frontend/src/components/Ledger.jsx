import { useEffect, useRef, useState } from 'react';
import { useAuthState } from '../context/AuthContext';
import api from '../api';
import { formatDollars } from '../utils/money';

export default function Ledger() {
  const { balance: authBalance } = useAuthState();
  const [transactions, setTransactions] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [offset, setOffset] = useState(0);
  const [hasMore, setHasMore] = useState(true);
  const limit = 20;

  const fetchMore = async () => {
    setLoading(true);
    try {
      const res = await api.get('/ledger', { params: { offset } });
      const fetchedTransactions = Array.isArray(res?.data?.transactions)
        ? res.data.transactions
        : [];
      setTransactions((prev) => [...prev, ...fetchedTransactions]);
      setOffset((prev) => prev + fetchedTransactions.length);
      if (fetchedTransactions.length < limit) {
        setHasMore(false);
      }
    } catch (err) {
      console.error(err);
      setError('Failed to load ledger');
    } finally {
      setLoading(false);
    }
  };

  const fetchedRef = useRef(false);

  useEffect(() => {
    if (fetchedRef.current) return;
    fetchedRef.current = true;
    fetchMore();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  if (loading && transactions.length === 0) {
    return <p>Loading ledger...</p>;
  }

  if (error) {
    return <p>{error}</p>;
  }

  const fallbackBalance = transactions.reduce(
    (sum, t) => sum + t.amount,
    0,
  );
  let balance = Number.isFinite(authBalance) ? authBalance : fallbackBalance;
  const rows = transactions.map((t) => {
    const currentBalance = balance;
    balance -= t.amount;
    const row = (
      <tr key={t.id}>
        <td>{new Date(t.created_at).toLocaleString()}</td>
        <td>{t.type}</td>
        <td>{formatDollars(t.amount)}</td>
        <td>{formatDollars(currentBalance)}</td>
      </tr>
    );
    return row;
  });

  return (
    <div>
      <table className="ledger">
        <thead>
          <tr>
            <th>Date</th>
            <th>Type</th>
            <th>Amount</th>
            <th>Balance</th>
          </tr>
        </thead>
        <tbody>{rows}</tbody>
      </table>
      {hasMore && !loading && (
        <button className="profileBtn" onClick={fetchMore}>
          Load More
        </button>
      )}
    </div>
  );
}
