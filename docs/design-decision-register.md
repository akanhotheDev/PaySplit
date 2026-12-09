# PaySplit — Design Decision Register

**Document:** Design Decision Register  
**Version:** 1.0  
**Project:** PaySplit  
**Development Deadline:** 6 Days  
**Status:** Proposed decisions for implementation freeze

---

## 1. Purpose

This document records the technical and architectural decisions required before PaySplit implementation begins.

It serves as a central reference for:

- Agreed technologies.
- Financial calculation rules.
- System architecture.
- Data consistency.
- Transfer execution.
- Failure handling.
- Security.
- Testing.
- Deployment.

The purpose is to prevent conflicting design decisions, unnecessary redesign, and scope expansion during the six-day development period.

Each decision includes its rationale and implementation implications.

---

## 2. Architecture Decisions

### ADR-001: Application Architecture

**Decision:** Use a modular monolith.

**Description:**

PaySplit will initially operate as one backend application containing logically separated modules.

The modules will include:

- Authentication.
- Accounts.
- Destinations.
- Allocation rules.
- Allocation engine.
- Distribution orchestration.
- Transfers.
- Financial ledger.
- Provider integration.
- Notifications.
- Recovery.
- Audit.
- Persistence.

**Rationale:**

A modular monolith is easier to build, test, deploy, and debug within six days than a distributed microservices architecture.

It still allows individual modules to be separated later if the application grows.

**Consequences:**

- Modules must have clear responsibilities.
- Financial logic must not be duplicated across modules.
- Modules should communicate through defined interfaces.
- Database transactions must be coordinated carefully.

**Status:** Proposed — lock before implementation.

---

### ADR-002: Backend Technology

**Decision:** Use Go.

**Rationale:**

Go provides:

- Strong typing.
- Concurrency support.
- Good HTTP server capabilities.
- Straightforward testing.
- Efficient execution.
- A simple deployment model.

**Consequences:**

The backend will use Go packages to separate business logic, orchestration, provider interfaces, and persistence.

Financial calculations must be implemented using integer monetary values rather than floating-point arithmetic.

**Status:** Proposed — lock before implementation.

---

### ADR-003: Frontend Technology

**Decision:** Use React with TypeScript and Vite.

**Rationale:**

This provides a practical foundation for building a responsive user interface with reusable components and typed API communication.

**Consequences:**

- React handles presentation and user interaction.
- TypeScript provides frontend type checking.
- Vite provides the development and build environment.
- Financial calculations remain authoritative on the backend.

**Status:** Proposed — lock before implementation.

---

### ADR-004: API Communication

**Decision:** Use REST APIs with JSON.

**Description:**

The backend will expose versioned HTTP endpoints under:

`/api/v1`

**Rationale:**

REST is easy to implement, test, document, and consume from a React frontend.

**Consequences:**

- API responses must use consistent formats.
- Authentication must be enforced on protected endpoints.
- Request validation must happen on the backend.
- Client-supplied financial calculations must never be trusted.

**Status:** Proposed — lock before implementation.

---

### ADR-005: Database

**Decision:** Use PostgreSQL.

**Rationale:**

PaySplit requires durable financial records, transactional updates, uniqueness constraints, and reliable recovery.

PostgreSQL provides these capabilities.

**Consequences:**

- Financial operations must use database transactions where necessary.
- Database migrations must be version-controlled.
- Unique constraints must enforce idempotency.
- Recovery logic must inspect durable state rather than rely on memory.

**Status:** Proposed — lock before implementation.

---

## 3. Financial Decisions

### ADR-006: Monetary Representation

**Decision:** Store all monetary values as integer kobo.

**Example:**

₦1,000.50 is stored as:

`100050`

**Rationale:**

Floating-point arithmetic can introduce rounding errors that are unacceptable in financial calculations.

**Consequences:**

- API monetary values will use integer kobo.
- Database monetary fields will use integer-compatible types.
- Conversion to naira occurs only for display.
- No financial calculation may use `float32` or `float64`.

**Status:** Proposed — lock before implementation.

---

### ADR-007: Percentage Representation

**Decision:** Store percentages as integer basis points.

One hundred percent equals 10,000 basis points.

Examples:

