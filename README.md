# PaySplit

PaySplit is a fintech application designed to help users automatically distribute their incoming salary across multiple financial destinations, including personal savings and transfers to other people, according to allocation rules they define.

The project combines a Go backend, a React frontend and a PostgreSQL database to manage user accounts, financial destinations, allocation rules and financial records.

## Project Status

PaySplit is an active MVP under development.

The core backend, database layer, authentication, allocation logic and frontend interface have been implemented. Backend tests, database integration tests, frontend production build and lint checks currently pass.

Some frontend and backend integrations, external payment workflows and production deployment requirements still need further work.

## Features Implemented

### Authentication and User Management
- User registration and login
- JWT-based authentication
- Protected API endpoints
- User profile retrieval and updates
- Role-based access for administrative endpoints

### Financial Destinations
- Create and manage financial destinations
- Support savings and bank-transfer destination types
- Store destination information against individual users

### Allocation Rules
- Create and manage salary allocation rules
- Support fixed-amount and percentage-based allocations
- Validate allocation inputs
- Calculate allocation results using the backend allocation engine

### Financial Records
- Store salary receipt records
- Record split runs and allocation outcomes
- Track transfers and ledger entries
- Support idempotent financial record operations
- Retrieve financial history

### Administration
- Administrative overview endpoint
- User listing for authorized administrators
- Role-based authorization

### Payment Integration
- Paystack client integration
- Paystack webhook handling
- Payment event processing infrastructure

## Technology Stack

### Backend
- Go
- PostgreSQL
- pgx
- JWT authentication
- REST API

### Frontend
- React
- TypeScript
- Vite
- CSS

### Development and Testing
- Docker Compose
- PostgreSQL Docker container
- Go testing framework
- ESLint
- TypeScript compiler

## Project Structure

```text
PaySplit/
├── backend/
│   ├── cmd/
│   │   ├── api/          # API server and handlers
│   │   ├── dbcheck/      # Database connection check
│   │   └── migrate/      # Database migration command
│   ├── internal/
│   │   ├── allocation/   # Allocation engine and validation
│   │   ├── auth/         # Authentication and middleware
│   │   ├── database/     # Database, migrations and repositories
│   │   └── paystack/     # Paystack integration
│   ├── go.mod
│   └── go.sum
├── deployment/
│   └── compose.dev.yaml  # Local PostgreSQL development setup
├── frontend/
│   ├── public/
│   ├── src/
│   │   ├── assets/
│   │   ├── services/     # Frontend API client
│   │   ├── App.tsx
│   │   └── App.css
│   ├── package.json
│   └── vite.config.ts
└── README.md
```

## Local Development Setup

### Requirements

- Go 1.27.4 or compatible project-supported version
- Node.js and npm
- Docker and Docker Compose
- PostgreSQL 17

### 1. Clone the Repository

```bash
git clone https://github.com/akanhotheDev/PaySplit.git
cd PaySplit
```

### 2. Configure Environment Variables

Create a root `.env` file containing the required local configuration:

```env
POSTGRES_DB=paysplit
POSTGRES_USER=paysplit_dev
POSTGRES_PASSWORD=your_local_database_password

DATABASE_URL=postgres://paysplit_dev:your_local_database_password@localhost:5432/paysplit?sslmode=disable

JWT_SECRET=your_long_random_secret
JWT_ISSUER=paysplit

PAYSTACK_SECRET_KEY=your_paystack_secret_key
PAYSTACK_WEBHOOK_SECRET=your_paystack_webhook_secret
```

Use your own credentials and secrets. Do not commit `.env` or production secrets to GitHub.

### 3. Start PostgreSQL

```bash
docker compose --env-file .env -f deployment/compose.dev.yaml up -d
```

### 4. Apply Database Migrations

```bash
cd backend
go run ./cmd/migrate
```

### 5. Start the Backend API

```bash
go run ./cmd/api
```

The API listens on port `8080`.

Health check:

```text
GET http://localhost:8080/healthz
```

### 6. Start the Frontend

In another terminal:

```bash
cd frontend
npm install
npm run dev
```

The Vite development server proxies `/api` requests to the local backend at `http://localhost:8080`.

## Running Tests

### Backend Tests

```bash
cd backend
go test ./...
```

Database integration tests require a configured `DATABASE_URL` and an appropriately migrated database.

For safety, run integration tests against a separate test database rather than a database containing personal or production records.

### Frontend Build

```bash
cd frontend
npm run build
```

### Frontend Lint

```bash
cd frontend
npm run lint
```

## Current Challenges and Limitations

- Some frontend data flows and backend API integrations still require completion and verification.
- The dashboard API integration needs further attention.
- External payment processing and webhook behaviour require further end-to-end verification.
- Production deployment requires secure environment configuration, hosted PostgreSQL, CORS configuration and deployment-specific testing.
- The project has not yet been fully validated for production financial use.

## Future Improvements

- Complete remaining frontend and backend integrations
- Improve end-to-end testing of financial workflows
- Complete payment-provider verification and reconciliation
- Deploy the frontend, API and database to hosted services
- Improve monitoring, error handling and production security
- Continue refining the user experience and financial reporting

## Disclaimer

PaySplit is an MVP development project and is not yet intended for handling real production funds. Financial operations, payment integrations and deployment security require additional validation before production use.