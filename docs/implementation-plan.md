# PaySplit — Six-Day Implementation Plan

**Document:** Implementation Plan  
**Version:** 1.0  
**Project:** PaySplit  
**Duration:** 6 Days  
**Initial Currency:** NGN  
**Financial Environment:** Simulated / Sandbox  
**Architecture:** Modular Monolith  

---

## 1. Purpose

This document converts the approved PaySplit design into an actionable implementation schedule.

The objective is to complete a working MVP within six days while preserving financial correctness, reliability, security, and testability.

The implementation must follow the agreed design documents:

- Software Requirements Specification
- System Workflow Design
- Core Algorithms and Pseudocode
- System Architecture Design
- Database Schema and Data Model
- API Design and Contract
- Security and Threat Model
- Testing and Quality Assurance Strategy
- Deployment and DevOps Design
- Technology Stack and Technical Decisions
- Repository and Implementation Structure
- Financial Ledger and Balance Consistency Design
- MVP Scope and Feature Freeze
- Design Decision Register

This plan assumes the MVP uses a simulated financial provider and does not move real money.

---

## 2. Implementation Principles

The following principles govern development.

### 2.1 Financial Correctness First

Financial calculations and state transitions must be correct before visual polish or advanced functionality.

### 2.2 Test as Features Are Built

Testing must happen throughout implementation.

A feature is not complete merely because its code has been written.

### 2.3 Durable Financial State

Salary events, allocation results, transfer instructions, and financial records must be persisted.

### 2.4 Idempotent Execution

Repeated requests, retries, and application restarts must not cause duplicate financial operations.

### 2.5 Simple Architecture

The MVP will use a modular monolith.

Microservices, distributed event systems, and unnecessary infrastructure are excluded.

### 2.6 Scope Discipline

Any feature that threatens the six-day deadline must be deferred unless it is necessary for financial correctness, security, or acceptance.

---

## 3. Day 1 — Project Foundation

### Objective

Establish the repository, development environment, backend, frontend, database, and foundational domain models.

### Tasks

#### Repository

- Create the PaySplit repository.
- Establish the agreed directory structure.
- Initialize Git.
- Add `.gitignore`.
- Add README.
- Establish development branch and commit conventions.

#### Backend

- Initialize the Go module.
- Create the application entry point.
- Establish configuration loading.
- Create the HTTP server.
- Add basic health endpoint.
- Establish error handling and logging.

#### Database

- Configure PostgreSQL.
- Establish database connection.
- Add migration tooling.
- Create initial migrations.
- Verify database persistence.

#### Frontend

- Initialize React.
- Configure TypeScript.
- Configure Vite.
- Establish the initial application layout.
- Configure API communication.

#### Domain Foundations

Create initial domain types for:

- User.
- Account.
- Destination.
- Allocation rule.
- Salary event.
- Distribution cycle.
- Allocation result.
- Transfer.
- Transfer attempt.

Establish monetary representation using integer kobo.

### Deliverables

- Working Go backend.
- Working React frontend.
- PostgreSQL connection.
- Migration setup.
- Basic health endpoint.
- Initial domain model.
- Reproducible local development environment.

### Test Gate

Day 1 is complete when:

- Backend starts successfully.
- Frontend starts successfully.
- Database connection succeeds.
- Initial migrations run successfully.
- Health endpoint returns a valid response.
- Monetary types do not use floating-point values.

---

## 4. Day 2 — User, Destination, and Allocation Rules

### Objective

Implement the user-facing configuration required to define salary distribution behavior.

### Tasks

#### Authentication

- Implement registration.
- Implement login.
- Implement password hashing.
- Establish authenticated API access.
- Add ownership checks.

#### Account

- Create the simulated salary account.
- Implement account balance retrieval.
- Establish account ownership.

#### Destinations

- Implement destination creation.
- Implement destination listing.
- Implement destination updates.
- Implement destination deactivation.

#### Allocation Rules

- Implement fixed allocation rules.
- Implement percentage allocation rules.
- Implement priority assignment.
- Implement rule activation and deactivation.
- Validate rule configuration.

#### Frontend

Build basic screens for:

- Registration.
- Login.
- Account overview.
- Destination management.
- Allocation rule management.

