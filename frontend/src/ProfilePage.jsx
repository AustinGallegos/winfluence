import { useEffect } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import App from "./App.jsx";
import { useAuthState } from "./context/AuthContext";

function ProfilePage() {
  const navigate = useNavigate();
  const location = useLocation();
  const from = location.state?.from;
  const { loggedIn, isSessionChecked } = useAuthState();

  useEffect(() => {
    if (isSessionChecked && !loggedIn) {
      navigate("/", { replace: true });
    }
  }, [isSessionChecked, loggedIn, navigate]);

  const handleShowSports = () => {
    if (typeof from === "string" && from.length > 0) {
      navigate(from);
    } else {
      navigate("/");
    }
  };

  const handleActiveBetSelect = (sportSlug, selectedEvent) => {
    if (typeof sportSlug === "string" && sportSlug.length > 0) {
      const eventState =
        selectedEvent && typeof selectedEvent === "object"
          ? {
              id: selectedEvent.id,
              event: selectedEvent.event,
              description: selectedEvent.description,
              endTime: selectedEvent.endTime,
              startTime: selectedEvent.startTime,
              timeLeft: selectedEvent.timeLeft,
              sideA: selectedEvent.sideA,
              sideB: selectedEvent.sideB,
              sideAColor: selectedEvent.sideAColor,
              sideBColor: selectedEvent.sideBColor,
              winner: selectedEvent.winner,
            }
          : undefined;

      navigate(`/sport/${sportSlug}`, {
        state: eventState ? { selectedEvent: eventState } : undefined,
      });
    }
  };

  if (!isSessionChecked || !loggedIn) {
    return null;
  }

  return (
    <App
      initialView="profile"
      onShowSports={handleShowSports}
      onActiveBetSelect={handleActiveBetSelect}
    />
  );
}

export default ProfilePage;
