# PaySplit — Financial Ledger and Balance Consistency Design

**Document:** `ledger-design.md`  
**Project:** PaySplit  
**Version:** 1.0  
**Status:** Proposed  
**Development Window:** 6 Days

---

## 1. Introduction

PaySplit receives simulated salary deposits and distributes funds according to user-defined allocation rules.

The system must maintain consistent financial records throughout the process.

For example, if a user receives ₦250,000 and PaySplit successfully transfers ₦175,000, the system must accurately represent:

- The original salary deposit
- The allocation decisions
- The successful transfers
- Any failed or pending transfers
- The remaining account balance
- The amount reserved for unfinished operations

The ledger must ensure that these records remain consistent even when transfers fail, the application restarts, or the same salary event is received more than once.

This document defines the proposed financial recording model for the MVP.

## 2. Design Objectives

The ledger must:

1. Record every financial movement durably.
2. Prevent duplicate salary credits.
3. Prevent duplicate transfer debits.
4. Preserve a complete transaction history.
5. Keep balances consistent with financial records.
6. Distinguish allocated funds from executed transfers.
7. Support pending and failed transfers.
8. Support recovery after application restart.
9. Prevent concurrent distribution cycles from spending the same funds.
10. Allow future replacement of the simulated provider without redesigning the entire financial model.

## 3. Core Financial Concepts

PaySplit will distinguish between five concepts.

### 3.1 Account Balance

The account balance represents funds that have been financially credited to the user's simulated account, less confirmed financial debits.

It must be derived from the financial records or maintained through a controlled mechanism that can be reconciled against them.

### 3.2 Available Balance

Available balance represents funds that can currently be used for new financial operations.

It is calculated as:

**Available Balance = Posted Balance − Active Reservations**

Funds reserved for pending transfers must not be allocated again.

### 3.3 Allocation

An allocation is a decision about how much of an incoming salary should be directed to a particular destination.

An allocation does not itself move money.

For example:

- Salary received: ₦250,000
- Allocation to mother: ₦100,000
- Allocation to savings: ₦25,000

At this stage, the allocation records describe the intended distribution. They do not prove that the transfers succeeded.

### 3.4 Transfer

A transfer represents an instruction to move funds from the user's simulated account to a destination.

A transfer can be:

- Pending
- Processing
- Succeeded
- Failed
- Retry pending
- Reconciliation required

A transfer is not considered financially successful until the simulated provider confirms execution and the corresponding financial records are committed.

### 3.5 Reservation

A reservation temporarily earmarks funds for an active financial operation.

Reservations prevent other cycles or concurrent requests from using the same funds.

A reservation is not a completed transfer and must not be recorded as one.

## 4. Ledger Model

PaySplit will use a **double-entry ledger model**.

Every posted financial journal transaction must contain balanced entries.

For each journal transaction:

**Total Debits = Total Credits**

The ledger should be append-only for posted financial entries.

Corrections should be made through reversal or adjustment entries rather than silently editing or deleting historical financial movements.

This provides an auditable financial history.

## 5. Ledger Accounts

The proposed ledger will use the following account categories.

| Ledger Account | Purpose |
|---|---|
| User Wallet | Represents funds held in a user's simulated PaySplit account |
| Funding Clearing | Represents the counterpart to simulated salary deposits |
| Transfer Clearing | Represents funds moved out of the user's wallet for transfer execution |
| Recipient Simulation Account | Represents the recipient's simulated destination balance |
| Adjustment Account | Represents controlled corrections or adjustments |

These are internal ledger accounts. They do not represent actual bank accounts or real-money custody.

The exact account structure may be simplified during implementation, but the balancing principle must remain intact.

## 6. Salary Deposit Recording

When a valid salary event is received, PaySplit must record the deposit exactly once.

Example:

**Incoming salary: ₦250,000**

Illustrative journal:

| Account | Debit | Credit |
|---|---:|---:|
| Funding Clearing | ₦250,000 | — |
| User Wallet | — | ₦250,000 |

The journal balances.

The user's simulated account balance increases by ₦250,000.

