# PaySplit — Repository and Implementation Structure

**Document:** `implementation-structure.md`  
**Project:** PaySplit  
**Version:** 1.0  
**Status:** Proposed  
**Development Window:** 6 Days

---

## 1. Purpose

This document defines the proposed repository layout and implementation boundaries for PaySplit.

The objective is to organize the project so that:

- Financial logic remains independent of HTTP handlers and external providers.
- Database operations are clearly separated from business rules.
- The frontend communicates with the backend through a defined API.
- The simulated financial provider can be replaced independently.
- Tests can target individual components and complete workflows.
- The structure remains manageable within six days.

The application will use a modular monolith rather than distributed microservices.

This means the backend runs as one application while maintaining clear internal component boundaries.

## 2. Repository Structure

```text
paysplit/
├── README.md
├── .gitignore
├── .env.example
├── docker-compose.yml
│
├── docs/
│   ├── srs.md
│   ├── workflow-design.md
│   ├── algorithms.md
│   ├── architecture.md
│   ├── database-schema.md
│   ├── api-design.md
│   ├── security-design.md
│   ├── testing-strategy.md
│   ├── deployment-design.md
│   ├── implementation-roadmap.md
│   ├── technology-decisions.md
│   └── implementation-structure.md
│
├── backend/
│   ├── go.mod
│   ├── go.sum
│   │
│   ├── cmd/
│   │   └── api/
│   │       └── main.go
│   │
│   ├── internal/
│   │   ├── config/
│   │   ├── domain/
│   │   ├── allocation/
│   │   ├── distribution/
│   │   ├── transfers/
│   │   ├── provider/
│   │   │   └── simulated/
│   │   ├── accounts/
│   │   ├── destinations/
│   │   ├── rules/
│   │   ├── auth/
│   │   ├── notifications/
│   │   ├── recovery/
│   │   ├── audit/
│   │   ├── repository/
│   │   └── http/
│   │       ├── handlers/
│   │       ├── middleware/
│   │       └── routes.go
│   │
│   ├── migrations/
│   ├── tests/
│   │   ├── integration/
│   │   └── e2e/
│   │
│   └── scripts/
│
├── frontend/
│   ├── package.json
│   ├── package-lock.json
│   ├── index.html
│   ├── vite.config.ts
│   │
│   └── src/
│       ├── main.tsx
│       ├── App.tsx
│       ├── api/
│       ├── components/
│       ├── pages/
│       ├── layouts/
│       ├── hooks/
│       ├── context/
│       ├── types/
│       ├── utils/
│       └── styles/
│
└── deployment/
    ├── Dockerfile.backend
    ├── Dockerfile.frontend
    └── deployment-notes.md
```

This is the target structure. Some folders should only be created when their functionality is actually needed.

## 3. Backend Structure

### 3.1 `cmd/api/`

**Responsibility:** Application entry point.

Contains:

- Loading configuration
- Initializing database connection
- Initializing repositories and services
- Registering routes
- Starting the HTTP server
- Managing graceful shutdown

It should contain application startup logic, not financial business rules.

### 3.2 `internal/config/`

**Responsibility:** Application configuration.

Handles:

- Environment variables
- Database configuration
- Authentication configuration
- Provider mode
- Notification configuration
- Port and runtime settings

Configuration must be validated during startup.

### 3.3 `internal/domain/`

**Responsibility:** Core business entities and financial types.

Contains models such as:

- User
- Account
- Destination
- AllocationRule
- SalaryEvent
- DistributionCycle
- AllocationResult
- Transfer
- TransferAttempt
- Notification

It should also contain domain-level status types and shared financial invariants.

Money should be represented as integer kobo.

### 3.4 `internal/allocation/`

**Responsibility:** Calculate how salary is distributed.

Handles:

- Fixed allocations
- Percentage allocations
- Priority ordering
- Partial funding
- Remaining balance
- Shortfall calculation
- Allocation status

This package should not depend on HTTP handlers, PostgreSQL, or a financial provider.

It should be easy to test with ordinary input and output values.

### 3.5 `internal/distribution/`

**Responsibility:** Coordinate a complete salary distribution cycle.

Handles:

1. Salary event validation
2. Duplicate event detection
3. Cycle creation
4. Rule snapshotting
5. Allocation calculation
6. Allocation persistence
7. Transfer instruction creation
8. Transfer execution coordination
9. Final financial status
10. Distribution summary generation

This package coordinates the workflow but should delegate allocation calculations and transfer execution to their respective components.

### 3.6 `internal/transfers/`

**Responsibility:** Manage transfer execution and lifecycle.

Handles:

- Transfer instruction processing
- Transfer attempt creation
- Provider calls
- Transfer status updates
- Failure classification
- Retry decisions
- Idempotency
- Uncertain outcomes
- Reconciliation

This package must prevent successful transfers from being repeated during retries.

### 3.7 `internal/provider/`

**Responsibility:** Define the financial provider contract.

The provider interface should support the operations needed by the transfer service, including transfer execution and status lookup.

The simulated provider will implement this interface.

The core application must not depend directly on provider-specific implementation details.

### 3.8 `internal/provider/simulated/`

**Responsibility:** Simulate external financial execution.

Handles:

- Successful transfers
- Definite failures
- Temporary failures
- Duplicate request behaviour
- Idempotency keys
- Transfer status lookup
- Failure injection

The simulated provider must maintain enough state to test uncertain outcomes and duplicate execution safely.

### 3.9 `internal/accounts/`

**Responsibility:** Account management.

Handles:

- Account creation
- Account ownership
- Balance retrieval
- Account status
- Account-related validation

The balance must be derived from a consistent financial record model rather than arbitrary frontend values.

### 3.10 `internal/destinations/`

