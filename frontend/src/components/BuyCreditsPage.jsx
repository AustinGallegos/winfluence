import { useState } from 'react';
import { loadStripe } from '@stripe/stripe-js';
import { Elements } from '@stripe/react-stripe-js';
import api from '../api';
import { useAuthState } from '../context/AuthContext';
import { STRIPE_PUBLISHABLE_KEY } from '../config';
import Logo from './Logo.jsx';
import HeaderAuthButtons from './HeaderAuthButtons.jsx';
import SupportFooter from './SupportFooter.jsx';

const stripePromise = loadStripe(STRIPE_PUBLISHABLE_KEY);

export default function BuyCreditsPage({ onBack }) {
  const packages = [
    { credits: 1000, price: 0.99 },
    { credits: 3000, price: 1.99 },
    { credits: 10000, price: 4.99 },
    { credits: 25000, price: 9.99 },
    { credits: 100000, price: 19.99 },
    { credits: 1000000, price: 99.99 },
  ];

  const { loggedIn } = useAuthState();
  const [loading, setLoading] = useState(false);

  const handlePurchase = async (credits) => {
    if (!loggedIn) {
      alert('You must log in to purchase credits.');
      return;
    }
    setLoading(true);
    try {
      const stripe = await stripePromise;
      const res = await api.post('/create-checkout-session', { credits });
      const sessionId = res.data?.sessionId || res.data?.id;
      if (sessionId) {
        await stripe.redirectToCheckout({ sessionId });
      } else if (res.data?.url) {
        window.location.href = res.data.url;
      }
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const featuredThreshold = packages[packages.length - 1].credits;

  return (
    <Elements stripe={stripePromise}>
      <div className="appShell">
        <div className="appShell__backdrop" aria-hidden="true" />
        <div className="container creditsPage">
          <header className="appHeader creditsPage__header">
            <Logo />
            <div className="appHeader__actions">
              {onBack && (
                <button type="button" className="backButton" onClick={onBack}>
                  Back to Events
                </button>
              )}
              <HeaderAuthButtons />
            </div>
          </header>

          <section className="creditsHero glassCard">
            <p className="creditsHero__eyebrow">Top up instantly</p>
            <h1 className="creditsHero__title">Boost your Bankroll</h1>
            <p className="creditsHero__copy">
              Select the bundle that fits your strategy and jump back into the
              action with a refreshed balance.
            </p>
            {loading && (
              <p className="creditsHero__status" role="status">
                Preparing checkout…
              </p>
            )}
          </section>

          <div className="creditsGrid">
            {packages.map(({ credits, price }) => {
              const isFeatured = credits === featuredThreshold;
              return (
                <button
                  key={credits}
                  type="button"
                  className={`creditPackage glassCard${
                    isFeatured ? " creditPackage--featured" : ""
                  }`}
                  onClick={() => handlePurchase(credits)}
                  disabled={loading}
                >
                  <span className="creditPackage__eyebrow">
                    {isFeatured ? "Best value" : "Popular choice"}
                  </span>
                  <span className="creditPackage__credits">
                    {`${credits.toLocaleString()} credits`}
                  </span>
                  <span className="creditPackage__price">${price}</span>
                  <span className="creditPackage__cta">Purchase</span>
                </button>
              );
            })}
          </div>

          <SupportFooter />
        </div>
      </div>
    </Elements>
  );
}
