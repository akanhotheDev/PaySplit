# PaySplit — Testing and Quality Assurance Strategy

**Document:** `testing-strategy.md`  
**Project:** PaySplit  
**Version:** 1.0  
**Status:** Design Phase

---

## 1. Introduction

Testing is a critical part of PaySplit because the system handles financial allocation and simulated money transfers. A defect could cause incorrect allocations, duplicate transfers, inaccurate balances, or misleading notifications.

The testing strategy will focus primarily on financial correctness, transaction safety, failure recovery, security, and consistent system behaviour.

The objective is not merely to confirm that the application works under normal conditions. It must also demonstrate that it behaves safely when operations fail, responses are delayed, duplicate events occur, or the application restarts unexpectedly.

All initial financial tests will use a simulated financial provider. This allows realistic failure scenarios to be tested without moving real money.

## 2. Testing Principles

PaySplit will follow these principles:

1. **Financial correctness first:** Allocation and transfer behaviour must be verified precisely.
2. **Deterministic results:** The same salary and rule configuration must produce the same allocation results.
3. **Failure testing is essential:** Failed and uncertain operations must be tested, not treated as exceptional cases outside the test plan.
4. **No duplicate financial execution:** Reprocessing an event must not create duplicate transfers.
5. **Isolation between users:** A user must never access or modify another user's financial records.
6. **Recovery must be tested:** Persisted work must resume safely after a crash or restart.
7. **Notification independence:** Notification failure must not affect financial execution or cause money movement to repeat.
8. **Tests must be repeatable:** Test outcomes should not depend on real external services or unpredictable timing.

## 3. Testing Levels

### 3.1 Unit Testing

Unit tests will verify individual components independently.

The main targets are:

- Allocation engine
- Rule validation
- Distribution coordinator
- Transfer service
- Retry decision logic
- Finalization logic
- Notification summary generation
- Financial state transition rules

Unit tests should be fast and run frequently during development.

### 3.2 Integration Testing

Integration tests will verify that components work correctly together.

Examples include:

- Backend and database interaction
- Salary event processing and cycle creation
- Allocation results and transfer instruction persistence
- Transfer service and simulated provider
- Recovery worker and persisted transaction states
- Notification service and notification records

These tests will use a dedicated test database and simulated external services.

### 3.3 API Testing

API tests will verify the behaviour exposed to the frontend.

They will cover:

- Authentication
- Request validation
- User permissions
- Account and balance retrieval
- Destination management
- Allocation rule management
- Salary simulation
- Distribution history
- Transfer status
- Safe retry operations
- Notification history

### 3.4 End-to-End Testing

End-to-end tests will simulate a complete user journey:

1. Register a user.
2. Create a simulated account.
3. Add transfer destinations.
4. Configure allocation rules.
5. Simulate salary receipt.
6. Process the distribution cycle.
7. Execute simulated transfers.
8. Verify resulting balances and transfer records.
9. Verify the final distribution summary.
10. Confirm the user receives the appropriate notifications.

The end-to-end test must confirm both the visible result and the underlying financial records.

## 4. Allocation Engine Test Cases

The allocation engine is one of the most important components because its output determines how incoming salary is distributed.

### 4.1 Percentage Calculation

Verify that percentage allocations are calculated from the full incoming salary rather than the remaining balance.

Example:

- Salary: ₦600,000
- Rule: 10%
- Expected allocation: ₦60,000

The test must confirm that previous allocations do not change the percentage calculation base.

### 4.2 Priority Ordering

Verify that rules are processed according to their configured priority.

If the salary cannot fund every allocation, higher-priority rules must receive funding before lower-priority rules.

### 4.3 Partial Funding

Verify that an allocation receives the available remainder when its requested amount exceeds the remaining salary.

Example:

- Salary: ₦250,000
- Earlier allocations: ₦175,000
- Next allocation requested: ₦100,000
- Available remainder: ₦75,000
- Expected funded amount: ₦75,000

The allocation should be marked as partially funded, with the shortfall recorded.

### 4.4 Insufficient Salary

Verify that:

- No allocation exceeds the available amount.
- Higher-priority rules are processed first.
- Lower-priority allocations may be partially funded or receive zero.
- Unallocated remainder is retained in the main account.
- The system records the requested amount, funded amount, and shortfall.

### 4.5 Rounding

Percentage calculations must use integer monetary values, preferably kobo, rather than floating-point arithmetic.

Tests should verify:

- Exact calculations
- Fractional-kobo results
- The chosen rounding rule
- Consistency across repeated executions

The rounding policy must be documented and consistently applied.

### 4.6 Rule Validation

Tests must reject:

- Negative allocation amounts
- Invalid percentage values
- Percentage values above the permitted maximum
- Missing destination references
- Invalid priority values
- Unsupported currencies
- Rules that would violate the allocation constraints

