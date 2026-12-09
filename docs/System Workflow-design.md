# PaySplit — System Workflow Design

**Document:** System Workflow Design  
**Version:** 1.0  
**Project:** PaySplit  
**Status:** Design Phase  
**Prerequisite:** Software Requirements Specification (SRS)

---

# 1. Introduction

## 1.1 Purpose

This document defines the operational workflow of PaySplit, a financial automation application designed to distribute incoming salary payments according to user-defined allocation rules.

It describes how the system processes an incoming salary event, calculates allocations, executes transfers, handles failures, finalizes the distribution cycle, and notifies the user.

The purpose is to establish the system's processing behaviour before implementation begins.

## 1.2 Scope

This document covers:

- Incoming salary event processing.
- Salary validation.
- Distribution cycle creation.
- Allocation rule retrieval.
- Priority sorting.
- Allocation calculation.
- Insufficient balance handling.
- Transfer execution.
- Transfer failure handling and retries.
- Distribution finalization.
- Transaction history.
- WhatsApp and email notifications.
- Recovery from interrupted processing.

The financial execution layer will initially use a simulated or sandbox financial provider.

## 1.3 Workflow Principles

The system shall follow these principles:

1. Each incoming salary event shall be uniquely identifiable.
2. The same salary event shall not initiate multiple distribution cycles.
3. Allocation calculations shall be deterministic.
4. Allocation priorities shall be controlled by the user.
5. Percentage allocations shall be calculated from the full incoming salary.
6. Insufficient funds shall result in priority-based allocation and partial funding where applicable.
7. Successful transfers shall not be repeated because another transfer failed.
8. Failed transfers shall retain their execution history.
9. Financial operations shall be recoverable after application interruption.
10. Notifications shall not independently execute financial operations.

---

# 2. System Actors

## 2.1 User

The user configures allocation rules, receives salary into their PaySplit account, and reviews the resulting distribution.

## 2.2 PaySplit Backend

The backend coordinates salary processing, allocation calculations, financial execution, transaction records, and notifications.

## 2.3 Financial Provider

The financial provider represents the simulated or sandbox financial infrastructure responsible for account balances, incoming deposits, and transfer execution.

## 2.4 Notification Provider

The notification provider represents the external services used to deliver distribution summaries through WhatsApp and email.

---

# 3. High-Level Workflow

The complete salary distribution process follows this sequence:

1. Receive incoming salary event.
2. Validate the salary event.
3. Check for duplicate processing.
4. Confirm the credited and available funds.
5. Create a distribution cycle.
6. Retrieve the applicable allocation rules.
7. Sort rules according to user-defined priorities.
8. Calculate requested allocation amounts.
9. Apply available balance constraints.
10. Generate the allocation plan.
11. Create individual transfer instructions.
12. Execute transfers.
13. Record individual execution results.
14. Identify failed or uncertain transfers.
15. Retry eligible failed transfers safely.
16. Finalize the distribution cycle.
17. Generate a financial summary.
18. Send WhatsApp and email notifications.
19. Record notification outcomes.

---

# 4. Detailed Workflow

## 4.1 Stage One: Incoming Salary Event

The financial provider notifies PaySplit that an incoming payment has been credited to a user's account.

Example event:

| Field | Value |
|---|---|
| Event Type | SALARY_RECEIVED |
| User ID | U1001 |
| Account ID | ACC1001 |
| Transaction ID | TXN90001 |
| Amount | ₦600,000 |
| Currency | NGN |
| Timestamp | 2026-12-08T10:00:00 |

The system shall validate:

- Whether the event is structurally valid.
- Whether the account exists.
- Whether the account belongs to an active user.
- Whether the incoming amount is positive.
- Whether the currency is supported.
- Whether the transaction is confirmed as credited.
- Whether the transaction is available for allocation.
- Whether the event has already been processed.

If validation fails, the event shall be rejected or placed into an appropriate review state.

If validation succeeds, processing continues.

## 4.2 Stage Two: Duplicate Event Prevention

The system shall identify incoming salary events using a unique transaction identifier supplied by the financial provider.

