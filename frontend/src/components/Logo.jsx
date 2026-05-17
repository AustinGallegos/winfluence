import { useCallback } from "react";
import { useNavigate } from "react-router-dom";

const logoModules = import.meta.glob(
  "../assets/winfluence-logo.{png,jpg,jpeg,svg}",
  {
    eager: true,
    import: "default",
  },
);

const [logoSrc] = Object.values(logoModules);

function Logo() {
  const navigate = useNavigate();

  const handleClick = useCallback(
    (event) => {
      event.preventDefault();
      navigate("/");
    },
    [navigate],
  );

  return (
    <a href="/" className="appLogo" aria-label="Winfluence home" onClick={handleClick}>
      {typeof logoSrc === "string" ? (
        <img src={logoSrc} alt="Winfluence logo" />
      ) : (
        <span className="appLogoText" aria-hidden="true">
          Winfluence
        </span>
      )}
    </a>
  );
}

export default Logo;