### Deposit Rules

- A salary event must have a stable unique identifier.
- Duplicate events must not create additional credits.
- Salary validation must happen before posting.
- The deposit record and ledger journal must be committed consistently.
- A failed database transaction must not leave a partial deposit.
- The deposit must remain traceable to its originating salary event.

## 7. Allocation Recording

Allocation results must be stored separately from ledger postings.

Example:

Salary received: ₦250,000

| Priority | Destination | Requested | Funded |
|---|---|---:|---:|
| 1 | Mother | ₦100,000 | ₦100,000 |
| 2 | Savings | ₦25,000 | ₦25,000 |
| 3 | Brother | ₦50,000 | ₦50,000 |
| 4 | Personal savings | ₦200,000 | ₦75,000 |

Total funded: ₦250,000

These allocation records represent the distribution plan.

They must not be treated as completed transfers.

The actual ledger movements occur only when the financial provider confirms execution.

## 8. Transfer Recording

When a transfer succeeds, the corresponding ledger transaction is posted.

Example:

**Transfer to mother: ₦100,000**

| Account | Debit | Credit |
|---|---:|---:|
| User Wallet | ₦100,000 | — |
| Transfer Clearing | — | ₦100,000 |

If the simulated provider credits a recipient account, a corresponding provider settlement journal may then move the amount from Transfer Clearing to the Recipient Simulation Account.

The transfer and its ledger posting must be linked by stable identifiers.

### Transfer Rules

- Each logical transfer must have a stable transfer ID.
- Each transfer must have an idempotency key.
- Each attempt must have a separate attempt record.
- A confirmed successful transfer must not be executed again.
- A failed transfer must not be treated as a successful financial debit.
- An uncertain transfer must be reconciled before another execution is attempted.
- Ledger entries must be committed consistently with the confirmed financial result.

## 9. Pending Transfers and Reservations

Pending transfers require careful balance management.

Suppose the user receives ₦250,000 and PaySplit plans to distribute the entire amount.

Before executing transfers, the system may reserve the cycle's funded allocations.

Example:

| Description | Amount |
|---|---:|
| Posted balance | ₦250,000 |
| Reserved for distribution | ₦250,000 |
| Available balance | ₦0 |

The reservation prevents another operation from spending the same money.

### Reservation Rules

- Reservations must be persisted.
- A reservation must reference its distribution cycle or transfer.
- Reservation creation must be atomic with the relevant balance validation.
- A reservation cannot exceed the available funds.
- Successful transfers release or consume the relevant reservation.
- Definite failures release the reservation when no further execution is planned.
- Retry-pending transfers may retain reservations.
- Uncertain transfers must retain appropriate protection until reconciled.

Reservations must not be counted as posted financial debits.

## 10. Insufficient Funds

When salary is insufficient, the allocation engine must produce funded amounts according to priority.

Example:

Salary: ₦250,000

Total requested allocations: ₦375,000

Total funded allocations: ₦250,000

The ledger records only the actual salary credit and later confirmed transfers.

The allocation table records:

- Requested amount
- Funded amount
- Shortfall
- Allocation status

The system must not create ledger entries for money that was never received or transferred.

## 11. Failed Transfer Handling

A definite transfer failure does not create a successful transfer debit.

Example:

- Salary received: ₦250,000
- Transfer to mother: ₦100,000 succeeds
- Transfer to brother: ₦50,000 fails

The posted wallet balance becomes:

₦250,000 − ₦100,000 = ₦150,000

The failed transfer remains recorded in transfer history.

The system must not deduct the failed ₦50,000 as though it had succeeded.

If a retry later succeeds, the corresponding debit is posted at that point.

## 12. Uncertain Transfer Outcomes

A provider timeout may occur after the transfer has executed.

In this situation, PaySplit must not assume either success or failure.

The transfer should be marked:

`RECONCILIATION_REQUIRED`

The system must:

