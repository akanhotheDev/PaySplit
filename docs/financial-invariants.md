# PaySplit — Financial Invariants and System Guarantees

**Document:** Financial Invariants and System Guarantees  
**Version:** 1.0  
**Project:** PaySplit  
**Currency:** NGN  
**Financial Environment:** Simulated / Sandbox  
**Architecture:** Modular Monolith  

---

## 1. Purpose

This document defines the financial and system-level rules that PaySplit must never violate.

These rules establish the foundation for trustworthy financial processing.

Regardless of application failures, retries, duplicate requests, or restarts, the system must preserve financial consistency.

Financial invariants are not optional implementation preferences. They are conditions that must always remain true.

---

## 2. Monetary Invariants

### FI-001: No Floating-Point Money

All monetary values must be represented using integer kobo.

The system must never use floating-point types for financial calculations.

**Example:**

₦1,250.75 = 125075 kobo

**Invariant:**

Every monetary calculation must preserve exact integer representation.

### FI-002: Non-Negative Monetary Values

Salary amounts, allocation requests, funded amounts, transfer amounts, and account balances must not become negative unless a specifically documented accounting adjustment permits it.

Invalid financial inputs must be rejected.

### FI-003: Currency Consistency

Every financial transaction in the MVP must use NGN.

A transaction must not combine monetary amounts from different currencies.

Multi-currency processing is outside the MVP scope.

---

## 3. Salary Processing Invariants

### FI-004: Salary Events Are Unique

A salary event must be processed at most once.

Repeated delivery of the same salary event must not create additional distribution cycles or duplicate credits.

### FI-005: Salary Credit Is Durable

A confirmed salary event must be persisted before downstream financial processing depends on it.

Application memory must not be the sole record of salary receipt.

### FI-006: Salary Amount Is the Allocation Base

Percentage allocations must be calculated from the full confirmed incoming salary.

They must not use the remaining balance after earlier allocations.

### FI-007: Salary Processing Is Reproducible

A distribution cycle must preserve the allocation rules and ordering used when it began.

Later rule changes must not alter an existing cycle.

---

## 4. Allocation Invariants

### FI-008: Total Allocation Cannot Exceed Available Funds

For a salary distribution:

`Total Funded Allocations <= Available Salary Funds`

The allocation engine must never allocate more funds than are available.

### FI-009: Priority Must Be Preserved

Higher-priority allocations must be considered before lower-priority allocations.

Equal-priority rules must use a deterministic tie-breaking method.

### FI-010: Partial Funding Is Valid

An allocation may be fully funded, partially funded, or unfunded.

A shortfall must be recorded explicitly.

The system must not silently skip an allocation without recording its result.

### FI-011: Requested and Funded Amounts Are Distinct

Each allocation must preserve:

- Requested amount.
- Funded amount.
- Shortfall.
- Allocation status.

The requested amount must not be overwritten with the funded amount.

### FI-012: Allocation Results Are Immutable After Finalization

Once allocation results are finalized, they must not be silently recalculated or altered.

Corrections must follow an explicit, auditable process.

---

## 5. Transfer Invariants

### FI-013: Transfer Instructions Must Be Durable

A transfer instruction must be persisted before execution begins.

The system must be able to recover the transfer after a restart.

### FI-014: Successful Transfers Must Not Be Repeated

Once a transfer is confirmed successful, the same logical transfer must not be executed again.

Retries must preserve the original transfer identity.

### FI-015: Each Attempt Must Be Recorded

Every transfer attempt must have a durable record.

An attempt record must identify:

- Logical transfer.
- Attempt number.
- Request time.
- Result.
- Failure reason where applicable.
- Provider reference where available.

### FI-016: Definitive Failure Is Not Success

A transfer confirmed as failed must not be treated as financially completed.

Its funds must remain available or reserved according to the financial lifecycle.

### FI-017: Unknown Outcomes Must Not Be Blindly Retried

If the provider may have executed a transfer but the result is unknown, PaySplit must reconcile the outcome before retrying.

The system must not assume that a timeout means the transfer failed.

### FI-018: Retry Must Target the Failed Transfer

Retrying a failed transfer must not restart the entire salary distribution.

Successful transfers from the same cycle must remain untouched.

---

## 6. Balance and Ledger Invariants

### FI-019: Ledger Transactions Must Balance

Every posted double-entry ledger transaction must satisfy:

`Total Debits = Total Credits`

An unbalanced transaction must not be posted.

### FI-020: Ledger Entries Are Append-Only

Posted financial ledger entries must not be silently edited or deleted.

Corrections must use compensating entries or another explicitly documented auditable method.

### FI-021: No Duplicate Financial Posting

A salary credit or transfer posting must not be recorded more than once for the same logical financial event.

The database and application must enforce this requirement.

### FI-022: Available Balance Must Respect Reservations

The available balance must account for funds reserved for outstanding transfers.

A reserved amount must not be available for another allocation or transfer.

### FI-023: Reservations Must Be Resolved

Reservations must be resolved according to the final transfer outcome.

- Successful transfer: reservation is consumed or settled.
- Definitive failure: reservation is released.
- Unknown outcome: reservation remains protected until reconciliation determines the correct result.

### FI-024: Financial State Must Be Consistent

