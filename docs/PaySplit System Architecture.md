# PaySplit — System Architecture Design

**Document:** System Architecture Design  
**Project:** PaySplit  
**Version:** 1.0  
**Status:** Proposed Architecture  
**Currency:** Nigerian Naira (NGN)

---

# 1. Introduction

## 1.1 Purpose

This document defines the proposed technical architecture for PaySplit.

It describes the system's major components, their responsibilities, communication patterns, data flow, security boundaries, and financial execution safeguards.

The architecture is intended to support the initial seven-day project implementation while allowing future expansion into a more sophisticated financial platform.

## 1.2 Architectural Goals

The architecture must:

1. Separate financial allocation logic from money movement.
2. Prevent duplicate processing of salary events.
3. Preserve financial records across application restarts.
4. Support multiple transfer destinations.
5. Handle successful, failed, and uncertain transfers safely.
6. Allow failed transfers to be retried without repeating successful ones.
7. Support simulated financial infrastructure initially.
8. Allow a future financial provider to be integrated without rewriting the core allocation engine.
9. Keep notifications separate from financial execution.
10. Protect user financial data from unauthorized access.

---

# 2. High-Level Architecture

PaySplit will use a modular client-server architecture.

The frontend communicates with a backend API. The backend handles authentication, account operations, allocation rules, salary distribution, transaction processing, and notifications.

Financial operations are coordinated by the backend rather than directly by the frontend.

## 2.1 Architecture Diagram

```text
                    USER
                     |
                     v
           +-------------------+
           |   React Frontend  |
           |                   |
           | Dashboard         |
           | Account Overview  |
           | Rules Management  |
           | Transfer History  |
           +-------------------+
                     |
                HTTPS / API
                     |
                     v
           +-------------------+
           |   Backend API     |
           |                   |
           | Authentication   |
           | Account Services |
           | Rules Services   |
           | Salary Events    |
           | Transaction API  |
           +-------------------+
                     |
                     v
           +-------------------+
           | Distribution      |
           | Coordinator       |
           +-------------------+
                     |
          +----------+-----------+
          |          |           |
          v          v           v
    +----------+ +----------+ +-------------+
    | Rules    | |Allocation| | Transfer    |
    | Service  | | Engine   | | Service     |
    +----------+ +----------+ +-------------+
          |          |           |
          |          |           v
          |          |    +----------------+
          |          |    | Financial      |
          |          |    | Provider       |
          |          |    | Adapter        |
          |          |    +----------------+
          |          |           |
          |          |           v
          |          |    +----------------+
          |          |    | Simulated      |
          |          |    | Financial      |
          |          |    | Provider       |
          |          |    +----------------+
          |          |
          +----------+
                     |
                     v
           +-------------------+
           | Transaction       |
           | Repository        |
           |                   |
           | PostgreSQL        |
           +-------------------+
                     |
          +----------+-----------+
          |                      |
          v                      v
   +----------------+     +----------------+
   | Recovery       |     | Notification   |
   | Worker         |     | Service        |
   +----------------+     +----------------+
                                  |
                         +--------+--------+
                         |                 |
                         v                 v
                  +-------------+    +-------------+
                  | Email       |    | WhatsApp    |
                  | Adapter     |    | Adapter     |
                  +-------------+    +-------------+
```

This is a logical architecture. In the initial implementation, these components may live inside a single backend application rather than being deployed as separate services.

---

# 3. Frontend Architecture

## 3.1 Responsibilities

The frontend provides the user interface for interacting with PaySplit.

It is responsible for:

- User registration and login screens.
- Dashboard and account overview.
- Viewing simulated account balance.
- Creating and managing transfer destinations.
- Creating fixed-amount and percentage allocation rules.
- Defining allocation priorities.
- Viewing salary distribution results.
- Viewing transfer history.
- Displaying failed or partially completed transfers.
- Displaying notification and processing statuses.

## 3.2 Frontend Limitations

The frontend must not:

- Calculate authoritative financial allocations.
- Directly execute financial transfers.
- Decide whether a transfer has succeeded.
- Store financial provider credentials.
- Modify transaction outcomes.
- Independently retry money movement.

Financial decisions must be validated and performed by the backend.

The frontend may display a preview of the user's rules, but the backend remains responsible for the final allocation calculation.

## 3.3 Proposed Frontend Technologies

- React
- TypeScript
- HTML
- CSS
- REST API communication

These technologies are proposed rather than permanently locked.

---

# 4. Backend Architecture

The backend acts as the central authority for PaySplit.

It receives requests from the frontend, validates them, applies business rules, coordinates financial processing, and persists transaction records.

## 4.1 API Layer