| Percentage | Basis Points |
|---|---:|
| 1% | 100 |
| 5% | 500 |
| 10% | 1,000 |
| 25% | 2,500 |
| 100% | 10,000 |

**Rationale:**

Basis points provide predictable percentage representation without floating-point values.

**Consequences:**

The percentage allocation calculation will use integer arithmetic.

**Status:** Proposed — lock before implementation.

---

### ADR-008: Percentage Allocation Base

**Decision:** Calculate percentage allocations from the full incoming salary.

**Example:**

Incoming salary: ₦200,000

Rule A: 10%  
Rule B: 20%

The requested amounts are:

- Rule A: ₦20,000
- Rule B: ₦40,000

The second rule must not calculate 20% of the balance remaining after Rule A.

**Rationale:**

The user configures percentages as proportions of salary, not proportions of an evolving balance.

**Status:** Approved.

---

### ADR-009: Allocation Priority

**Decision:** Process allocations in ascending numerical priority order.

For example:

- Priority 1: Highest priority.
- Priority 2: Next priority.
- Priority 3: Lower priority.

If two rules share a priority, use a deterministic secondary ordering, such as rule creation order followed by rule ID.

**Rationale:**

Allocation results must remain predictable and reproducible.

**Consequences:**

The ordering must be established before allocation begins and recorded in the distribution cycle.

**Status:** Proposed — lock before implementation.

---

### ADR-010: Partial Funding

**Decision:** Fund each allocation up to the remaining available amount.

The funding formula is:

`funded_amount = min(requested_amount, remaining_amount)`

The shortfall formula is:

`shortfall = requested_amount - funded_amount`

**Rationale:**

The user should receive as much of each prioritized allocation as the available salary permits.

**Consequences:**

- Allocation processing continues until available funds are exhausted.
- Partial allocations are recorded explicitly.
- An allocation shortfall is not a transfer failure.
- No allocation may cause the account to become overdrawn.

**Status:** Approved.

---

### ADR-011: Rounding Policy

**Decision:** Use integer arithmetic with a documented half-up rounding rule when percentage calculations produce fractions of a kobo.

**Rationale:**

Rounding must be predictable and consistent across all allocation calculations.

**Consequences:**

- The same rule must be used throughout the backend.
- Rounding behavior must be covered by unit tests.
- Requested amounts must be calculated before priority-based funding begins.

**Status:** Proposed — lock before implementation.

---

## 4. Financial Execution Decisions

### ADR-012: Allocation and Transfer Separation

**Decision:** Allocation calculation and transfer execution will be separate operations.

**Description:**

The allocation engine determines:

- Requested amounts.
- Funded amounts.
- Shortfalls.
- Allocation order.

The transfer service executes persisted transfer instructions.

**Rationale:**

Separating calculation from execution makes the allocation engine easier to test and prevents provider failures from changing allocation calculations unexpectedly.

**Consequences:**

- Allocation results must be persisted before transfer execution.
- Transfer failures must not cause the allocation engine to recalculate the entire salary distribution.
- Retry must operate on existing transfer instructions.

**Status:** Approved.

---

### ADR-013: Simulated Financial Provider

**Decision:** Use a simulated provider for the MVP.

**Description:**

The provider interface must support:

- Initiating transfers.
- Returning transfer statuses.
- Checking transfer status.
- Idempotency keys.
- Simulated success.
- Simulated failure.
- Simulated uncertain outcomes.

**Rationale:**

Real financial infrastructure requires external access, business onboarding, security, compliance, and additional development time.

The simulated provider allows the core financial workflow to be developed and tested independently.

**Consequences:**

The MVP must clearly identify its financial activity as simulated.

**Status:** Approved.

---

### ADR-014: Transfer Execution Strategy

**Decision:** Execute transfers sequentially for the MVP.

**Rationale:**

Sequential execution simplifies financial state management, failure handling, debugging, and demonstration.

**Consequences:**

- Transfer order must be deterministic.
- Each transfer must have a durable record.
- The next transfer must not rely on an unpersisted result from the previous one.
- Concurrent transfer execution is deferred.

**Status:** Proposed — lock before implementation.

---

### ADR-015: Transfer Idempotency

**Decision:** Assign each logical transfer a stable unique identifier and idempotency key.

