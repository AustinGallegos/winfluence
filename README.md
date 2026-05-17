# WinFluence

This repository contains the WinFluence application stack: a React frontend and a Go backend for sports betting, account flows, notifications, and Stripe-based credit purchases. The root README is an entrypoint for internal developers working in the repo and links to the service-specific documentation that owns the detailed setup and configuration.

## Repo Layout

- `frontend/`: React 19 + Vite application for the user-facing betting, account, leaderboard, notification, and credits experience.
- `backend/`: Go + Gin API for authentication, betting, event data, notifications, payments, admin workflows, and PostgreSQL access.
- `buildspec-frontend.yml`: Builds the frontend and deploys `frontend/dist/` to S3, then invalidates CloudFront.
- `buildspec-backend.yml`: Builds the backend Docker image and pushes it to ECR.
- `buildspec-migrations-client.yml`: Builds and pushes the backend migrations client image to ECR.
- `buildspec-postgres-base.yml`: Pulls and republishes the Postgres base image to ECR.

## Quick Start

This app is typically run locally with:

- PostgreSQL available for the backend.
- The backend running on `http://localhost:8080`.
- The frontend running on `http://localhost:5173`.

Recommended startup order:

1. Start PostgreSQL and make sure the backend database environment variables are set.
2. Start the backend from `backend/`.
3. Start the frontend from `frontend/`.

The backend defaults align with local development:

- The API listens on port `8080`.
- If `CORS_ALLOWED_ORIGINS` is unset, the backend allows `http://localhost:5173`.
- The frontend expects the backend API at `http://localhost:8080` unless `VITE_API_BASE_URL` is overridden.

## Where To Go Next

- Backend setup, environment variables, routes, and deployment notes: [backend/README.md](backend/README.md)
- Frontend setup, scripts, routes, and testing notes: [frontend/README.md](frontend/README.md)

Use those READMEs as the source of truth for service-specific configuration and workflows.

## Deployment Overview

This repository includes top-level AWS CodeBuild specs for the main deployment paths:

- Frontend: build the Vite app, sync the output to S3, and invalidate CloudFront.
- Backend: build the API container image and push it to ECR.
- Migrations client: build and publish the migrations image used for database migration workflows.
- Postgres base: mirror the `postgres:16-alpine` image into ECR for deployment use.

For exact runtime configuration, environment variables, and service behavior, use the frontend and backend READMEs rather than expanding this root document.