The API layer exposes application functionality through HTTP endpoints.

Its responsibilities include:

- Request validation.
- Authentication enforcement.
- User authorization.
- Input sanitization.
- Calling appropriate application services.
- Returning consistent API responses.

The API layer must not contain the full financial allocation algorithm or provider-specific transfer logic.

## 4.2 Authentication Service

The authentication service manages user identity and access.

Responsibilities:

- User registration.
- Login.
- Password hashing and verification.
- Session or token management.
- Authentication checks.
- User account access control.

Each financial resource must be associated with an owner.

A user must never be able to access another user's balance, rules, account details, or transaction records by changing an identifier in an API request.

## 4.3 Account Service

The account service manages PaySplit's simulated financial accounts.

Responsibilities:

- Creating an account for a registered user.
- Assigning a simulated account number.
- Retrieving account balance.
- Retrieving account transaction information.
- Maintaining account ownership.
- Providing account information to other backend components.

For the initial project, account numbers and balances are simulated.

The architecture does not claim to provide real bank accounts or access to real banking infrastructure.

## 4.4 Rules Service

The rules service manages the user's distribution configuration.

Responsibilities:

- Creating allocation rules.
- Updating allocation rules.
- Deactivating rules.
- Validating fixed and percentage allocations.
- Managing rule priority.
- Retrieving active rules for a distribution cycle.
- Producing a consistent rule snapshot for processing.

A rule change made during an active distribution cycle must not silently change the calculations already committed to that cycle.

The cycle should use a saved snapshot of the rules that applied when processing began.

## 4.5 Allocation Engine

The allocation engine calculates how an incoming salary should be distributed.

It receives:

- Confirmed salary amount.
- Available balance for the distribution.
- Active rule snapshot.
- Rule priority information.

It produces:

- Requested amount per rule.
- Funded amount per rule.
- Remaining balance.
- Shortfall amount.
- Allocation status.

The engine does not execute transfers.

Its responsibility ends when it has produced a validated allocation plan.

This separation allows the same allocation logic to work with simulated or real financial providers in the future.

## 4.6 Distribution Coordinator

The distribution coordinator manages the complete salary distribution cycle.

Responsibilities:

1. Receive a validated salary event.
2. Check for duplicate processing.
3. Create a distribution cycle.
4. Retrieve and snapshot allocation rules.
5. Call the allocation engine.
6. Persist the allocation plan.
7. Create transfer instructions.
8. Coordinate transfer execution.
9. Handle failures and recovery states.
10. Determine when financial processing is complete.
11. Trigger finalization and notification.

The coordinator manages the overall process but delegates individual tasks to specialized components.

## 4.7 Transfer Service

The transfer service manages individual transfers.

Responsibilities:

- Creating transfer records.
- Executing transfer instructions.
- Recording transfer attempts.
- Tracking provider references.
- Recording successful transfers.
- Classifying failures.
- Scheduling safe retries.
- Requesting reconciliation for uncertain outcomes.

Each logical transfer must have a stable identity.

Each attempt must have its own record so the system can distinguish between the transfer itself and the attempts made to execute it.

A successful transfer must not be executed again merely because another transfer in the same distribution cycle failed.

## 4.8 Financial Provider Adapter

The financial provider adapter isolates PaySplit's internal financial logic from the provider implementation.

It defines a common interface for financial operations.

Proposed operations:

- Retrieve account balance.
- Validate account or destination.
- Execute transfer.
- Retrieve transfer status.
- Reconcile uncertain transfer results.

The initial implementation will use a simulated financial provider.

A future real provider integration would implement the same interface, subject to the provider's capabilities, licensing requirements, and business onboarding.

The allocation engine and distribution coordinator should not depend on provider-specific request formats.

---

# 5. Financial Provider Architecture

## 5.1 Simulated Provider

The simulated provider represents the financial infrastructure used by the initial project.

It should support:

- Simulated salary deposits.
- Account balance updates.
- Transfer execution.
- Transfer reference generation.
- Successful transfer responses.
- Failed transfer responses.
- Transfer status lookup.
- Controlled failure scenarios for testing.

The simulated provider must maintain consistent financial state.

For example, when a transfer succeeds:

1. The source account balance decreases.
2. The destination balance increases, where applicable.
3. A provider transfer reference is generated.
4. The transfer is marked successful.
5. The result is returned to the transfer service.

The provider must avoid processing the same logical transfer more than once.

## 5.2 Future Provider Integration

A future financial provider could replace the simulated provider through the adapter interface.

However, a real provider may have different capabilities, such as:

- Different account balance semantics.
- Transfer limits.
- Settlement delays.
- Asynchronous transfer confirmation.
- Idempotency support.
- Reconciliation requirements.
- Provider-specific authentication.

These differences must be handled by the adapter and transfer service rather than hidden inside the allocation engine.

---

# 6. Database Architecture

PostgreSQL is the proposed persistent database.

It will store the records required to preserve application and financial state.

The database should include entities such as:

- Users.
- Accounts.
- Destinations.
- Allocation rules.
- Salary events.
- Distribution cycles.
- Allocation results.
- Transfers.
- Transfer attempts.
- Ledger entries or provider financial records.
- Notification records.
- Audit events.

## 6.1 Persistence Requirements

Financial processing must not depend on in-memory state alone.

Before a transfer is executed, its instruction and associated distribution information must be durably recorded.

The system must preserve enough information to recover after:

- Backend restart.
- Worker crash.
- Database connection interruption.
- Provider timeout.
- Notification failure.
- Partial transfer execution.

## 6.2 Transaction Boundaries

Database transactions should be used where multiple related records must be created or updated consistently.

For example, preparing a distribution cycle should ensure that the cycle, rule snapshot, allocation results, and transfer instructions are persisted consistently.

However, a database transaction cannot automatically guarantee atomicity with an external financial provider.

Therefore, provider execution requires a durable state machine and reconciliation strategy rather than relying on a single database transaction.

---

# 7. Recovery Worker

The recovery worker is responsible for identifying financial processing that did not reach a final state.

It periodically examines persisted records for work requiring attention.

Possible recovery cases include:

- Distribution cycle interrupted before execution.
- Transfer left in a processing state.
- Transfer marked retry-pending.
- Transfer requiring reconciliation.
- Financial processing completed but finalization interrupted.
- Notification still awaiting delivery.

The worker must use existing durable records to resume processing.

It must not create new salary events or new transfer instructions simply because the application restarted.

Recovery must preserve existing logical transfer identities.

---

# 8. Notification Architecture

The notification service communicates distribution results to the user.

It is separate from the financial execution process.

## 8.1 Notification Types

PaySplit may send:

- Salary received notification.
- Distribution completed summary.
- Partial distribution summary.
- Failed transfer notification.
- Reconciliation or processing status notification.

## 8.2 Notification Channels

The initial design includes:

- Email.
- WhatsApp.

Each channel should have its own adapter.

The notification service should produce a common message containing the distribution result, while individual adapters handle channel-specific formatting and delivery.

## 8.3 Notification Independence

A notification failure must not trigger financial execution again.

For example, if a transfer succeeds but the WhatsApp message fails:

- The transfer remains successful.
- The financial cycle remains financially finalized.
- The notification is recorded as failed or pending.
- Notification delivery can be retried independently.

The system should track financial completion separately from notification completion.

---

# 9. Core Data Flow

## 9.1 Salary Distribution

```text
Salary Event
     |
     v
Validate Event
     |
     v
Check Duplicate
     |
     v
Create Distribution Cycle
     |
     v
Snapshot Active Rules
     |
     v
Calculate Allocation
     |
     v
Persist Allocation Plan
     |
     v
Create Transfer Instructions
     |
     v
Execute Transfers
     |
     v
Record Transfer Outcomes
     |
     v
Retry or Reconcile Where Required
     |
     v
Finalize Financial Cycle
     |
     v
Generate Distribution Summary
     |
     v
Send Email and WhatsApp
     |
     v
Complete
```

## 9.2 Transfer Failure

```text
Transfer Instruction
       |
       v
Execute Transfer
       |
       +----------------------+
       |                      |
       v                      v
   Success                 Failure
       |                      |
       v                      v
Record Success          Classify Failure
                              |
                 +------------+-------------+
                 |            |             |
                 v            v             v
             Retryable    Permanent      Uncertain
                 |            |             |
                 v            v             v
             Schedule     Mark Failed   Reconcile
               Retry                      Status
                 |
                 v
           Retry Failed
             Transfer
```

An uncertain result must be reconciled before another execution attempt is made.

---

# 10. Security Architecture

PaySplit must enforce security at the backend and database boundaries.

## 10.1 Authentication and Authorization

- All private API routes require authentication.
- Financial resources must be scoped to the authenticated user.
- User identity must be derived from the authenticated session or token.
- Client-supplied user IDs must not be trusted as proof of ownership.

## 10.2 Data Protection

- Passwords must be stored using secure password hashing.
- Sensitive credentials must not be committed to source control.
- Provider credentials must remain on the backend.
- Production communication must use HTTPS.
- Financial records must not expose unnecessary sensitive information.

## 10.3 Financial Integrity

