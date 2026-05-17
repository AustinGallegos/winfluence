import { useLocation, useNavigate } from 'react-router-dom';
import api from '../api';
import { useAuthDispatch, useAuthState } from '../context/AuthContext';
import BalanceDisplay from './BalanceDisplay.jsx';
import NotificationsBell from './NotificationsBell.jsx';

function HeaderAuthButtons({
  className = '',
  profileButtonText = 'Profile',
  onProfileAction,
  onLogout,
}) {
  const { loggedIn, username } = useAuthState();
  const dispatch = useAuthDispatch();
  const navigate = useNavigate();
  const location = useLocation();

  const displayName = username || 'Player';

  const classes = ['headerAuthButtons'];
  if (loggedIn) {
    classes.push('headerAuthButtons--loggedIn');
  }
  if (className) {
    classes.push(className);
  }

  const handleProfileClick = () => {
    if (typeof onProfileAction === 'function') {
      onProfileAction();
      return;
    }

    navigate('/profile', { state: { from: location.pathname } });
  };

  const handleLogoutClick = async () => {
    if (typeof onLogout === 'function') {
      await onLogout();
      return;
    }

    try {
      await api.post('/logout');
    } catch (err) {
      console.error(err);
    }

    dispatch({ type: 'LOGOUT' });
    navigate('/', { replace: true });
  };

  if (!loggedIn) {
    return (
      <div className={classes.join(' ')}>
        <button
          type="button"
          className="headerAuthButtons__primary"
          onClick={() => navigate('/login')}
        >
          Sign In
        </button>
        <button
          type="button"
          className="headerAuthButtons__secondary"
          onClick={() => navigate('/signup')}
        >
          Sign Up
        </button>
      </div>
    );
  }

  return (
    <div className={classes.join(' ')}>
      <p className="headerAuthButtons__signedIn">
        Signed in as <span className="headerAuthButtons__username">{displayName}</span>
      </p>
      <div className="headerAuthButtons__userActions">
        <NotificationsBell loggedIn={loggedIn} />
        <BalanceDisplay />
        <button
          type="button"
          className="profileBtn"
          onClick={handleProfileClick}
        >
          {profileButtonText}
        </button>
        <button
          type="button"
          className="logoutBtn"
          onClick={handleLogoutClick}
        >
          Logout
        </button>
      </div>
    </div>
  );
}

export default HeaderAuthButtons;
