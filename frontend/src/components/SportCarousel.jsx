import { useEffect, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import { SPORTS } from "../constants/sports.js";

function SportCarousel({ activeSport, activeSportLabel }) {
  const navigate = useNavigate();
  const scrollerRef = useRef(null);
  const [shouldCenter, setShouldCenter] = useState(false);

  const navLabel = activeSportLabel
    ? `Select a sport (currently ${activeSportLabel})`
    : "Select a sport";

  const handleSelect = (sportId) => {
    if (sportId === activeSport) {
      return;
    }

    navigate(`/sport/${sportId}`);
  };

  useEffect(() => {
    const scroller = scrollerRef.current;
    if (!scroller) {
      return;
    }

    const updateCenterState = () => {
      const scrollerWidth = scroller.scrollWidth;
      const viewportWidth = scroller.clientWidth;
      const nextShouldCenter = scrollerWidth <= viewportWidth + 1;

      setShouldCenter((prev) =>
        prev === nextShouldCenter ? prev : nextShouldCenter
      );
    };

    updateCenterState();

    const handleResize = () => updateCenterState();
    window.addEventListener("resize", handleResize);

    let resizeObserver;
    if (typeof ResizeObserver !== "undefined") {
      resizeObserver = new ResizeObserver(() => updateCenterState());
      resizeObserver.observe(scroller);
    }

    return () => {
      window.removeEventListener("resize", handleResize);
      if (resizeObserver) {
        resizeObserver.disconnect();
      }
    };
  }, []);

  return (
    <nav className="sportCarousel" aria-label={navLabel}>
      <div
        ref={scrollerRef}
        className={`sportCarousel__scroller${
          shouldCenter ? " sportCarousel__scroller--centered" : ""
        }`}
      >
        {SPORTS.map(({ id, label }) => {
          const isActive = id === activeSport;

          return (
            <button
              key={id}
              type="button"
              className={`sportCarousel__chip${
                isActive ? " sportCarousel__chip--active" : ""
              }`}
              onClick={() => handleSelect(id)}
              aria-current={isActive ? "page" : undefined}
            >
              <span className="sportCarousel__label">{label}</span>
            </button>
          );
        })}
      </div>
    </nav>
  );
}

export default SportCarousel;
