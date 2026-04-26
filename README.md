# Famleys Toys E-Commerce

Starter full-stack e-commerce app for a toy brand called Famleys.

## Stack

- Backend: Go with `net/http`
- Frontend: React + TypeScript + Vite

## Features

- Home page with hero and featured toys
- Product list view with category filtering and search
- Cart view with running subtotal
- Order placement flow
- Runtime feature flag consumption from the shared flag platform

## Runtime Flag Integration

`famleys-ecom` is a consuming app only. It does not define or mutate flags locally.

At runtime, the backend loads flags from the feature flag platform using:

- `GET /apps/famleys-ecom/environments/{env}/flags`

The Famleys backend is the single integration point for runtime flag loading:

- [backend/config.go](/Users/ashwinidwivedi/CS/Projects/famleys-ecom/backend/config.go)
- [backend/featureflags.go](/Users/ashwinidwivedi/CS/Projects/famleys-ecom/backend/featureflags.go)

The frontend never talks to the flag platform directly. It reads effective flags from:

- `GET /api/features`

### Safety Model

- If the flag service is down, Famleys keeps running.
- If a flag is missing from the response, it is treated as disabled.
- If a fetch fails, flag checks safely fall back to `false`.
- The backend logs fetch failures and keeps serving with cached or disabled values.

## Required Env Vars

### Backend

- `ADDR`
  Default: `:8081`
- `FEATURE_FLAG_SERVICE_URL`
  Example: `http://localhost:8080`
- `FEATURE_FLAG_ENV`
  Allowed values: `prod`, `staging`
- `FEATURE_FLAG_APP_ID`
  Default: `famleys-ecom`
- `FEATURE_FLAG_TIMEOUT`
  Default: `1500ms`
- `FEATURE_FLAG_CACHE_TTL`
  Default: `15s`

### Frontend

- `VITE_API_URL`
  Example: `http://localhost:8081/api`

## Run locally

### 1. Start the feature-flag backend

```bash
cd "/Users/ashwinidwivedi/CS/Projects/Resume Projects/feature-flag-app/feature-flag-service"
go run ./cmd/server/main.go
```

### 2. Start Famleys backend

```bash
cd backend
ADDR=:8081 FEATURE_FLAG_SERVICE_URL=http://localhost:8080 FEATURE_FLAG_ENV=staging go run .
```

### 3. Start Famleys frontend

```bash
cd frontend
npm install
VITE_API_URL=http://localhost:8081/api npm run dev
```

## Consumed Flag Keys

Current Famleys checks these flag keys:

- `home_page`
- `catalog`
- `search`
- `cart`
- `checkout`
- `featured_toys`

## Where Flags Are Consumed

Current real usage points:

- [backend/main.go](/Users/ashwinidwivedi/CS/Projects/famleys-ecom/backend/main.go)
  Home page availability and featured section
- [backend/main.go](/Users/ashwinidwivedi/CS/Projects/famleys-ecom/backend/main.go)
  Catalog and search API enforcement
- [backend/main.go](/Users/ashwinidwivedi/CS/Projects/famleys-ecom/backend/main.go)
  Cart and checkout API enforcement
- [frontend/src/App.tsx](/Users/ashwinidwivedi/CS/Projects/famleys-ecom/frontend/src/App.tsx)
  UI gating for navigation, search, cart actions, and checkout

## How To Add A New Flag Check

1. Add the flag key constant in [backend/featureflags.go](/Users/ashwinidwivedi/CS/Projects/famleys-ecom/backend/featureflags.go).
2. Add it to `consumedFeatureKeys` so missing values normalize to `false`.
3. Use `s.flags.IsEnabled(ctx, "your_flag")` or `snapshot.IsEnabled("your_flag")` in the backend.
4. If the frontend also needs it, extend the `FeatureFlags` type in [frontend/src/types.ts](/Users/ashwinidwivedi/CS/Projects/famleys-ecom/frontend/src/types.ts) and use `/api/features` in [frontend/src/App.tsx](/Users/ashwinidwivedi/CS/Projects/famleys-ecom/frontend/src/App.tsx).

## Tests

Run backend tests:

```bash
cd backend
GOCACHE=/tmp/famleys-go-cache go test ./...
```

The feature flag integration tests cover:

- successful fetch and lookup
- missing flag returns `false`
- backend failure falls back safely

## API endpoints

- `GET /api/features`
- `GET /api/home`
- `GET /api/products?category=Pretend+Play&search=market`
- `GET /api/cart`
- `POST /api/cart/items`
- `POST /api/orders`
