# Running the Famleys E-Commerce App with Feature Flags (Production Mode)

## 1. Start the Backend (API Server)

Navigate to the backend directory and run:

```sh
cd backend
# Run all Go files (ensures feature flag logic is included)
go run .
```

Or build and run the binary:

```sh
cd backend
go build -o famleys-api .
./famleys-api
```

## 2. Set Production Environment Variables

Set these environment variables before running the backend:

```sh
export ADDR=":8081"
export FEATURE_FLAG_SERVICE_URL="<your-feature-flag-service-url>"
export FEATURE_FLAG_ENV="prod"
export FEATURE_FLAG_APP_ID="famleys-ecom"
export FEATURE_FLAG_TIMEOUT="1500ms"
export FEATURE_FLAG_CACHE_TTL="15s"
```

Replace `<your-feature-flag-service-url>` with your actual feature flag service endpoint.

## 3. Start the Frontend (Vite React App)

```sh
cd frontend
npm install
npm run build
npm run preview # or npm start if configured
```

## 4. Check Current Feature Flags from the Ecom App (CLI)

You can use `curl` to see what feature flags the backend is using:

```sh
curl http://localhost:8081/api/features | jq
```

- This will return the current feature flags as seen by the backend.
- Requires [jq](https://stedolan.github.io/jq/) for pretty-printing (optional).

## 5. Troubleshooting
- Ensure all environment variables are set before starting the backend.
- Use `go run .` instead of `go run main.go` to include all files.
- Check logs for any errors related to feature flag fetching.

The feature flags available in this e-commerce app are:

home_page
catalog
search
cart
checkout
featured_toys
---

**Author:**
Famleys E-Commerce Dev Team