Before creating a distribution cycle, PaySplit shall check whether the event has already been processed or is currently being processed.

If an existing cycle is found, the system shall not create another cycle.

Repeated delivery of the same event shall be handled idempotently.

The duplicate event shall not cause additional transfers.

## 4.3 Stage Three: Establish Available Funds

The system shall determine the confirmed amount available for distribution.

Example:

| Field | Value |
|---|---:|
| Incoming Salary | ₦600,000 |
| Available Funds | ₦600,000 |
| Currency | NGN |
| Distribution Cycle | DC10001 |

The system shall not assume that a payment notification automatically guarantees that funds are available.

In the simulated financial environment, the deposit operation shall establish the credited balance before distribution begins.

## 4.4 Stage Four: Retrieve Allocation Rules

PaySplit shall retrieve all active allocation rules applicable to the user's distribution cycle.

Each rule shall contain:

- Rule identifier.
- Destination identifier.
- Allocation type.
- Allocation value.
- Priority.
- Active status.
- Rule version.

Example:

| Rule | Priority | Destination | Type | Value |
|---|---:|---|---|---:|
| R001 | 1 | Mother | Fixed | ₦100,000 |
| R002 | 2 | Savings | Percentage | 10% |
| R003 | 3 | Brother | Fixed | ₦50,000 |
| R004 | 4 | Personal Savings | Fixed | ₦200,000 |

Rules shall be sorted by priority before allocation calculation.

The system shall retain a consistent snapshot of the applicable rules for the distribution cycle.

Rule modifications made after the cycle begins shall not silently change its existing allocation plan.

## 4.5 Stage Five: Calculate Requested Allocations

The allocation engine shall calculate each rule's requested amount.

Fixed allocation:

Requested Amount = Configured Fixed Amount

Percentage allocation:

Requested Amount = Incoming Salary × Configured Percentage

All percentage rules shall be calculated from the full incoming salary.

Example:

Incoming Salary = ₦600,000

| Destination | Rule | Requested Amount |
|---|---|---:|
| Mother | Fixed ₦100,000 | ₦100,000 |
| Savings | 10% | ₦60,000 |
| Brother | Fixed ₦50,000 | ₦50,000 |
| Personal Savings | Fixed ₦200,000 | ₦200,000 |
| Total | | ₦410,000 |

The requested amounts shall be calculated before available balance constraints are applied.

## 4.6 Stage Six: Apply Allocation Priorities

The allocation engine shall process the calculated rules in priority order.

For each rule:

1. Read the requested amount.
2. Read the remaining distributable balance.
3. Determine the amount that can be funded.
4. Allocate the lesser of the requested amount and the remaining balance.
5. Record the funded amount.
6. Record any allocation shortfall.
7. Update the remaining distributable balance.
8. Continue to the next rule.

Allocation Formula:

**Funded Amount = Minimum(Requested Amount, Remaining Available Funds)**

The initial system shall not allocate more than the available distributable balance.

### Example: Insufficient Salary

Incoming Salary = ₦250,000

| Priority | Destination | Requested | Funded | Remaining |
|---|---|---:|---:|---:|
| 1 | Mother | ₦100,000 | ₦100,000 | ₦150,000 |
| 2 | Savings | ₦25,000 | ₦25,000 | ₦125,000 |
| 3 | Brother | ₦50,000 | ₦50,000 | ₦75,000 |
| 4 | Personal Savings | ₦200,000 | ₦75,000 | ₦0 |

Summary:

- Incoming Salary: ₦250,000
- Total Requested: ₦375,000
- Total Funded: ₦250,000
- Allocation Shortfall: ₦125,000
- Remaining Distributable Funds: ₦0

The final allocation shall be partially funded rather than skipped entirely.

## 4.7 Stage Seven: Create Transfer Instructions

After allocation calculation, the system shall create individual transfer instructions for funded allocations.

Each transfer instruction shall have:

- Unique transfer identifier.
- Distribution cycle identifier.
- Allocation rule identifier.
- Destination identifier.
- Requested amount.
- Funded amount.
- Currency.
- Execution status.
- Idempotency reference.

Example:

