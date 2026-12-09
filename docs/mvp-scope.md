# PaySplit — MVP Scope and Feature Freeze

**Document:** MVP Scope and Feature Freeze  
**Version:** 1.0  
**Project:** PaySplit  
**Development Deadline:** 6 Days  
**Initial Currency:** Nigerian Naira (NGN)  
**Initial Financial Environment:** Simulated / Sandbox  

---

## 1. Purpose

This document defines the minimum viable product (MVP) that PaySplit must deliver within the six-day development period.

Its purpose is to establish a clear boundary between essential functionality and features that can be postponed.

The MVP must demonstrate that PaySplit can:

1. Receive and record a simulated salary payment.
2. Apply the user's allocation rules in priority order.
3. Calculate fixed and percentage-based allocations correctly.
4. Allocate funds partially when the available salary is insufficient.
5. Execute simulated transfers reliably.
6. Prevent duplicate salary processing and duplicate successful transfers.
7. Record financial activity durably.
8. Recover safely from failures and restarts.
9. Provide the user with a clear distribution summary.
10. Notify the user when the distribution reaches a final financial state.

The MVP is a functional demonstration of the core product, not a production-ready banking platform.

---

## 2. MVP Objectives

The MVP must prove the following:

- Users can configure how their salary should be distributed.
- Allocation rules are processed according to priority.
- Percentage allocations are calculated from the full salary amount.
- Insufficient funds do not cause the entire distribution to fail.
- Successful transfers are not repeated during retries.
- Failed transfers can be retried safely.
- Uncertain transfer outcomes are reconciled before another attempt.
- Financial records survive application restarts.
- Notifications do not interfere with financial processing.
- Users can understand what happened to their salary.

---

## 3. Features Included in the MVP

### 3.1 User Account

The system must support:

- User registration.
- User login.
- Basic authenticated access.
- Ownership protection for accounts, destinations, rules, and financial records.

Only the essential authentication functionality is required.

Advanced account recovery, multi-factor authentication, social login, and enterprise identity management are deferred.

### 3.2 Salary Account

Each user will have one simulated salary account.

The system must support:

- Account creation.
- Account balance tracking.
- Simulated salary deposits.
- Salary transaction history.
- Available balance calculation.

The MVP will not connect to a real bank account.

### 3.3 Allocation Destinations

Users must be able to create and manage destinations for their allocations.

A destination may represent:

- A savings account.
- A family member.
- A personal spending account.
- A bill payment.
- Another simulated financial destination.

Each destination must have a name and the necessary simulated transfer details.

Users must be able to:

- Create destinations.
- View destinations.
- Edit destination details.
- Deactivate destinations.
- Associate allocation rules with destinations.

### 3.4 Allocation Rules

The MVP must support two allocation types.

**Fixed allocation**

The user specifies a fixed monetary amount.

Example:

- Rent: ₦50,000
- Parent support: ₦30,000

**Percentage allocation**

The user specifies a percentage of the full incoming salary.

Example:

- Emergency savings: 10%
- Long-term savings: 20%

Percentage calculations must use the original salary amount, not the balance remaining after earlier allocations.

Each rule must support:

- Rule name.
- Destination.
- Allocation type.
- Fixed amount or percentage.
- Priority.
- Active or inactive status.

### 3.5 Priority-Based Allocation

Rules must be processed according to their configured priority.

A higher-priority rule must receive funds before a lower-priority rule.

If two rules share the same priority, the system must use a deterministic tie-breaking method.

The MVP must not depend on random ordering.

### 3.6 Partial Allocation

When the salary is insufficient to satisfy every allocation, PaySplit must distribute the available funds according to priority.

Example:

Incoming salary: ₦200,000

| Priority | Destination | Requested | Funded |
|---|---|---:|---:|
| 1 | Rent | ₦80,000 | ₦80,000 |
| 2 | Parent support | ₦50,000 | ₦50,000 |
| 3 | Savings | ₦100,000 | ₦70,000 |

Total requested: ₦230,000  
Total funded: ₦200,000  
Shortfall: ₦30,000

The final allocation must clearly distinguish:

- Fully funded allocations.
- Partially funded allocations.
- Unfunded allocations.
- Overall shortfall.

An allocation shortfall must not be treated as a failed transfer.

### 3.7 Simulated Transfers

The MVP must use a simulated financial provider.

The simulated provider must support:

- Transfer initiation.
- Successful transfers.
- Failed transfers.
- Transfer status retrieval.
- Idempotency protection.
- Controlled failure injection for testing.

The provider interface must allow a future real provider to be introduced without rewriting the allocation engine.

No real-money transfer functionality is required.

### 3.8 Transfer Failure Handling