1. Preserve the transfer identity.
2. Preserve the reservation.
3. Query the provider's status.
4. Determine whether the transfer executed.
5. Post the financial movement if execution is confirmed and the posting has not already occurred.
6. Release the reservation if the provider confirms that execution did not occur and no further attempt is pending.
7. Retry only when safe.

The ledger must prevent a confirmed provider transfer from being posted twice.

## 13. Balance Calculation

The proposed balance model is:

**Posted Balance = Sum of Posted Credits − Sum of Posted Debits**

**Available Balance = Posted Balance − Active Reservations**

For the MVP, the account balance should be calculated from posted financial records or updated through a transactionally controlled balance mechanism that can be reconciled against the ledger.

A cached balance may be used for performance later, but the ledger remains the authoritative financial record.

## 14. Financial Transaction Boundaries

Financially significant operations should use database transactions.

Examples include:

### Salary Receipt

The transaction should:

- Validate or claim the salary event.
- Create the salary record.
- Create the distribution cycle.
- Post the salary journal.
- Commit the records consistently.

### Transfer Confirmation

The transaction should:

- Confirm the transfer's current state.
- Verify that the financial posting has not already occurred.
- Create the ledger journal.
- Update the transfer state.
- Update or release the reservation.
- Commit the changes consistently.

External provider calls should not be held inside long-running database transactions.

Instead, PaySplit should persist the transfer instruction, execute the provider call, and then commit the confirmed result through a controlled idempotent operation.

## 15. Reconciliation

PaySplit should support reconciliation between:

- Salary event records
- Distribution cycles
- Allocation results
- Transfer records
- Transfer attempts
- Provider results
- Ledger entries
- Account balances
- Reservations

Reconciliation should identify:

- Salary events without corresponding ledger credits
- Duplicate salary credits
- Successful transfers without ledger postings
- Ledger postings without confirmed transfer results
- Transfers with inconsistent status
- Reservations that should have been released
- Balance discrepancies

For the MVP, reconciliation can be implemented as a controlled recovery or diagnostic process rather than a sophisticated automated accounting system.

## 16. Auditability

Financial records must preserve the history of important operations.

Examples include:

- Salary receipt
- Allocation calculation
- Transfer instruction creation
- Transfer attempt
- Transfer success
- Transfer failure
- Transfer retry
- Provider reconciliation
- Reservation creation and release
- Financial adjustment

Audit events should reference the relevant financial entities.

Sensitive authentication information must not be included in audit records.

## 17. Database Responsibilities

The proposed database should contain:

- `ledger_accounts`
- `ledger_transactions`
- `ledger_entries`
- `account_reservations`

These complement the previously defined application tables:

- `salary_events`
- `distribution_cycles`
- `allocation_results`
- `transfers`
- `transfer_attempts`

The ledger schema must enforce:

- Unique journal identifiers
- Stable source references
- Valid account relationships
- Positive monetary amounts
- Balanced journal transactions
- Duplicate posting prevention
- Consistent reservation references

Balanced journal transactions may require application-level validation or a database mechanism that verifies the complete journal before posting.

## 18. MVP Simplification

Within the six-day project timeline, the ledger implementation should remain focused.

The MVP should deliver:

- One simulated account per user
- One currency: NGN
- Integer kobo representation
- Durable salary credit records
- Durable transfer records
- Double-entry financial journals
- Reservations for active distribution work
- Consistent balance calculation
- Duplicate posting prevention
- Basic reconciliation checks

Advanced features such as real bank settlement, multi-currency accounting, financial reporting standards, and production-grade accounting controls are outside the MVP.

## 19. Ledger Acceptance Criteria

The ledger is considered ready when:

- Every posted journal balances.
- Salary deposits are recorded exactly once.
- Confirmed transfers are recorded exactly once.
- Failed transfers do not create successful debit postings.
- Uncertain transfers are reconciled before retry.
- Allocations are not confused with financial movements.
- Reservations prevent funds from being allocated twice.
- Available balance accounts for active reservations.
- Posted balance agrees with the ledger.
- Financial records survive application restart.
- Reconciliation can identify inconsistent records.
- Historical financial records are not silently overwritten.

---

**End of Document**