### Deliverables

- User authentication.
- Simulated salary account.
- Destination management.
- Allocation rule management.
- Basic configuration interface.

### Test Gate

Day 2 is complete when:

- Users can register and log in.
- Users can create destinations.
- Users can create fixed rules.
- Users can create percentage rules.
- Users can assign priorities.
- Users cannot access another user's resources.
- Invalid rules are rejected.

---

## 5. Day 3 — Allocation Engine and Salary Processing

### Objective

Implement the core PaySplit workflow that transforms an incoming salary into allocation instructions.

### Tasks

#### Allocation Engine

- Calculate fixed allocation requests.
- Calculate percentage allocation requests.
- Use full incoming salary as the percentage base.
- Apply deterministic priority ordering.
- Calculate funded amounts.
- Calculate partial allocations.
- Calculate shortfalls.
- Calculate remaining balance.

#### Salary Processing

- Implement salary event creation.
- Validate salary amounts.
- Implement duplicate salary event prevention.
- Create distribution cycles.
- Snapshot active allocation rules.
- Persist allocation results.

#### Distribution Orchestration

- Establish distribution state transitions.
- Persist transfer instructions.
- Separate allocation from transfer execution.
- Establish financial processing status.

#### Frontend

- Implement simulated salary deposit.
- Display allocation preview or results.
- Display requested and funded amounts.
- Display partial allocations and shortfalls.

### Deliverables

- Working allocation engine.
- Salary processing workflow.
- Distribution cycle creation.
- Rule snapshots.
- Persisted allocation results.
- Allocation result interface.

### Test Gate

Day 3 is complete when:

- Fixed allocations calculate correctly.
- Percentage allocations calculate correctly.
- Percentage calculations use full salary.
- Priority ordering is correct.
- Partial allocation works.
- Total funded allocation never exceeds available funds.
- Duplicate salary events do not create duplicate cycles.
- Allocation results survive a restart.

---

## 6. Day 4 — Simulated Transfers, Ledger, and Recovery

### Objective

Implement reliable financial execution and protect against duplicate transfers, failures, and restart-related inconsistencies.

### Tasks

#### Simulated Provider

- Establish provider interface.
- Implement simulated transfer execution.
- Implement simulated success.
- Implement simulated failure.
- Implement simulated timeout or uncertain outcome.
- Implement provider status retrieval.
- Implement idempotency protection.

#### Transfer Service

- Persist transfer instructions.
- Execute transfers sequentially.
- Record transfer attempts.
- Update transfer status.
- Prevent duplicate successful transfers.
- Implement failed transfer retry.
- Implement retry limits.
- Implement reconciliation for uncertain outcomes.

#### Financial Ledger

- Implement ledger account structure.
- Implement ledger transaction records.
- Implement debit and credit entries.
- Validate ledger balance.
- Prevent duplicate posting.
- Implement reservation records.

#### Recovery

- Detect incomplete distribution cycles.
- Detect transfers awaiting execution.
- Detect transfers awaiting retry.
- Detect transfers requiring reconciliation.
- Resume processing safely after restart.

### Deliverables

- Simulated financial provider.
- Transfer execution service.
- Transfer attempt history.
- Retry mechanism.
- Uncertain outcome reconciliation.
- Financial ledger.
- Transfer reservations.
- Recovery mechanism.

### Test Gate

Day 4 is complete when:

- Successful transfers are recorded correctly.
- Failed transfers can be retried.
- Successful transfers are not repeated.
- Unknown outcomes are reconciled before retry.
- Duplicate provider requests are safe.
- Ledger transactions balance.
- Reservations prevent duplicate spending.
- Recovery does not duplicate financial execution.

---

## 7. Day 5 — API Completion, Interface, Notifications, and History

### Objective

Connect the core financial workflow to the user interface and provide understandable results.

### Tasks

#### API

Complete the essential endpoints for:

- Authentication.
- Account overview.
- Destination management.
- Allocation rule management.
- Salary simulation.
- Distribution cycle retrieval.
- Allocation result retrieval.
- Transfer history.
- Retry operations.
- Notification status.

#### Frontend

Complete:

- Dashboard.
- Account balance view.
- Destination management.
- Allocation rule management.
- Salary simulation form.
- Distribution summary.
- Allocation result table.
- Transfer status display.
- Transaction history.

#### Notifications

- Generate final distribution summaries.
- Implement notification service.
- Establish email adapter.
- Establish WhatsApp adapter.
- Implement simulated or sandbox delivery.
- Persist notification records.
- Implement notification retry independently.

#### Audit

- Record important financial state changes.
- Record retry operations.
- Record reconciliation decisions.
- Record notification outcomes.

### Deliverables

- Complete essential API.
- Usable frontend.
- Distribution summary.
- Transaction history.
- Email notification workflow.
- WhatsApp notification workflow.
- Notification delivery status.
- Basic audit trail.

### Test Gate

Day 5 is complete when:

- Frontend can execute the salary workflow.
- Distribution results are visible.
- Transfer statuses are visible.
- History is available.
- Summary generation works.
- Notification failures do not repeat financial execution.
- API ownership checks remain effective.

---

## 8. Day 6 — Regression, Demonstration, and Finalization

### Objective

Verify the MVP, fix critical issues, and prepare a reproducible demonstration.

### Tasks

#### Regression Testing

Run tests for:

- Authentication.
- Ownership protection.
- Destination management.
- Allocation rules.
- Fixed allocation.
- Percentage allocation.
- Priority ordering.
- Partial funding.
- Duplicate salary events.
- Transfer idempotency.
- Retry behavior.
- Unknown outcome reconciliation.
- Ledger balancing.
- Reservation handling.
- Restart recovery.
- Notification independence.

#### End-to-End Testing

Run a complete salary distribution workflow.

The test must demonstrate:

1. User login.
2. Destination configuration.
3. Allocation rule configuration.
4. Simulated salary deposit.
5. Priority-based allocation.
6. Partial funding where applicable.
7. Transfer execution.
8. Transfer failure.
9. Safe retry.
10. Distribution summary.
11. Notification status.
12. Transaction history.

#### Deployment

- Verify Docker configuration.
- Verify environment configuration.
- Verify database persistence.
- Verify startup and health checks.
- Verify recovery after restart.

#### Documentation

Complete:

- README.
- Installation instructions.
- Environment configuration.
- API documentation.
- Testing instructions.
- Architecture overview.
- Known limitations.
- Demonstration instructions.

#### Final Review

- Remove debugging artifacts.
- Check secret handling.
- Check Git status.
- Review migration consistency.
- Review financial invariants.
- Run all required tests.
- Freeze features.

### Deliverables

- Tested MVP.
- Working demonstration.
- Deployment instructions.
- Final documentation.
- Known limitations list.
- Final source control checkpoint.

### Test Gate

Day 6 is complete when:

- Critical tests pass.
- End-to-end salary distribution works.
- Financial records are durable.
- Retry behavior is safe.
- Recovery is verified.
- No known critical security or financial correctness defect remains.
- Demonstration can be reproduced from documented instructions.

---

## 9. Priority Order if the Deadline Becomes Tight

If the six-day schedule becomes constrained, features must be reduced in this order.

### Defer First

- Advanced dashboard styling.
- Advanced analytics.
- Downloadable reports.
- Complex notification preferences.
- Multiple accounts per user.
- Advanced deployment automation.
- Production cloud integrations.
- Optional visual enhancements.

### Preserve

- Monetary correctness.
- Allocation priority.
- Partial funding.
- Salary event idempotency.
- Transfer idempotency.
- Safe retry.
- Unknown outcome reconciliation.
- Financial persistence.
- Ledger consistency.
- Recovery.
- Authentication.
- Ownership checks.
- Distribution summary.
- Core automated tests.

Financial correctness must never be sacrificed for visual completeness.

---

## 10. Final Implementation Rule

The implementation must proceed in dependency order.

The allocation engine must be tested before transfer execution depends on it.

Transfer execution must be durable before retry and recovery are introduced.

Financial execution must be reliable before notifications are connected.

The frontend must use the backend as the authoritative source for financial state.

The MVP must remain a simulated financial application until appropriate real financial infrastructure and compliance requirements are addressed.

**The six-day deadline requires a working, testable, financially consistent core—not an oversized application with incomplete financial behavior.**
