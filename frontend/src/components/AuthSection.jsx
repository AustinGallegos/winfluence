import { useNavigate } from 'react-router-dom';
import { useAuthState } from '../context/AuthContext';
import { SPORT_BLURB_NAMES } from '../constants/sports.js';

const DEFAULT_MARKETING_COPY =
  'Influence the odds, and win. Sign in to prove to the world you know sports best.';

export default function AuthSection({ sport }) {
  const { loggedIn } = useAuthState();
  const navigate = useNavigate();

  const marketingSportName = sport ? SPORT_BLURB_NAMES[sport] ?? sport : null;
  const marketingCopy = marketingSportName
    ? `Influence the odds, and win. Sign in to prove to the world you know ${marketingSportName} best.`
    : DEFAULT_MARKETING_COPY;

  if (!loggedIn) {
    return (
      <section className="authCard glassCard">
        <p className="authCard__eyebrow">Welcome to Winfluence</p>
        <h3 className="authCard__title">Start Winning</h3>
        <p className="authCard__copy">{marketingCopy}</p>
        <div className="authButtonGroup">
          <button
            onClick={() => navigate('/login')}
            className="loginBtn"
            type="button"
          >
            Sign In
          </button>
          <button
            onClick={() => navigate('/signup')}
            className="signupBtn"
            type="button"
          >
            Create Account
          </button>
        </div>
      </section>
    );
  }

  return null;
}
