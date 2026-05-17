import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import TopBalances from "./components/TopBalances.jsx";
import Logo from "./components/Logo.jsx";
import HeaderAuthButtons from "./components/HeaderAuthButtons.jsx";
import { SPORTS } from "./constants/sports.js";
import SupportFooter from "./components/SupportFooter.jsx";
import TopWins from "./components/TopWins.jsx";

function SportsHome() {
  const navigate = useNavigate();
  const [isHowToWinOpen, setIsHowToWinOpen] = useState(false);
  const [isWhoWeAreOpen, setIsWhoWeAreOpen] = useState(false);

  const isModalOpen = isHowToWinOpen || isWhoWeAreOpen;

  useEffect(() => {
    if (!isModalOpen) {
      return undefined;
    }

    const originalOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";

    const handleKeyDown = (event) => {
      if (event.key === "Escape") {
        setIsHowToWinOpen(false);
        setIsWhoWeAreOpen(false);
      }
    };

    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("keydown", handleKeyDown);
      document.body.style.overflow = originalOverflow;
    };
  }, [isModalOpen]);

  const openHowToWin = () => setIsHowToWinOpen(true);
  const closeHowToWin = () => setIsHowToWinOpen(false);
  const openWhoWeAre = () => setIsWhoWeAreOpen(true);
  const closeWhoWeAre = () => setIsWhoWeAreOpen(false);

  return (
    <div className="appShell">
      <div className="appShell__backdrop" aria-hidden="true" />
      <div className="container homePage">
        <header className="appHeader homePage__header">
          <Logo />
          <div className="appHeader__actions">
            <HeaderAuthButtons />
          </div>
        </header>

        <div className="homeLayout">
          <section className="homeMain">
            <div className="homeHero glassCard">
              <p className="homeHero__eyebrow">Choose your Arena</p>
              <h1 className="homeHero__title">Pick a Sport and Start Winning</h1>
              <p className="homeHero__copy">
                Select a league to browse live pools, upcoming matchups, and
                recent results. Your ultimate free sports-betting experience starts here.
              </p>
              <div className="howToWinPrompt">
                <button
                  type="button"
                  className="howToWinPrompt__button"
                  onClick={openWhoWeAre}
                >
                  Who We Are
                </button>
                <button
                  type="button"
                  className="howToWinPrompt__button"
                  onClick={openHowToWin}
                >
                  How to Win
                </button>
              </div>
            </div>

            <div className="sportsGrid">
              {SPORTS.map(({ id, label }) => (
                <button
                  key={id}
                  className="sportsCard glassCard"
                  onClick={() => navigate(`/sport/${id}`)}
                  type="button"
                >
                  <span className="sportsCard__label">{label}</span>
                  <span className="sportsCard__cta">Start Winning →</span>
                </button>
              ))}
            </div>
          </section>

          <aside className="homeAside">
            <TopBalances />
            <TopWins />
          </aside>
        </div>

        <SupportFooter />
      </div>

      {isHowToWinOpen && (
        <div
          className="howToWinModal"
          role="dialog"
          aria-modal="true"
          aria-labelledby="how-to-win-heading"
          onClick={closeHowToWin}
        >
          <div
            className="howToWinModal__content glassCard"
            onClick={(event) => event.stopPropagation()}
          >
            <header className="howToWinModal__header">
              <h2 id="how-to-win-heading">How to Win</h2>
            </header>
            <p className="howToWinModal__intro">
              WinFluence uses parimutuel pools which reward everyone who backs
              winning outcomes. Your share of the credits depends on how much
              you stake and how many players join you on the same side.
            </p>
            <ol className="howToWinModal__steps">
              <li>
                <strong>Join a pool.</strong> Pick a matchup, choose your outcome,
                and lock in your credits. Every entry feeds the same prize pool.
              </li>
              <li>
                <strong>Watch the odds move.</strong> Payout multipliers shift as
                more players back each side—the fewer winners there are, the larger
                each share becomes.
              </li>
              <li>
                <strong>Get paid when you’re right.</strong> When the event settles,
                the pool is split among winners in proportion to their stakes and
                balances are updated automatically.
              </li>
            </ol>
            <button
              type="button"
              className="howToWinModal__cta"
              onClick={closeHowToWin}
            >
              Start Winning
            </button>
          </div>
        </div>
      )}

      {isWhoWeAreOpen && (
        <div
          className="howToWinModal"
          role="dialog"
          aria-modal="true"
          aria-labelledby="who-we-are-heading"
          onClick={closeWhoWeAre}
        >
          <div
            className="howToWinModal__content glassCard"
            onClick={(event) => event.stopPropagation()}
          >
            <header className="howToWinModal__header">
              <h2 id="who-we-are-heading">Who We Are</h2>
            </header>
            <p className="howToWinModal__intro">
              WinFluence is a free-to-play sports prediction arena built around
              social competition and parimutuel pools. We created this
              experience so every fan can learn the thrill of strategic
              wagering without risking real money.
            </p>
            <p className="howToWinModal__intro">
              Explore live and upcoming matchups, follow top performers, and
              climb the leaderboards as you sharpen your game-day instincts
              alongside the community.
            </p>
            <button
              type="button"
              className="howToWinModal__cta"
              onClick={closeWhoWeAre}
            >
              Explore Pools
            </button>
          </div>
        </div>
      )}
    </div>
  );
}

export default SportsHome;
export { SPORTS };