### 4.7 Deterministic Ordering

When two rules have equal priority, the system must use a documented secondary ordering rule, such as stable rule creation order or rule ID.

Repeated processing with the same input must produce the same output.

## 5. Transfer Service Testing

Transfer testing must distinguish between confirmed failures and uncertain outcomes.

### 5.1 Successful Transfer

Verify that:

- The transfer instruction is persisted before execution.
- The provider confirms success.
- The transfer record is updated.
- The appropriate ledger or balance records are updated.
- The transfer appears in the distribution history.

### 5.2 Definite Transfer Failure

Verify that a confirmed failed transfer:

- Is marked failed.
- Retains its original transfer identity.
- Records the failure reason.
- Can be retried according to the retry policy.
- Does not affect unrelated successful transfers.

### 5.3 Retry Only Failed Transfers

Example:

- Transfer A succeeds.
- Transfer B fails.
- Transfer C succeeds.

When the cycle is retried, only Transfer B should be retried.

The system must not create new transfer instructions for A or C or repeat their successful financial effects.

### 5.4 Uncertain Transfer Outcome

Test a situation where the provider executes a transfer but the application receives no response.

The system must:

1. Mark the outcome as uncertain.
2. Preserve the original transfer identity.
3. Query or reconcile the provider's status.
4. Confirm whether the transfer executed.
5. Retry only if it is safe to do so.

The application must never blindly retry an uncertain transfer.

### 5.5 Provider Idempotency

Repeated requests using the same logical transfer idempotency key must not cause duplicate financial execution.

The simulated provider must support testing of duplicate requests and status lookup.

## 6. Salary Event and Duplicate Processing Tests

Salary events must be processed idempotently.

Tests will verify that:

- A new valid salary event creates one distribution cycle.
- Repeated delivery of the same provider event does not create another cycle.
- Repeated API requests with the same idempotency key do not create duplicate processing.
- A duplicate event does not create additional transfers.
- An event with conflicting details is rejected or flagged for investigation.
- An invalid salary event does not modify account balances.

## 7. Database and Persistence Testing

Database tests will verify:

- User and account relationships
- Rule and destination ownership
- Foreign-key constraints
- Unique salary event identifiers
- Unique transfer idempotency keys
- Unique attempt numbers for each transfer
- Valid transaction state transitions
- Correct persistence of allocation results
- Correct persistence of transfer attempts
- Correct persistence of notification records
- Consistency between financial records and balances

The system must not depend on in-memory state as the only record of a financial operation.

## 8. API and Security Testing

### 8.1 Authentication

Verify that:

- Unauthenticated requests to protected endpoints are rejected.
- Valid credentials grant access.
- Invalid credentials are rejected.
- Tokens or sessions expire according to the configured policy.
- Logout invalidates the appropriate authentication session.

### 8.2 Authorization and User Isolation

Tests must verify that a user cannot:

- View another user's account.
- Modify another user's allocation rules.
- Access another user's destinations.
- Read another user's distribution history.
- Retry another user's transfer.
- Access another user's notification records.

These tests must include attempts to manipulate resource IDs in API requests.

### 8.3 Input Validation

Verify that invalid input is rejected without modifying financial records.

Examples include:

- Invalid amounts
- Unsupported currencies
- Malformed identifiers
- Missing required fields
- Invalid destination details
- Invalid rule configurations
- Unexpected request fields where strict validation is required

### 8.4 API Error Handling

The API must return consistent error responses.

Tests should verify that errors do not expose:

- Passwords
- Authentication secrets
- Provider credentials
- Database connection details
- Internal stack traces
- Sensitive financial information belonging to another user

## 9. Simulated Provider and Failure Injection

The simulated financial provider must support controlled scenarios.

| Scenario | Expected Behaviour |
|---|---|
| Successful transfer | Transfer is confirmed and recorded |
| Temporary provider failure | Retry may occur according to policy |
| Permanent rejection | Transfer fails without endless retries |
| Timeout before execution | Outcome is reconciled before retry |
| Timeout after execution | Provider status confirms execution; no duplicate transfer |
| Duplicate request | Idempotency prevents duplicate execution |
| Provider unavailable | Transfer remains recoverable |
| Status lookup unavailable | Transfer remains unresolved until safe reconciliation |
| Insufficient provider balance | Failure is recorded and handled according to policy |

Failure injection is necessary to demonstrate that the system remains safe when the provider behaves unpredictably.

## 10. Recovery and Crash Testing

Recovery testing will verify that PaySplit can resume work safely after unexpected interruption.

### 10.1 Crash Before Provider Execution

If the application crashes after persisting a transfer instruction but before calling the provider, recovery should find the pending instruction and execute it safely.

### 10.2 Crash After Provider Execution