| Transfer | Destination | Amount |
|---|---|---:|
| TR001 | Mother | ₦100,000 |
| TR002 | Savings | ₦25,000 |
| TR003 | Brother | ₦50,000 |
| TR004 | Personal Savings | ₦75,000 |

Transfer instructions shall be persisted before execution begins.

## 4.8 Stage Eight: Execute Transfers

The financial execution layer shall process transfer instructions individually.

For each transfer:

1. Confirm that the transfer instruction exists.
2. Confirm that it has not already succeeded.
3. Verify that the transfer is eligible for execution.
4. Submit the transfer to the financial provider.
5. Use a stable idempotency reference.
6. Record the provider response.
7. Update the transfer status.
8. Update the financial ledger according to the confirmed result.

The system shall not mark a transfer as successful merely because a request was submitted.

A transfer shall be considered successful only after an authoritative success confirmation.

If the result is uncertain, the system shall reconcile the operation before attempting another execution.

## 4.9 Stage Nine: Transfer Failure Handling

Each transfer shall be processed independently.

A failed transfer shall not invalidate previously successful transfers.

Example:

| Transfer | Amount | Result |
|---|---:|---|
| TR001 | ₦100,000 | Success |
| TR002 | ₦25,000 | Success |
| TR003 | ₦50,000 | Failed |
| TR004 | ₦75,000 | Success |

The system shall preserve the successful results.

The failed transfer shall be evaluated for retry eligibility.

### Retry Workflow

1. Identify the failed transfer.
2. Record the failure reason.
3. Determine whether the failure is retryable.
4. Check whether the provider has already executed the transfer.
5. Schedule or initiate an eligible retry.
6. Use the same logical transfer identity.
7. Record the retry as a separate execution attempt.
8. Record the retry result.
9. Update the logical transfer status.

Example:

| Transfer | Attempt | Result |
|---|---|---|
| TR003 | 1 | Failed |
| TR003 | 2 | Failed |
| TR003 | 3 | Success |

The system shall retain all attempts.

A successful retry shall not erase the earlier failure records.

### Retry Restrictions

The system shall not blindly retry:

- Transfers with uncertain execution outcomes.
- Transfers that have already succeeded.
- Transfers that cannot be funded.
- Transfers rejected for permanent validation errors.

Uncertain operations shall first be reconciled.

Insufficient balance shall be treated as a financial constraint rather than a routine technical failure.

## 4.10 Stage Ten: Distribution Finalization

After transfer execution and eligible retries, the system shall determine the final distribution status.

Possible states:

| State | Description |
|---|---|
| PROCESSING | Distribution is still executing |
| COMPLETED | All funded transfers succeeded |
| PARTIALLY_COMPLETED | One or more funded transfers remain unsuccessful |
| FAILED | Distribution could not be executed |
| REQUIRES_ATTENTION | An unresolved financial operation requires intervention |

An allocation shortfall caused by insufficient salary shall be recorded separately from transfer execution failures.

A distribution may be COMPLETED even when some allocations were partially funded.

Example:

Requested Allocations = ₦375,000

Incoming Salary = ₦250,000

Successfully Funded = ₦250,000

Allocation Shortfall = ₦125,000

Distribution Status = COMPLETED

Allocation Outcome = PARTIALLY_FUNDED

This distinction allows the system to communicate the financial result accurately.

## 4.11 Stage Eleven: Generate Distribution Summary

After finalization, the system shall generate a summary containing:

- Distribution cycle identifier.
- Incoming salary amount.
- Total requested allocations.
- Total funded allocations.
- Total successful transfers.
- Total unsuccessful transfers.
- Allocation shortfalls.
- Remaining account balance.
- Final distribution status.

The summary shall be based on persisted transaction records rather than temporary processing state.

## 4.12 Stage Twelve: User Notifications

PaySplit shall send a distribution summary through the user's configured notification channels.

Initial channels:

- WhatsApp.
- Email.

Notifications shall be generated after the distribution cycle reaches a final processing state.

The summary shall include:

