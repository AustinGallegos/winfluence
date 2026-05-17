# Backend

This service is a Go/Gin API for authentication, betting, event data, notifications, payments, and admin workflows. It listens on port `8080`, loads environment variables from `backend/.env`, and uses PostgreSQL for application data plus realtime notifications.

## Local Development

From the `backend/` directory:

```bash
cp .env.example .env
go run .
```

Current runtime behavior:

- The server listens on `http://localhost:8080`.
- `backend/.env` is loaded automatically by the backend config.
- Start from `backend/.env.example` and keep your real `backend/.env` local only.
- If `CORS_ALLOWED_ORIGINS` is unset, the backend defaults to `http://localhost:5173`.
- `BASE_URL` defaults to `http://localhost:8080`.
- `SECURE_COOKIES` defaults to `true` only when `BASE_URL` starts with `https://`; otherwise it defaults to `false`.

## Environment Variables

### Database

The backend requires PostgreSQL connection settings through environment variables:

Copy `backend/.env.example` to `backend/.env` for local development, then fill in your local secrets and deployment-specific values.

| Variable | Required | Default | Purpose |
| --- | --- | --- | --- |
| `DB_USER` | Yes | None | PostgreSQL user name. |
| `DB_PASSWORD` | Yes | None | PostgreSQL password. |
| `DB_HOST` | Yes | None | PostgreSQL host name. |
| `DB_PORT` | Yes | None | PostgreSQL port. |
| `DB_NAME` | Yes | None | PostgreSQL database name. |
| `DB_SSLMODE` | No | `require` | Postgres SSL mode added to the DSN. Use `disable` for most local setups. |
| `DB_SSLROOTCERT` | No | Unset | Optional CA bundle path added as `sslrootcert` in the DSN. |

The backend currently adds only `sslmode` and optional `sslrootcert` to the Postgres DSN. It does not currently read or append client certificate or client key settings.

For local development without TLS, set:

```bash
DB_SSLMODE=disable
```

### App Runtime

| Variable | Required | Default | Purpose |
| --- | --- | --- | --- |
| `BASE_URL` | No | `http://localhost:8080` | Backend origin used in email verification links and other absolute backend URLs. |
| `GIN_MODE` | No | Unset | Set to `release` to run Gin in release mode. |

### CORS And Cookies

| Variable | Required | Default | Purpose |
| --- | --- | --- | --- |
| `CORS_ALLOWED_ORIGINS` | No | `http://localhost:5173` | Comma-separated allowed frontend origins. `*` is ignored by the current parser. |
| `CORS_ALLOWED_HEADERS` | No | `Content-Type, X-CSRF-Token` | Comma-separated allowed request headers for CORS. `*` is ignored by the current parser. |
| `SECURE_COOKIES` | No | Derived from `BASE_URL` | Forces secure cookie behavior when set to a truthy or falsy value. |
| `DOMAIN` | No | Unset | Optional cookie domain override. |

### Email

The backend sends signup verification and password reset email through SMTP.

| Variable | Required | Default | Purpose |
| --- | --- | --- | --- |
| `SMTP_ADDR` | No | `localhost:1025` | SMTP relay address. |
| `SMTP_USER` | No | Unset | SMTP username when the relay requires authentication. |
| `SMTP_PASS` | No | Unset | SMTP password when the relay requires authentication. |
| `SMTP_FROM` | No | `no-reply@example.com` | Sender address used in outgoing email. |
| `EMAIL_LOGO_URL` | Yes | None | Public `https://` logo URL rendered in transactional email templates. |

`EMAIL_LOGO_URL` must be an externally reachable `https://` URL or startup will fail.

### Admin Automation

| Variable | Required | Default | Purpose |
| --- | --- | --- | --- |
| `ADMIN_AUTOMATION_TOKEN` | Yes for `/admin/automate/` | Unset | Bearer token required by the admin automation endpoint. |

