# Frontend

This app is the WinFluence frontend, built with React 19 and Vite. It provides the sports home experience, sport-specific betting views, authentication flows, profile screens, leaderboards, notifications, and Stripe-based credit purchases.

## Local Development

From the `frontend/` directory:

```bash
npm install
cp .env.example .env
npm run dev
```

Current runtime behavior:

- The Vite dev server runs on `http://localhost:5173` by default.
- The frontend expects the backend API at `http://localhost:8080` unless `VITE_API_BASE_URL` is overridden.
- Start from `frontend/.env.example` and keep your real `frontend/.env` local only.
- The backend must allow the frontend origin for cookies and CORS in local development.

## Available Scripts

| Command | Purpose |
| --- | --- |
| `npm run dev` | Start the Vite development server. |
| `npm run build` | Create a production build with Vite. |
| `npm run preview` | Preview the production build locally. |
| `npm run lint` | Run ESLint across the frontend. |
| `npm run test` | Run the Vitest test suite. |

## Environment Variables

The frontend reads environment variables from Vite and will fail at startup if required values are missing.

Copy `frontend/.env.example` to `frontend/.env` for local development, then set the values for your environment.

| Variable | Required | Example | Purpose |
| --- | --- | --- | --- |
| `VITE_API_BASE_URL` | Yes | `http://localhost:8080` | Base URL for the backend API used by Axios requests. |
| `VITE_STRIPE_PUBLISHABLE_KEY` | Yes | `pk_test_your_publishable_key` | Stripe publishable key used for credit purchase flows. |

If either variable is unset, the app throws during startup.

## App Structure And Routes

The frontend currently defines these top-level routes:

| Route | Purpose |
| --- | --- |
| `/` | Sports home page with sport selection, leaderboards, and intro modals. |
| `/sport/:sport` | Sport-specific event browsing and betting experience. |
| `/profile` | User profile and account management views. |
| `/credits` | Credits purchase flow. |
| `/credits/success` | Stripe checkout success screen. |
| `/login` | Login page. |
| `/signup` | Signup page. |
| `/forgot-password` | Password reset request page. |
| `/reset-password` | Password reset completion page. |

Unknown routes redirect back to `/`.

## Feature Overview

### Sports And Betting

- Sports home for currently active sports such as NFL, NCAA Football, NBA, MLB, Boxing, and NASCAR.
- Sport-specific pages for browsing current, previous, and future events.
- Betting flows for parimutuel pools and fixed-odds events where the selected event supports them.
- Views for pool details, schedule browsing, active bets, previous bet events, and event history.

### Account And Social Features

- Signup, login, logout, forgot-password, and reset-password flows.
- Profile management including account details, username changes, and password changes.
- Leaderboards for balances, total wins, sport earnings, and sport wins.
- Notifications, ledger/history, and current balance displays for signed-in users.

### Payments

- Stripe-driven credit purchase flow.
- Checkout success handling after a completed Stripe session.

## Testing Notes

- Tests run with Vitest in a `jsdom` environment.
- Test files live under `frontend/tests/`.
- The test config aliases `react-router-dom` to a local mock implementation for component tests.
- `frontend/tests/setup.js` provides shared test setup, including an `EventSource` mock.

## Implementation Notes

- The Vite config aliases `react-router-dom` to `src/lib/react-router-dom/index.js` for app code.
- The Vitest config uses a separate alias for `react-router-dom` in tests so routing behavior can be controlled deterministically.
- API calls are made through Axios with `withCredentials: true`, so backend cookie and CORS configuration must match the frontend origin.
