import { useLocation, useNavigate, useParams } from "react-router-dom";
import App from "./App.jsx";

function SportPage() {
  const { sport } = useParams();
  const navigate = useNavigate();
  const location = useLocation();

  const { selectedEvent } = location.state || {};

  const handleProfileNavigate = () => {
    navigate("/profile", { state: { from: location.pathname } });
  };

  return (
    <App
      sport={sport}
      initialSelectedEvent={selectedEvent}
      onShowSports={() => navigate('/')}
      onProfileNavigate={handleProfileNavigate}
    />
  );
}

export default SportPage;