If the automation endpoint is enabled without this token, requests fail with a server misconfiguration error.

### Stripe Payments

Stripe settings are required for credit purchases and Stripe webhook handling.

| Variable | Required | Default | Purpose |
| --- | --- | --- | --- |
| `STRIPE_SECRET_KEY` | Yes for Stripe flows | Unset | Stripe API secret used to create checkout sessions and fetch completed session details. |
| `STRIPE_WEBHOOK_SECRET` | Yes for Stripe flows | Unset | Webhook signing secret used to validate incoming Stripe webhook payloads. |
| `STRIPE_PRICE1K_ID` | Yes for Stripe flows | Unset | Stripe price ID mapped to `1000` credits. |
| `STRIPE_PRICE3K_ID` | Yes for Stripe flows | Unset | Stripe price ID mapped to `3000` credits. |
| `STRIPE_PRICE10K_ID` | Yes for Stripe flows | Unset | Stripe price ID mapped to `10000` credits. |
| `STRIPE_PRICE25K_ID` | Yes for Stripe flows | Unset | Stripe price ID mapped to `25000` credits. |
| `STRIPE_PRICE100K_ID` | Yes for Stripe flows | Unset | Stripe price ID mapped to `100000` credits. |
| `STRIPE_PRICE1M_ID` | Yes for Stripe flows | Unset | Stripe price ID mapped to `1000000` credits. |

If a requested credit amount does not map to a configured Stripe price ID, checkout session creation fails with `400 Bad Request`.

## Feature Overview

### Auth And Account

- Signup, email verification, login, logout, and session status.
- Forgot-password and reset-password flows.
- Profile lookup plus username and password changes.

### Betting And Events

- Bet placement and reward claiming.
- Pool, my bets, notifications, and ledger views.
- Upcoming, active, and previous event listings.
- Active and previous bet-event summaries.
- Leaderboards for balances, total wins, sport earnings, and sport wins.

### Payments And Admin

- Stripe checkout session creation and Stripe webhook handling for credit purchases.
- Admin panel access, manual event creation, odds updates, and payout actions.
- Token-protected admin automation endpoint for automated event creation workflows.

## Public Route Groups

This README is not a full API reference, but the backend currently exposes routes for:

- Health: `/health`
- Auth and account: `/signup`, `/login`, `/logout`, `/verify`, `/session`, `/profile`, `/change-password`, `/change-username`, `/forgot-password`, `/reset-password`
- Betting and user activity: `/bet`, `/reward`, `/pool`, `/mybets`, `/ledger`, `/notifications`, `/notifications/:id/dismiss`
- Event and leaderboard data: `/upcoming-events`, `/active-events`, `/previous-events`, `/active-bet-events`, `/previous-bet-events`, `/top-balances`, `/top-wins`, `/top-sport-earners`, `/top-sport-wins`
- Payments and admin: `/create-checkout-session`, `/webhook`, `/admin`, `/admin/event`, `/admin/event/odds`, `/admin/payout`, `/admin/automate/`

Some routes require a valid session cookie, CSRF token protection, or admin authorization.

## Deployment Notes

### ECS Fargate Sizing

The compiled Go binary serves HTTP traffic on port `8080` using Gin and maintains a Postgres connection pool plus a realtime notifier connection. In practice the API's steady-state resource footprint is modest, but it can spike during concurrent requests, JSON encoding, and notification processing.

Operational starting point:

- Start with **0.5 vCPU and 1 GB RAM** (`cpu=512`, `memory=1024`).
- Increase to **1 vCPU and 2 GB RAM** (`cpu=1024`, `memory=2048`) if you see sustained CPU pressure, heavy notification traffic, or large payload processing.
- Enable autoscaling on CPU, and optionally memory, so the service scales out before saturation.

Treat these values as initial deployment guidance, not guaranteed capacity limits. Re-check CloudWatch metrics after launch and tune for your traffic pattern and query load.