If the provider executes the transfer but the application crashes before saving the response, recovery must reconcile the outcome before deciding whether another request is safe.

### 10.3 Crash During Retry

If the application crashes while a retry is pending, recovery must preserve the retry state and avoid creating duplicate attempts or transfers.

### 10.4 Crash After Financial Finalization

If the financial cycle is finalized but notifications have not been sent, recovery should resume notification processing without repeating financial execution.

### 10.5 Concurrent Recovery Workers

Tests must verify that multiple workers cannot execute the same pending transfer simultaneously.

Database locking, leases, or another coordination mechanism must prevent duplicate work.

## 11. Notification Testing

Notifications will be tested independently from financial execution.

Tests will verify that:

- A completed distribution produces a summary.
- A partially funded distribution clearly reports shortfall.
- Failed transfers appear in the summary.
- Successful transfers are not reported as failed.
- Email and WhatsApp adapters receive the correct summary.
- Notification failure does not change transfer status.
- Notification retry does not repeat financial execution.
- Duplicate notification processing is controlled.
- Sensitive credentials and unnecessary financial details are not exposed.

Notification delivery status should be tracked separately from financial cycle status.

## 12. End-to-End Acceptance Scenario

A primary acceptance test will use the following example:

**Incoming salary:** ₦250,000

| Priority | Allocation | Requested |
|---|---|---:|
| 1 | Mother | ₦100,000 |
| 2 | Savings — 10% of salary | ₦25,000 |
| 3 | Brother | ₦50,000 |
| 4 | Personal savings | ₦200,000 |

**Total requested:** ₦375,000  
**Available salary:** ₦250,000

Expected allocation:

| Allocation | Funded |
|---|---:|
| Mother | ₦100,000 |
| Savings | ₦25,000 |
| Brother | ₦50,000 |
| Personal savings | ₦75,000 |

The system should then:

1. Create one salary event and one distribution cycle.
2. Calculate the allocation from the full salary.
3. Apply priorities.
4. Partially fund the final allocation.
5. Persist transfer instructions.
6. Execute the simulated transfers.
7. Record each transfer result.
8. Verify that the total funded amount does not exceed salary.
9. Produce a final summary showing the shortfall.
10. Send the summary through the configured notification channels.
11. Confirm that repeating the same salary event does not cause duplicate transfers.

The test must also be repeated with an injected transfer failure and an uncertain provider outcome.

## 13. Test Tools and Environment

The final tool selection will depend on the confirmed implementation stack.

For a proposed Go backend, testing can use:

- Go's built-in `testing` package
- `httptest` for API and HTTP behaviour
- Database integration tests against PostgreSQL
- A deterministic simulated provider
- Test fixtures for users, rules, salary events, and destinations

For a proposed React frontend, a suitable component and browser testing framework can be selected when the frontend stack is finalized.

Tests should run against isolated development or test environments. Automated tests must not use real financial accounts or move real money.

## 14. Test Execution Plan

The testing work will be carried out in stages:

1. **Allocation engine:** Verify calculation, priority, partial funding, rounding, and financial invariants.
2. **Persistence:** Verify schema constraints, records, and transaction consistency.
3. **Transfer service:** Verify success, failure, retries, idempotency, and uncertain outcomes.
4. **API and security:** Verify authentication, ownership, validation, and safe operations.
5. **Recovery:** Verify crash scenarios and concurrent worker behaviour.
6. **Notifications:** Verify summary correctness and independent retry.
7. **Integration:** Verify complete backend processing.
8. **End-to-end:** Verify the complete salary distribution journey.
9. **Regression:** Rerun all tests after fixes and before final deployment.

## 15. Quality and Release Criteria

The initial project is considered ready for demonstration when:

- All core allocation tests pass.
- No allocation exceeds available salary.
- Percentage calculations use the full salary.
- Partial funding is handled correctly.
- Duplicate salary events cannot create duplicate transfers.
- Successful transfers are not repeated during retry.
- Uncertain provider outcomes require reconciliation.
- Financial records survive application restart.
- Recovery workers cannot execute the same transfer concurrently.
- Users cannot access other users' financial records.
- Notification failure does not affect financial execution.
- End-to-end tests pass using the simulated provider.
- The application produces accurate distribution history and summaries.
- The known limitations of the simulated provider are documented.

## 16. Open Testing Decisions

The following decisions must be finalized during detailed implementation planning:

- Exact rounding policy for percentage calculations
- Retry count and backoff schedule
- Provider idempotency and status reconciliation contract
- Ledger consistency and balance calculation approach
- Concurrent transfer execution policy
- Recovery worker coordination mechanism
- Notification retry and deduplication policy
- Frontend testing framework
- CI workflow and test environment setup

These decisions must be resolved before the relevant behaviours can be treated as fully specified.

---

**End of Document**