**Rationale:**

Repeated requests, retries, or application restarts must not create duplicate successful transfers.

**Consequences:**

- Transfer IDs must survive retries.
- Each attempt must have its own attempt record.
- The provider must recognize repeated requests using the same idempotency key.
- Successful transfers must not be executed again.

**Status:** Approved.

---

### ADR-016: Transfer Retry Policy

**Decision:** Retry definitively failed transfers only.

The proposed policy is:

- Maximum of three automatic attempts.
- Increasing delay between attempts.
- Manual retry available when automatic retries are exhausted.
- Successful transfers are never retried.
- Unknown outcomes require reconciliation first.

**Rationale:**

This provides reasonable failure handling without introducing unlimited retry loops.

**Consequences:**

The retry policy must be configurable and testable.

**Status:** Proposed — lock before implementation.

---

### ADR-017: Unknown Transfer Outcomes

**Decision:** Transfers with uncertain outcomes must enter reconciliation.

**Description:**

If a provider request times out after the provider may have executed the transfer, the system must not assume failure.

It must first query the provider or reconcile the transfer result.

**Rationale:**

Blind retries can result in duplicate financial execution.

**Consequences:**

- Unknown outcomes must have a distinct status.
- The system must persist the uncertainty.
- Recovery must not blindly retry these transfers.
- Reconciliation must determine whether the transfer succeeded, failed, or remains unresolved.

**Status:** Approved.

---

## 5. Ledger and Persistence Decisions

### ADR-018: Financial Ledger

**Decision:** Use an append-only double-entry ledger for financial posting.

**Rationale:**

A ledger provides an auditable record of financial movement and supports balance consistency checks.

**Consequences:**

- Every posted ledger transaction must balance.
- Posted entries must not be silently edited or deleted.
- Corrections must use compensating entries.
- Financial state must be derived from durable records.

**Status:** Proposed — lock before implementation.

---

### ADR-019: Transfer Reservations

**Decision:** Reserve funds for transfers before execution.

**Rationale:**

Reservations prevent the same funds from being used by multiple financial operations.

**Consequences:**

- Available balance must account for active reservations.
- Reservations must be released after definitive failure.
- Reservations must be resolved appropriately after success.
- Uncertain transfers must not release funds prematurely.

**Status:** Proposed — lock before implementation.

---

### ADR-020: Salary Event Idempotency

**Decision:** Enforce a unique salary event identifier.

**Rationale:**

A salary event may be delivered more than once due to repeated requests, provider retries, or recovery.

**Consequences:**

- A duplicate salary event must not create another distribution cycle.
- The database must enforce uniqueness.
- Duplicate processing must return or reference the original result where appropriate.

**Status:** Approved.

---

### ADR-021: Rule Snapshotting

**Decision:** Snapshot the active allocation rules when a distribution cycle begins.

**Rationale:**

Changes made to rules after salary processing starts must not alter an already-running distribution.

**Consequences:**

- Every cycle records the rules used.
- Allocation results reference the snapshot.
- Historical distributions remain reproducible.
- New rule changes apply to future cycles.

**Status:** Approved.

---

### ADR-022: Financial Transaction Boundaries

**Decision:** Use database transactions for critical financial state changes.

Examples include:

- Creating a salary event and its distribution cycle.
- Persisting allocation results and transfer instructions.
- Posting ledger entries.
- Updating transfer status after confirmed provider results.
- Preventing duplicate financial posting.

**Rationale:**

Database transactions protect consistency when failures occur between operations.

**Consequences:**

External provider calls must not be treated as part of an ordinary database transaction.

Instead, the application must persist instructions, execute the provider operation, and persist the result safely.

**Status:** Approved.

---

## 6. Notification Decisions

### ADR-023: Notification Independence

**Decision:** Notifications will operate independently from financial execution.

**Rationale:**

A notification failure must never cause successful transfers to be repeated.

**Consequences:**

- Financial processing finalizes independently.
- Notification records have their own statuses.
- Failed notifications may be retried without repeating financial operations.
- Distribution summaries must be generated from persisted financial results.

**Status:** Approved.

---

### ADR-024: Notification Channels

**Decision:** Design for email and WhatsApp summaries.

**Rationale:**

The user should receive timely information about salary distribution, including partial funding and failures.