**Responsibility:** Transfer destination management.

Handles:

- Destination creation
- Destination validation
- Destination retrieval
- Destination updates
- Destination deactivation
- User ownership checks

### 3.11 `internal/rules/`

**Responsibility:** Allocation rule management.

Handles:

- Rule creation
- Rule validation
- Rule updates
- Priority configuration
- Rule activation and deactivation
- Rule retrieval

Rules used by an active cycle should be snapshotted so later edits cannot silently change the cycle's original allocation plan.

### 3.12 `internal/auth/`

**Responsibility:** Authentication and identity.

Handles:

- Registration
- Login
- Password hashing
- Session or token creation
- Authentication validation
- Logout or invalidation

Authorization checks must also ensure that financial resources belong to the authenticated user.

### 3.13 `internal/notifications/`

**Responsibility:** Generate and deliver distribution summaries.

Handles:

- Summary generation
- Email adapter
- WhatsApp adapter
- Notification persistence
- Delivery status
- Notification retries

Notification processing must remain independent of financial execution.

### 3.14 `internal/recovery/`

**Responsibility:** Resume safe processing after failures or restarts.

Handles:

- Pending transfer discovery
- Retry-pending work
- Uncertain transfer reconciliation
- Pending notification discovery
- Recovery worker coordination

Recovery must rely on durable database state rather than in-memory application state.

### 3.15 `internal/audit/`

**Responsibility:** Record important system actions.

Examples include:

- Allocation rule changes
- Destination changes
- Salary event processing
- Distribution finalization
- Transfer retry requests
- Administrative or security-sensitive actions

Audit records should not be treated as a substitute for the financial transaction records themselves.

### 3.16 `internal/repository/`

**Responsibility:** Database persistence.

Contains interfaces and PostgreSQL implementations for data access.

Repositories should handle:

- Database queries
- Persistence
- Transactions where required
- Record retrieval
- Constraint-related errors

Business decisions should remain in the appropriate service or domain component.

### 3.17 `internal/http/`

**Responsibility:** Expose backend functionality through the API.

Contains:

- HTTP handlers
- Route definitions
- Authentication middleware
- Request validation
- Response formatting
- Error mapping

Handlers should receive requests, validate transport-level input, invoke application services, and return responses.

They should not independently calculate allocations or perform financial execution.

## 4. Frontend Structure

### 4.1 `src/api/`

Contains backend API client functions.

Examples:

- Authentication API
- Account API
- Destination API
- Rule API
- Distribution API
- Transfer API
- Notification API

### 4.2 `src/components/`

Contains reusable interface components.

Examples:

- Buttons
- Form inputs
- Cards
- Tables
- Status badges
- Loading indicators
- Error messages
- Confirmation dialogs

### 4.3 `src/pages/`

Contains user-facing pages.

Examples:

- Login
- Registration
- Dashboard
- Destinations
- Allocation Rules
- Salary Simulation
- Distribution Details
- Transfer History
- Notifications

### 4.4 `src/layouts/`

Contains shared page structures such as the authenticated dashboard layout.

### 4.5 `src/hooks/`

Contains reusable React hooks for API interaction, authentication state, and application behaviour.

### 4.6 `src/context/`

Contains shared application state where needed.

Avoid creating a complex global state architecture for the initial MVP.

### 4.7 `src/types/`

Contains TypeScript types for API requests, responses, and frontend domain objects.

### 4.8 `src/utils/`

Contains small frontend utilities such as:

- Currency display formatting
- Date formatting
- Input formatting
- API error presentation

Frontend utilities must not become an alternative source of authoritative financial calculations.

## 5. Component Communication

The system should follow this general flow:

```text
Frontend
   |
   v
HTTP Handler
   |
   v
Application Service
   |
   +------> Domain / Allocation Engine
   |
   +------> Repository
   |
   +------> Transfer Service
                |
                v
          Provider Interface
                |
                v
        Simulated Provider
```

The frontend communicates with the backend through HTTP.

The backend services coordinate business operations.

Repositories handle persistence.

The provider adapter handles simulated external financial execution.

## 6. Dependency Rules

The implementation should follow these dependency rules:

1. Domain types should not depend on HTTP or database implementations.
2. Allocation logic should not depend on the financial provider.
3. HTTP handlers should not contain financial business logic.
4. Transfer services should depend on a provider interface.
5. Provider implementations should not control allocation priorities.
6. Notifications should not execute financial transfers.
7. Recovery should operate on durable records.
8. Repository implementations should not decide business priorities.
9. Frontend calculations must not override backend allocation results.
10. Application startup should assemble components rather than implement their behaviour.

These rules will help keep the application testable and maintainable.

## 7. Implementation Order

The repository should be built progressively.

### First
- Initialize backend
- Initialize frontend
- Configure PostgreSQL
- Create domain types
- Establish migrations

### Second
- Implement allocation engine
- Implement allocation tests
- Implement repositories
- Implement account, destination, and rule services

### Third
- Implement salary event processing
- Implement distribution coordinator
- Implement simulated provider
- Implement transfer service

### Fourth
- Implement authentication
- Implement API handlers
- Connect frontend to backend

### Fifth
- Implement recovery
- Implement notifications
- Complete integration and end-to-end tests

### Sixth
- Deploy
- Verify the complete workflow
- Fix critical defects
- Prepare demonstration

## 8. Structure Control

The repository structure is a guide, not a requirement to create every package in advance.

Within six days:

- Avoid unnecessary abstractions.
- Avoid splitting the application into microservices.
- Avoid creating empty packages for hypothetical future functionality.
- Keep each responsibility clear.
- Introduce new boundaries when the actual implementation needs them.

The priority is a working, testable financial workflow with clean enough boundaries to evolve.

---

**End of Document**