The MVP must distinguish between:

- Successful transfer.
- Definitively failed transfer.
- Pending transfer.
- Unknown transfer outcome.

A failed transfer must be retryable.

A retry must only target the failed transfer.

Previously successful transfers must not be repeated.

If the transfer result is uncertain, the system must reconcile its status before retrying.

The MVP must maintain a durable record of transfer attempts.

### 3.9 Financial Records

The system must persist:

- Salary events.
- Distribution cycles.
- Allocation results.
- Transfer instructions.
- Transfer attempts.
- Financial ledger entries.
- Transfer statuses.
- Shortfalls.
- Notification records.

Financial data must not exist only in application memory.

The MVP must prevent duplicate salary processing and duplicate financial posting.

### 3.10 Distribution Summary

After processing reaches a final financial state, the user must receive a summary.

The summary must include:

- Incoming salary.
- Total amount requested for allocation.
- Total amount allocated.
- Successful transfers.
- Failed or pending transfers.
- Partially funded allocations.
- Remaining balance.
- Allocation shortfall.
- Distribution status.

The summary must be available through the application's interface or API.

### 3.11 Notifications

The notification system must support the design for:

- Email summaries.
- WhatsApp summaries.

Notifications must be triggered after the distribution reaches a final financial state.

The notification system must not control or restart financial execution.

Notification failures must be recorded independently.

Actual delivery may use sandbox services or simulated adapters if provider access or setup cannot be completed within the six-day deadline.

The summary generation and notification workflow must remain testable regardless of whether external messages are delivered.

### 3.12 Transaction History

The MVP must provide a basic view of:

- Salary events.
- Distribution cycles.
- Allocation results.
- Transfer records.
- Transfer attempts.
- Distribution summaries.

Advanced analytics and downloadable financial reports are not required.

### 3.13 Restart Recovery

The system must recover safely after a restart.

Recovery must identify:

- Incomplete distribution cycles.
- Transfers awaiting execution.
- Transfers awaiting retry.
- Transfers requiring reconciliation.
- Notifications awaiting delivery.

Recovery must not blindly repeat successful financial operations.

---

## 4. Explicitly Excluded from the MVP

The following features are deferred.

### Real Banking Integrations

- Real bank account provisioning.
- Real account-number generation.
- Real salary detection from bank statements.
- Real-money transfers.
- Direct bank APIs.
- Production payment processing.

### Advanced Financial Products

- Multiple currencies.
- Foreign exchange.
- Investments.
- Lending.
- Credit facilities.
- Cryptocurrency.
- Automated budgeting recommendations.

### Advanced User Features

- Multiple salary accounts per user.
- Shared family accounts.
- Joint financial management.
- Complex recurring schedules.
- Rule templates marketplace.
- Advanced financial analytics.
- Custom report exports.

### Advanced Infrastructure

- Microservices architecture.
- Distributed consensus.
- Multi-region deployment.
- Complex event streaming infrastructure.
- Advanced fraud detection.
- Production-scale banking reconciliation.
- Sophisticated automated compliance systems.

### Advanced Notifications

- Notification preference center.
- Multiple reminder schedules.
- Custom notification templates.
- Marketing notifications.
- Advanced delivery analytics.

These features may be considered after the core MVP has been completed and tested.

---

## 5. Feature Freeze Rules

Once implementation begins, the following rules apply.

1. No new major feature may be added without removing or reducing another feature.
2. Core financial correctness takes priority over visual polish.
3. Financial integrity takes priority over convenience features.
4. Reliable retry and recovery take priority over advanced reporting.
5. A simulated provider is sufficient for the MVP.
6. No real-money functionality may be implied or demonstrated.
7. The architecture must remain simple enough to complete and test within six days.
8. Any feature that threatens the deadline must be moved to the deferred backlog.
9. Design documents may be refined, but new scope must be explicitly approved.
10. A feature is not complete until its acceptance criteria and relevant tests pass.

---

## 6. MVP Acceptance Criteria

The MVP is considered functionally complete when the following conditions are met.

### User and Rule Management

- A user can register and log in.
- A user can create and manage allocation destinations.
- A user can create fixed and percentage-based rules.
- A user can assign priorities to rules.
- A user can deactivate a rule.

### Allocation Engine

- Fixed allocations are calculated correctly.
- Percentage allocations use the full salary amount.
- Priority ordering is deterministic.
- Insufficient funds result in partial allocation rather than total failure.
- The final allocation never exceeds the available salary funds.
- Allocation shortfalls are correctly recorded.

### Financial Execution