**Consequences:**

- A notification adapter interface will be used.
- Actual delivery may use sandbox or simulated providers.
- Notification status must be tracked separately.
- A failed delivery must not change the financial state.

**Status:** Approved.

---

## 7. Security Decisions

### ADR-025: Authentication

**Decision:** Use a standard authenticated API with secure password hashing.

The final authentication mechanism must be selected before backend implementation.

The MVP should avoid custom cryptographic authentication schemes.

**Rationale:**

Authentication must be secure enough for the MVP without consuming excessive development time.

**Consequences:**

- Passwords must never be stored in plaintext.
- Protected routes must enforce authentication.
- User identity must be derived from the authenticated session or token.
- Client-supplied user IDs must not be trusted for ownership decisions.

**Status:** Open — finalize before Day 1 implementation.

---

### ADR-026: Authorization

**Decision:** Enforce ownership checks on all user financial resources.

**Rationale:**

One user must not access or manipulate another user's account, rules, destinations, transfers, or history.

**Consequences:**

- Ownership checks must occur in backend service or repository logic.
- Unauthorized resource access must be tested.
- Frontend hiding of resources is not sufficient security.

**Status:** Approved.

---

### ADR-027: Secret Management

**Decision:** Store secrets in environment configuration or a secure deployment secret store.

**Rationale:**

Secrets must not be committed to source control.

**Consequences:**

- Database credentials must be configurable.
- Authentication secrets must be configurable.
- Provider credentials must be configurable.
- Local development configuration must be excluded from version control.

**Status:** Approved.

---

## 8. Testing Decisions

### ADR-028: Testing Strategy

**Decision:** Use automated unit, integration, and end-to-end tests.

**Required test categories:**

- Allocation calculations.
- Priority ordering.
- Percentage rounding.
- Partial funding.
- Duplicate salary events.
- Transfer idempotency.
- Failed transfer retries.
- Uncertain transfer reconciliation.
- Ledger balancing.
- Reservation handling.
- Notification failure independence.
- Database persistence.
- Recovery after restart.
- API authorization.
- Complete salary distribution workflow.

**Rationale:**

Financial correctness cannot be established through code inspection alone.

**Consequences:**

Critical financial behavior must have automated tests before the MVP is considered complete.

**Status:** Approved.

---

## 9. Deployment Decisions

### ADR-029: Containerization

**Decision:** Use Docker for local and deployment environments.

**Rationale:**

Containers simplify environment setup and improve consistency between development and demonstration.

**Consequences:**

- Backend and frontend deployment configuration must be documented.
- PostgreSQL must have durable storage.
- Secrets must be configured outside the image.
- Health checks must be available.

**Status:** Proposed — lock before implementation.

---

### ADR-030: Deployment Scope

**Decision:** Prioritize a reliable local demonstration before external deployment.

**Rationale:**

The six-day deadline must not be consumed by hosting problems or external provider onboarding.

**Consequences:**

- The application must run locally.
- Deployment must be reproducible.
- A cloud deployment is desirable but secondary to core correctness.
- Hosting decisions must account for current free-tier limitations.

**Status:** Approved.

---

## 10. Final Decision Freeze

Before implementation begins, the following decisions must be locked:

| Decision | Priority |
|---|---|
| Backend and frontend technologies | Critical |
| Database | Critical |
| Monetary representation | Critical |
| Percentage calculation | Critical |
| Allocation priority | Critical |
| Rounding policy | Critical |
| Transfer idempotency | Critical |
| Retry policy | Critical |
| Unknown transfer reconciliation | Critical |
| Ledger and reservation approach | Critical |
| Authentication mechanism | Critical |
| Notification adapter strategy | High |
| Containerization | High |
| Cloud hosting | Medium |

Any decision not required for the core MVP should remain deferred unless it directly affects financial correctness, security, or acceptance criteria.

---

## 11. Implementation Rule

Once the decision freeze is approved:

1. Implement according to these decisions.
2. Document any necessary deviation.
3. Avoid adding new architecture without a demonstrated need.
4. Prioritize working, tested financial behavior.
5. Preserve the six-day delivery target.

**The Design Decision Register becomes the reference point for implementation choices and prevents scope drift during development.**