The account balance, ledger, transfer records, and distribution results must not contradict each other.

If a financial inconsistency is detected, the system must stop unsafe processing and initiate reconciliation.

---

## 7. Distribution Lifecycle Invariants

### FI-025: A Distribution Cycle Has One Salary Event

A distribution cycle must reference one unique salary event.

The same salary event must not create multiple active cycles.

### FI-026: Allocation and Execution Are Separate

Allocation determines what should be funded.

Transfer execution determines whether the funded amount was financially moved.

A provider failure must not silently change the original allocation results.

### FI-027: Financial Finalization Requires Consistent Results

A distribution must not be marked financially complete while required transfer outcomes remain unresolved.

The final financial state must accurately reflect:

- Successful transfers.
- Failed transfers.
- Partial allocations.
- Shortfalls.
- Remaining available funds.

### FI-028: Notification Completion Is Not Financial Completion

A distribution may be financially finalized even when notifications remain pending.

Notification failure must not reverse financial execution.

---

## 8. Recovery Invariants

### FI-029: Restart Must Not Create Duplicate Financial Operations

Recovery must resume from persisted state.

It must not recreate completed salary credits, allocation results, or successful transfers.

### FI-030: Recovery Must Respect Transfer Status

Recovery must distinguish:

- Not yet executed.
- Pending.
- Successful.
- Definitively failed.
- Unknown outcome.
- Awaiting reconciliation.

Each state requires the appropriate recovery action.

### FI-031: Recovery Must Be Idempotent

Repeated recovery runs must not create duplicate financial records or transfers.

### FI-032: Incomplete Processing Must Remain Visible

An incomplete distribution must not be silently marked successful.

Its status and outstanding work must remain visible to the system and user.

---

## 9. Notification Invariants

### FI-033: Notifications Must Reflect Persisted Financial State

Distribution summaries must be generated from persisted financial results.

They must not rely solely on transient in-memory calculations.

### FI-034: Notification Failure Must Not Repeat Transfers

Retrying an email or WhatsApp notification must never initiate a financial transfer.

### FI-035: Final Summaries Must Report Partial Outcomes

The notification summary must clearly communicate:

- Total salary received.
- Total requested.
- Total funded.
- Successful transfers.
- Failed transfers.
- Pending or uncertain transfers.
- Remaining balance.
- Allocation shortfall.

The system must not report full completion when funds remain unresolved.

---

## 10. Security Invariants

### FI-036: Users Can Access Only Their Own Financial Data

A user must not access another user's salary events, account, destinations, allocation rules, transfers, or distribution history.

### FI-037: Financial Operations Require Authorization

Protected financial operations must require authenticated and authorized access.

### FI-038: Client Input Is Not Financial Authority

The frontend must not be trusted to determine:

- Available balance.
- Final allocation amounts.
- Transfer success.
- Ledger balance.
- User ownership.
- Financial completion status.

The backend remains authoritative.

### FI-039: Secrets Must Not Be Persisted in Application Logs

Passwords, authentication tokens, provider secrets, and database credentials must not be exposed in logs or user-facing errors.

---

## 11. Failure Handling Invariants

### FI-040: Failure Must Not Destroy Financial History

Failures must be recorded with enough information to support investigation and recovery.

### FI-041: Financial Processing Must Fail Safely

If the system cannot establish a safe financial state, it must stop unsafe execution rather than guess.

### FI-042: Provider and Database Outcomes Must Be Distinguished

A provider failure does not automatically mean the database failed.

A database failure does not automatically mean the provider operation failed.

The system must reconcile these independent outcomes.

### FI-043: No Silent Financial Correction

The system must not silently alter balances or transfer statuses to make records appear consistent.

Corrections must be explicit and auditable.

---

## 12. Invariant Verification

The following tests must be implemented to verify these guarantees.

| Test | Expected Guarantee |
|---|---|
| Duplicate salary event | No duplicate credit or distribution |
| Percentage allocation | Full salary is used as the base |
| Insufficient funds | Total funded allocation stays within available funds |
| Equal priority | Deterministic allocation ordering |
| Partial allocation | Shortfall is recorded |
| Duplicate transfer request | No duplicate successful transfer |
| Failed transfer retry | Only failed transfer is retried |
| Provider timeout | Reconciliation before retry |
| Ledger imbalance | Transaction rejected |
| Duplicate ledger posting | Posting prevented |
| Active reservation | Funds unavailable for another transfer |
| Application restart | Completed operations are not repeated |
| Recovery repeated twice | No duplicate financial operations |
| Notification failure | Financial execution remains unchanged |
| Unauthorized access | Another user's financial records remain inaccessible |
| Final summary | Reflects persisted financial state |

---

## 13. Implementation Rule

These invariants must guide implementation, testing, code review, and debugging.

Whenever a proposed implementation conflicts with an invariant, the implementation must be corrected or the design decision must be formally revised.

No feature is considered complete if it violates one or more financial invariants.

**PaySplit must prioritize financial consistency, durability, idempotency, and safe recovery over convenience or presentation.**

---

## 14. Final Status

**Document Status:** Proposed implementation contract.

**Next Phase:** Final design review and transition to implementation.

The invariants should be treated as mandatory engineering constraints throughout the MVP development.