- Simulated transfers can succeed or fail.
- Transfer instructions are persisted before execution.
- Successful transfers are not repeated.
- Failed transfers can be retried safely.
- Uncertain transfers are reconciled before retrying.
- Duplicate salary events are rejected or safely ignored.
- Financial records survive application restarts.

### Summary and Notifications

- A final distribution summary is generated.
- The summary identifies successful and unsuccessful allocations.
- The summary reports partial allocation and shortfall.
- Email and WhatsApp notification workflows can be tested.
- Notification failure does not cause duplicate financial execution.

### Testing

- Allocation unit tests pass.
- Transfer lifecycle tests pass.
- Retry and idempotency tests pass.
- Database integration tests pass.
- API authorization tests pass.
- Recovery tests pass.
- An end-to-end simulated salary distribution passes.

---

## 7. Six-Day Development Priority

The development period must prioritize functionality in the following order.

### Day 1 — Foundation

- Initialize repository.
- Establish backend and frontend structure.
- Configure database.
- Implement core domain types.
- Establish monetary representation using integer kobo.
- Create database migrations.
- Implement basic user authentication.

### Day 2 — Rules and Allocation

- Implement destination management.
- Implement allocation rule management.
- Implement fixed allocation calculations.
- Implement percentage allocation calculations.
- Implement priority ordering.
- Implement partial allocation.
- Write allocation unit tests.

### Day 3 — Salary and Financial Execution

- Implement salary event creation.
- Implement duplicate salary prevention.
- Implement distribution cycle orchestration.
- Implement simulated provider.
- Implement transfer records.
- Implement transfer idempotency.

### Day 4 — Ledger and Recovery

- Implement financial ledger posting.
- Implement transfer reservations.
- Implement failure handling.
- Implement retry logic.
- Implement reconciliation for uncertain transfers.
- Implement restart recovery.
- Write financial lifecycle and recovery tests.

### Day 5 — API, Interface, and Notifications

- Complete essential API endpoints.
- Build the core user interface.
- Display account balance and rules.
- Display distribution history.
- Display transfer results.
- Generate distribution summaries.
- Implement email and WhatsApp adapters or testable sandbox/simulated delivery.

### Day 6 — Testing and Demonstration

- Run complete regression tests.
- Test duplicate salary events.
- Test insufficient salary.
- Test partial allocations.
- Test failed transfers.
- Test retries.
- Test uncertain transfer outcomes.
- Test application restart recovery.
- Test notification failure independence.
- Fix critical bugs.
- Prepare demonstration and documentation.
- Freeze features and avoid risky additions.

The schedule is a priority plan rather than a guarantee that every optional interface detail will be completed. If time becomes constrained, financial correctness and reliability remain the highest priorities.

---

## 8. Demonstration Scope

The final demonstration must show a realistic salary distribution.

The demonstration should include:

1. A user with configured destinations.
2. Multiple fixed and percentage-based rules.
3. Different allocation priorities.
4. A simulated salary deposit.
5. A distribution where funds are insufficient.
6. Priority-based partial allocation.
7. Successful simulated transfers.
8. A deliberately failed transfer.
9. A safe retry of the failed transfer.
10. A distribution summary.
11. Notification status.
12. Financial records and transfer history.
13. Duplicate salary prevention.
14. Recovery after a restart, where feasible.

The demonstration must make clear that all financial activity is simulated.

---

## 9. Definition of Done

The MVP is complete when:

- The core salary distribution workflow works end to end.
- Allocation calculations are correct.
- Financial execution is durable and idempotent.
- Retry and reconciliation behavior is safe.
- The user can inspect distribution outcomes.
- Notifications are independent of financial execution.
- Required tests pass.
- Critical security and ownership checks pass.
- The application can be demonstrated without real-money infrastructure.
- The implementation and its limitations are documented.

---

## 10. Post-MVP Backlog

The following may be considered after the MVP:

- Real financial provider integration.
- Real bank account provisioning.
- Automated salary detection.
- Production-grade WhatsApp and email delivery.
- Multiple accounts per user.
- Advanced allocation conditions.
- Recurring non-salary deposits.
- User-defined allocation templates.
- Advanced financial analytics.
- Downloadable reports.
- Enhanced audit and compliance features.
- Production-grade reconciliation.
- Advanced security controls.
- Scaling and infrastructure improvements.

---

## 11. Final Scope Decision

PaySplit MVP will be delivered as a **modular monolith with a simulated financial provider**, supporting one NGN salary account per user, configurable allocation rules, priority-based distribution, partial funding, durable financial records, safe transfer retries, recovery, history, and distribution summaries.

The six-day deadline requires strict scope control.

The MVP will demonstrate the core financial workflow and reliability principles without claiming to be a production banking application.

**This document establishes the feature boundary for the first implementation.**