- Salary received.
- Destination names.
- Requested amounts.
- Funded amounts.
- Successful transfer statuses.
- Unsuccessful transfer statuses.
- Allocation shortfalls.
- Remaining account balance.
- Final distribution outcome.

If a distribution is partially funded, the notification shall clearly identify the shortfall so the user can make alternative arrangements.

The notification system shall record:

- Notification identifier.
- Distribution cycle identifier.
- Channel.
- Message summary.
- Attempt count.
- Delivery status.
- Failure reason.
- Timestamp.

A notification failure shall not cause a completed financial transfer to be repeated.

## 4.13 Stage Thirteen: Processing Recovery

The system shall persist sufficient information to recover interrupted distribution cycles.

If the backend restarts during processing, it shall:

1. Retrieve incomplete distribution cycles.
2. Identify their current processing stage.
3. Retrieve persisted allocation and transfer records.
4. Identify confirmed successful transfers.
5. Identify failed transfers.
6. Identify transfers with uncertain outcomes.
7. Reconcile uncertain transfers where necessary.
8. Resume eligible processing.
9. Finalize the cycle when all required processing is resolved.

The system shall not rely exclusively on in-memory state for financial processing.

---

# 5. Workflow State Model

The distribution cycle shall have a controlled lifecycle.

```text
RECEIVED
    |
    v
VALIDATED
    |
    v
ALLOCATING
    |
    v
ALLOCATION_READY
    |
    v
EXECUTING
    |
    +-------------------+
    |                   |
    v                   v
RETRY_PENDING      RECONCILIATION_REQUIRED
    |                   |
    +---------+---------+
              |
              v
         FINALIZING
              |
              v
       FINALIZED
              |
              v
       NOTIFICATIONS
              |
              v
           COMPLETE
```

The system shall persist state transitions.

Only valid transitions shall be permitted.

The financial execution state and notification delivery state shall be tracked independently.

---

# 6. Architecture Responsibilities

| Component | Responsibility |
|---|---|
| Salary Event Handler | Receives and validates incoming salary events |
| Distribution Coordinator | Creates and manages distribution cycles |
| Rules Service | Retrieves applicable user allocation rules |
| Allocation Engine | Calculates requested and funded allocations |
| Transfer Service | Creates and executes transfer instructions |
| Financial Provider Adapter | Communicates with the financial infrastructure |
| Transaction Repository | Persists salary, allocation, and transfer records |
| Ledger Service | Maintains financial account movements |
| Recovery Worker | Resumes incomplete processing safely |
| Notification Service | Generates and delivers distribution summaries |
| Notification Adapter | Integrates with WhatsApp and email providers |

---

# 7. Key System Guarantees

The workflow is designed to provide the following guarantees:

1. A salary event shall not initiate duplicate distribution cycles.
2. Allocation calculations shall be deterministic.
3. Funded allocations shall not exceed available distributable funds.
4. Successful transfers shall not be repeated during retries.
5. Failed transfers shall retain their execution history.
6. Uncertain transfer outcomes shall be reconciled before retrying.
7. Distribution processing shall be recoverable after interruption.
8. Financial records shall reflect confirmed operations.
9. Notifications shall be independent of financial execution.
10. Final distribution summaries shall be generated from persisted records.

---

# 8. Open Design Decisions

The following details remain to be finalized during algorithm and architecture design:

- Maximum number of automatic transfer retries.
- Retry delay and backoff policy.
- Handling of permanent provider failures.
- Handling of uncertain transfer outcomes.
- Exact financial ledger model.
- Whether allocation rules may contain duplicate destinations.
- Whether users can define minimum balances or reserve amounts.
- Notification retry policy.
- Handling of late-arriving salary events.
- Handling of multiple salary deposits within one pay cycle.

These decisions shall be addressed before implementation.

---

# 9. Conclusion

The PaySplit salary distribution workflow defines a controlled process from incoming salary detection to financial allocation, transfer execution, failure recovery, and user notification.

The workflow separates calculation from financial execution and notification delivery.

This separation allows the allocation engine to remain independent of the financial provider and supports future integration with real financial infrastructure.

The next design stage is the definition of the core algorithms in plain English and pseudocode.

**End of Document**
