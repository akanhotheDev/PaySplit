# PaySplit — Technology Stack and Technical Decisions

**Document:** `technology-decisions.md`  
**Project:** PaySplit  
**Version:** 1.0  
**Status:** Proposed — Stack to Be Locked Before Implementation  
**Development Window:** 6 Days

---

## 1. Purpose

This document defines the proposed technologies, libraries, development tools, and external services for PaySplit.

The objective is to choose a stack that:

- Supports reliable financial calculations and transaction handling.
- Can be developed within six days.
- Is suitable for a full-stack application.
- Supports testing and failure simulation.
- Can be deployed using free-tier infrastructure.
- Avoids unnecessary complexity.
- Allows future replacement of simulated financial services with real provider integrations.

Technology choices should support the architecture and requirements rather than dictate the product design.

## 2. Proposed Technology Stack

| Layer | Technology | Purpose |
|---|---|---|
| Frontend | React | User interface |
| Frontend Language | TypeScript | Type safety |
| Frontend Build Tool | Vite | Development server and production builds |
| Styling | CSS | Responsive interface styling |
| Backend | Go | API and financial workflow |
| API | REST with JSON | Frontend/backend communication |
| Database | PostgreSQL | Durable financial and application records |
| Database Access | `pgx` | PostgreSQL connectivity in Go |
| Database Migrations | Versioned SQL migrations | Controlled schema evolution |
| Authentication | Backend-managed sessions or JWT | User authentication |
| Financial Provider | Simulated provider | Safe transfer execution for the MVP |
| Testing | Go testing, API integration tests, frontend testing | Correctness and regression |
| Version Control | Git and GitHub | Source management |
| Containers | Docker and Docker Compose | Reproducible local environment |
| Frontend Hosting | Render Static Site or equivalent | Free-tier frontend deployment |
| Backend Hosting | Render Web Service | Backend deployment |
| Database Hosting | PostgreSQL managed service | Persistent online database |
| CI/CD | GitHub Actions | Automated validation and build |

This is the proposed stack, not a claim that every technology has already been selected or configured.

## 3. Frontend

### 3.1 React

React will be used to build the user interface.

The frontend will provide:

- Registration and login
- Dashboard
- Account balance display
- Destination management
- Allocation rule management
- Salary simulation
- Distribution summary
- Transfer history
- Notification status

The frontend will remain separate from the financial execution logic.

All allocation calculations and transfer decisions must be performed by the backend.

### 3.2 TypeScript

TypeScript will be used to reduce errors when handling API responses and application state.

It will provide types for:

- User
- Account
- Destination
- Allocation rule
- Salary event
- Distribution cycle
- Allocation result
- Transfer
- Notification

Financial amounts should be represented as integer kobo in API contracts.

The frontend must not independently recalculate financial outcomes and treat those calculations as authoritative.

### 3.3 Vite

Vite will be used to scaffold and build the React application.

It provides a straightforward development and production build workflow.

The official guide supports a React TypeScript starter template.

### 3.4 Styling

Use ordinary CSS initially.

A component styling framework can be introduced only if it improves delivery speed without creating unnecessary setup or learning overhead.

The MVP should prioritize:

- Clear financial information
- Responsive layouts
- Accessible forms
- Loading states
- Error messages
- Transaction status visibility

## 4. Backend

### 4.1 Go

Go will be used for the backend.

It is suitable for:

- HTTP APIs
- Financial domain logic
- Database access
- Background processing
- Transaction orchestration
- Provider integration
- Testing

The backend will be organized into clear modules rather than one large application file.

### 4.2 HTTP API

The backend will expose a REST API using JSON.

The API will handle:

- Authentication
- Account operations
- Destination management
- Allocation rules
- Salary events
- Distribution processing
- Transfer history
- Notification history

Financial operations must be validated and authorized on the backend.

### 4.3 Database Access

Use `pgx` for PostgreSQL connectivity.

Database operations should be performed through repository or data-access components rather than scattering SQL throughout business logic.

Financially significant operations should use explicit database transactions where required.

## 5. Database

### PostgreSQL

PostgreSQL will store durable application and financial records.

It will hold:

- Users
- Accounts
- Destinations
- Allocation rules
- Salary events
- Distribution cycles
- Rule snapshots
- Allocation results
- Transfers
- Transfer attempts
- Ledger entries
- Notifications
- Audit events

All monetary values will use integer kobo.

The database must enforce important uniqueness and relationship constraints, including duplicate salary event prevention and transfer idempotency.

Database migrations will be version-controlled.

## 6. Authentication

Authentication will be implemented through the backend.

The initial implementation must support:

- User registration
- Secure password storage
- Login
- Authenticated API access
- Logout or session invalidation
- User ownership checks