- The backend calculates allocations.
- Transfer instructions must be persisted before execution.
- Transfer outcomes must be provider-confirmed.
- Duplicate salary events must be rejected or safely ignored.
- Uncertain transfers must be reconciled.
- Successful transfers must not be repeated during failure recovery.

## 10.4 Auditability

The system should record important financial and administrative events.

Examples:

- Salary event received.
- Distribution cycle created.
- Allocation rules snapshotted.
- Transfer initiated.
- Transfer attempt failed.
- Transfer succeeded.
- Transfer reconciled.
- Distribution finalized.
- Notification delivery failed.

Audit records should be protected against unauthorized modification.

---

# 11. Deployment Architecture

For the initial project, PaySplit will use a small deployment footprint.

## 11.1 Proposed Deployment

```text
                 Internet
                    |
                    v
            +---------------+
            | Frontend Host|
            +---------------+
                    |
                    v
            +---------------+
            | Backend Host |
            +---------------+
                    |
                    v
            +---------------+
            | PostgreSQL   |
            | Database     |
            +---------------+
                    |
                    v
            +---------------+
            | Background   |
            | Worker       |
            +---------------+
```

The backend and recovery worker may initially run in the same application deployment, provided the design clearly separates their responsibilities.

The database must be persistent.

A free-tier deployment is a project constraint, not a guarantee of permanent free hosting. Hosting and messaging provider terms may change, and some services may require payment or verification.

## 11.2 Initial Deployment Requirements

- Frontend accessible through a public URL.
- Backend accessible through a secure API URL.
- Persistent database.
- Environment-based configuration.
- No hardcoded production credentials.
- Health check endpoint.
- Clear logging.
- Restart-safe financial processing.

---

# 12. Proposed Technology Stack

The following is a practical starting proposal, not a final commitment.

| Layer | Proposed Technology | Purpose |
|---|---|---|
| Frontend | React | User interface |
| Frontend Language | TypeScript | Type safety |
| Backend | Go | API and financial processing |
| API Style | REST | Frontend/backend communication |
| Database | PostgreSQL | Durable financial and application data |
| Authentication | Secure session or JWT | User identity and access |
| Financial Infrastructure | Simulated provider | Safe project demonstration |
| Email | Provider adapter | Distribution notifications |
| WhatsApp | Provider adapter | Distribution notifications |
| Deployment | Free-tier hosting where available | Project hosting |

The stack should be finalized after reviewing implementation complexity, development time, and the availability of reliable free-tier services.

---

# 13. Architecture Decisions

| Decision | Proposed Direction | Reason |
|---|---|---|
| Architecture | Modular client-server | Simpler to build and maintain |
| Backend | Go application | Strong backend and concurrency support |
| Frontend | React + TypeScript | Interactive dashboard |
| Database | PostgreSQL | Durable relational financial records |
| Allocation | Separate engine | Reusable and independently testable |
| Transfers | Separate transfer service | Safe execution and retry handling |
| Provider | Adapter pattern | Simulated now, extensible later |
| Processing | Durable state machine | Restart-safe execution |
| Notifications | Independent service | Prevent notification errors affecting transfers |
| Currency | NGN in integer kobo | Avoid floating-point monetary errors |
| Initial financial model | Simulated | Avoid real-money infrastructure requirements |

---

# 14. Outstanding Architecture Questions

The following decisions require further design before implementation:

1. Should account balance be maintained through a formal internal ledger or derived from simulated provider records?
2. Should transfers execute sequentially or concurrently?
3. What database transaction boundaries are required for cycle creation and finalization?
4. How should the system handle two salary deposits arriving close together?
5. Should a destination be validated when the user creates it or only when a transfer is attempted?
6. What is the exact retry policy for transient transfer failures?
7. How should notification retries and delivery status be persisted?
8. Which authentication approach is simplest and secure enough for the project?
9. How will the simulated provider expose failure injection for testing?
10. Which hosting and messaging services can support the project within the zero-cost constraint?

These questions should be resolved before the database schema and implementation are finalized.

---

# 15. Conclusion

PaySplit will be built as a modular backend-driven financial distribution system.

The frontend provides the user experience, while the backend controls financial decisions and execution.

The allocation engine calculates how incoming salary should be distributed. The transfer service executes individual instructions through a financial provider adapter. PostgreSQL preserves financial and application state. The recovery worker resumes interrupted work, and the notification service communicates final outcomes independently.

This architecture supports the initial simulated financial product while establishing clear boundaries for future provider integration.

The next design document should define the **Database Schema and Data Model**, including entity relationships, financial record ownership, transfer states, idempotency keys, and persistence requirements.