The exact authentication mechanism must be selected before implementation.

For a browser-based application, secure server-managed sessions using HTTP-only cookies are a strong option. If JWT is selected, token storage, expiry, revocation, and browser security must be considered explicitly.

The frontend must not be trusted to enforce financial access permissions.

## 7. Financial Provider

### Simulated Provider

The MVP will use a simulated financial provider.

The simulated provider should behave like an external financial system rather than simply changing a balance directly inside the allocation engine.

It should support:

- Transfer requests
- Successful transfers
- Definite failures
- Temporary failures
- Duplicate request handling
- Idempotency keys
- Transfer status lookup
- Uncertain outcomes
- Failure injection

This will allow realistic testing of financial execution and recovery.

### Provider Adapter

The backend will expose a provider adapter interface.

The core transfer service will depend on the interface rather than directly on the simulated provider implementation.

This allows the provider implementation to be replaced later without rewriting the allocation engine.

**Real-money execution is outside the initial MVP scope.** A production financial integration would require appropriate provider access, compliance, security, and operational controls.

## 8. Testing Technologies

### Backend

Use Go's built-in testing tools.

Testing should include:

- Unit tests
- HTTP handler tests
- Database integration tests
- Simulated provider tests
- Failure injection
- Recovery tests
- End-to-end workflow tests

### Frontend

Use a React-compatible testing framework for component and user interaction tests.

The final frontend test framework should be chosen during project initialization to avoid spending time comparing unnecessary alternatives.

### Test Environment

Tests must use:

- Synthetic users
- Simulated balances
- Test database records
- Simulated financial provider
- Test notification adapters

No automated test should move real money.

## 9. Local Development

The proposed local environment will use:

- Go backend
- React frontend
- PostgreSQL
- Simulated provider
- Docker Compose where useful

The application should be runnable locally without requiring real bank integration or paid notification services.

Local development should support:

- Database initialization
- Migration execution
- Backend startup
- Frontend startup
- Automated test execution
- Simulated salary distribution
- Failure injection

## 10. Deployment Technologies

### Frontend

A free static hosting platform will host the built frontend.

### Backend

A free-tier web service will host the Go API.

### Database

A managed PostgreSQL service will provide persistent database storage.

### Proposed Platform: Render

Render is a possible single-platform option for the demonstration because it offers free static sites, web services, and PostgreSQL resources. However, its free PostgreSQL database currently has a 30-day lifetime, a 1 GB limit, and no backups. Free web services also sleep after inactivity and can take about a minute to wake. These limitations must be considered before relying on it for the demo.

The deployment choice should be confirmed early, not postponed until the final day.

## 11. External Integrations

### Email

Email notifications will use an adapter interface.

During development, notifications can be recorded or sent through a test adapter.

A real email integration may be configured later if the selected provider offers a suitable free tier.

### WhatsApp

WhatsApp notification integration will be designed behind an adapter interface.

The initial implementation may use a sandbox or simulated delivery.

A real WhatsApp integration should not be assumed to be free or immediately available. Provider onboarding, API access, and messaging charges may apply.

Both notification channels must remain independent of financial execution.

## 12. Development Tools

| Tool | Purpose |
|---|---|
| VS Code or another editor | Development |
| Git | Version control |
| GitHub | Repository and CI/CD |
| Go toolchain | Backend development |
| Node.js and npm | Frontend development |
| PostgreSQL | Database |
| Docker | Local environment |
| Docker Compose | Multi-service startup |
| Postman, Bruno, or curl | API testing |
| Browser developer tools | Frontend debugging |

The final tool selection should favor tools already installed and familiar rather than introduce new tooling without a clear benefit.

## 13. Technical Decision Principles

Technology decisions will follow these principles:

1. Prefer simple, well-supported tools.
2. Avoid unnecessary infrastructure.
3. Keep financial logic independent of external providers.
4. Use durable persistence for financial operations.
5. Use exact monetary representation.
6. Automate repeatable tests.
7. Avoid paid services where a free alternative is adequate.
8. Do not introduce distributed architecture for a single-project MVP.
9. Do not compromise transaction safety to meet the deadline.
10. Document known limitations rather than pretending the prototype is production-ready.

## 14. Decisions to Lock Before Coding

The following decisions must be confirmed before implementation begins:

- React with TypeScript and Vite
- Go backend
- PostgreSQL database
- `pgx` database access
- REST API
- Authentication mechanism
- Migration tool
- Frontend testing framework
- Simulated provider contract
- Ledger and balance model
- Transfer execution strategy
- Recovery worker structure
- Frontend hosting platform
- Backend hosting platform
- Database hosting platform
- Email and WhatsApp simulation or integration approach

Once these are locked, avoid changing the stack unless a serious technical issue emerges.

---

**End of Document**
