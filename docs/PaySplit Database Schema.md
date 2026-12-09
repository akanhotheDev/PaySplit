# PaySplit — Database Schema and Data Model

**Document:** Database Schema and Data Model  
**Project:** PaySplit  
**Version:** 1.0  
**Status:** Proposed Design  
**Database:** PostgreSQL  
**Currency:** NGN (Nigerian Naira)

---

# 1. Introduction

## 1.1 Purpose

This document defines the proposed relational database structure for PaySplit.

It identifies the core entities, their relationships, data ownership, financial records, processing states, integrity constraints, and persistence requirements.

The database must support the complete salary distribution lifecycle:

1. Salary receipt.
2. Duplicate event prevention.
3. Allocation rule retrieval.
4. Allocation calculation.
5. Transfer instruction creation.
6. Transfer execution.
7. Failure handling and retries.
8. Financial finalization.
9. Notification delivery.
10. Recovery after application interruption.

The database must preserve a consistent record b of what PaySplit intended to do, what it attempted, and what the financial provider confirmed.

---

# 2. Database Design Principles

The following principles guide the schema.

## 2.1 Financial Amounts

All financial amounts are stored as integer kobo.

Example:

| Amount | Stored Value |
|---|---:|
| ₦1.00 | 100 |
| ₦100.00 | 10,000 |
| ₦1,000.00 | 100,000 |
| ₦600,000.00 | 60,000,000 |

Floating-point types must not be used for financial amounts.

## 2.2 Data Ownership

Each user owns their:

- Account.
- Allocation rules.
- Destinations.
- Salary events.
- Distribution cycles.
- Transfers.
- Financial history.

Every user-specific database query must enforce ownership.

## 2.3 Historical Records

Financial records should not be deleted simply because a user changes a rule or destination.

Historical transactions must remain understandable even when the original configuration changes.

## 2.4 Durable Processing

A transfer instruction must be persisted before it is executed.

The database must preserve the transfer's identity, amount, destination snapshot, current state, and attempt history.

## 2.5 Idempotency

The database must prevent duplicate processing of the same salary event.

A stable transfer identifier must also prevent the same logical transfer from being accidentally created more than once.

---

# 3. Entity Relationship Overview

```text
USERS
  |
  +---- ACCOUNTS
  |
  +---- DESTINATIONS
  |
  +---- ALLOCATION_RULES
  |
  +---- SALARY_EVENTS
              |
              v
       DISTRIBUTION_CYCLES
              |
              +---- RULE_SNAPSHOTS
              |
              +---- ALLOCATION_RESULTS
              |
              +---- TRANSFERS
                       |
                       +---- TRANSFER_ATTEMPTS
                       |
                       +---- LEDGER_ENTRIES
              |
              +---- NOTIFICATIONS
              |
              +---- AUDIT_EVENTS
```

This is a logical relationship diagram. Some relationships may be implemented through foreign keys, while others require carefully validated application-level references.

---

# 4. Users Table

## 4.1 Purpose

Stores registered PaySplit users.

## 4.2 Proposed Structure

| Column | Type | Constraints | Description |
|---|---|---|---|
| id | UUID | Primary Key | User identifier |
| full_name | VARCHAR(150) | NOT NULL | User's name |
| email | VARCHAR(255) | UNIQUE, NOT NULL | Login email |
| password_hash | TEXT | NOT NULL | Secure password hash |
| phone_number | VARCHAR(20) | UNIQUE | Contact number |
| created_at | TIMESTAMPTZ | NOT NULL | Registration time |
| updated_at | TIMESTAMPTZ | NOT NULL | Last update |
| status | VARCHAR(20) | NOT NULL | Account status |

## 4.3 User Status

Possible values:

- ACTIVE
- SUSPENDED
- CLOSED

## 4.4 Constraints

- Email must be unique.
- Password must never be stored in plaintext.
- Suspended users must not initiate financial operations.
- User identifiers should not be predictable sequential numbers.

---

# 5. Accounts Table

## 5.1 Purpose

Stores the simulated financial account associated with a user.

## 5.2 Proposed Structure

| Column | Type | Constraints | Description |
|---|---|---|---|
| id | UUID | Primary Key | Account identifier |
| user_id | UUID | Foreign Key, UNIQUE | Account owner |
| account_number | VARCHAR(20) | UNIQUE, NOT NULL | Simulated account number |
| currency | CHAR(3) | NOT NULL | NGN |
| status | VARCHAR(20) | NOT NULL | Account status |
| created_at | TIMESTAMPTZ | NOT NULL | Account creation |
| updated_at | TIMESTAMPTZ | NOT NULL | Last update |

## 5.3 Account Status

- ACTIVE
- FROZEN
- CLOSED

## 5.4 Design Note

The account table does not necessarily store the authoritative balance directly.

For the initial simulated financial system, the balance can be derived from a ledger maintained by the simulated provider or PaySplit's internal financial model.

The exact balance architecture will be finalized in the financial ledger design.

---

# 6. Destinations Table

## 6.1 Purpose

Stores the user's configured transfer destinations.

A destination could represent:

- A simulated PaySplit account.
- A simulated external bank account.
- A savings destination.
- A recipient account.

## 6.2 Proposed Structure

| Column | Type | Constraints | Description |
|---|---|---|---|
| id | UUID | Primary Key | Destination identifier |
| user_id | UUID | Foreign Key, NOT NULL | Owner |
| display_name | VARCHAR(100) | NOT NULL | Friendly name |
| account_number | VARCHAR(20) | NOT NULL | Destination account |
| bank_code | VARCHAR(20) | NULL | Simulated bank/provider code |
| destination_type | VARCHAR(30) | NOT NULL | Destination category |
| currency | CHAR(3) | NOT NULL | NGN |
| status | VARCHAR(20) | NOT NULL | Destination status |
| created_at | TIMESTAMPTZ | NOT NULL | Creation time |
| updated_at | TIMESTAMPTZ | NOT NULL | Last update |

## 6.3 Destination Status

- ACTIVE
- INACTIVE
- INVALID

## 6.4 Important Rule

A destination must belong to the authenticated user who configured it.

The destination details must also be snapshotted into a transfer record when a distribution cycle is prepared.

This ensures that editing a destination later does not silently change the recipient of an already prepared transfer.

---

# 7. Allocation Rules Table

## 7.1 Purpose

Stores the user's salary distribution rules.

## 7.2 Proposed Structure

| Column | Type | Constraints | Description |
|---|---|---|---|
| id | UUID | Primary Key | Rule identifier |
| user_id | UUID | Foreign Key, NOT NULL | Owner |
| destination_id | UUID | Foreign Key, NULL | Destination |
| rule_name | VARCHAR(100) | NOT NULL | Rule display name |
| rule_type | VARCHAR(20) | NOT NULL | FIXED or PERCENTAGE |
| amount_kobo | BIGINT | NULL | Fixed amount |
| percentage_bps | INTEGER | NULL | Percentage in basis points |
| priority | INTEGER | NOT NULL | Execution priority |
| status | VARCHAR(20) | NOT NULL | Rule status |
| created_at | TIMESTAMPTZ | NOT NULL | Creation time |
| updated_at | TIMESTAMPTZ | NOT NULL | Last update |

## 7.3 Rule Types

### FIXED

The rule requests a fixed amount.

Example:

```text
rule_type = FIXED
amount_kobo = 10000000
```

This represents ₦100,000.

### PERCENTAGE

The rule requests a percentage of the full salary amount.

Example:

```text
rule_type = PERCENTAGE
percentage_bps = 1000
```

This represents 10%.

Basis points are used because:

```text
100 basis points = 1%
10000 basis points = 100%
```

## 7.4 Rule Status

- ACTIVE
- INACTIVE

## 7.5 Constraints

- Fixed rules must have a positive amount.
- Percentage rules must have a valid percentage.
- A rule must have either a fixed amount or a percentage, not both.
- Priority must be a valid positive integer.
- Inactive rules must not be included in new distribution cycles.

---

# 8. Salary Events Table

## 8.1 Purpose

Stores incoming salary events.

A salary event represents money entering a user's PaySplit account.

## 8.2 Proposed Structure

| Column | Type | Constraints | Description |
|---|---|---|---|
| id | UUID | Primary Key | Salary event identifier |
| user_id | UUID | Foreign Key, NOT NULL | Account owner |
| account_id | UUID | Foreign Key, NOT NULL | Receiving account |
| provider_event_id | VARCHAR(150) | NOT NULL | External event identifier |
| source_reference | VARCHAR(150) | NULL | Provider reference |
| amount_kobo | BIGINT | NOT NULL | Salary amount |
| currency | CHAR(3) | NOT NULL | NGN |
| status | VARCHAR(20) | NOT NULL | Event status |
| received_at | TIMESTAMPTZ | NOT NULL | Event receipt time |
| confirmed_at | TIMESTAMPTZ | NULL | Confirmation time |
| created_at | TIMESTAMPTZ | NOT NULL | Record creation |

## 8.3 Salary Event Status

- RECEIVED
- VALIDATED
- REJECTED
- PROCESSED

## 8.4 Idempotency Constraint

The same provider event must not be processed twice.

Proposed constraint:

```sql
UNIQUE (account_id, provider_event_id)
```

If the provider sends the same event again, PaySplit should recognize it as an existing event rather than creating another distribution cycle.

The event ID must be stable and unique within the provider's event namespace.

---

# 9. Distribution Cycles Table

## 9.1 Purpose

Represents one complete salary distribution operation.

A salary event should normally create one distribution cycle.

## 9.2 Proposed Structure

| Column | Type | Constraints | Description |
|---|---|---|---|
| id | UUID | Primary Key | Cycle identifier |
| user_id | UUID | Foreign Key, NOT NULL | Owner |
| account_id | UUID | Foreign Key, NOT NULL | Account |
| salary_event_id | UUID | Foreign Key, UNIQUE | Source salary event |
| salary_amount_kobo | BIGINT | NOT NULL | Original salary |
| available_amount_kobo | BIGINT | NOT NULL | Amount available for allocation |
| requested_amount_kobo | BIGINT | NOT NULL | Total requested |
| funded_amount_kobo | BIGINT | NOT NULL | Total funded |
| shortfall_amount_kobo | BIGINT | NOT NULL | Unfunded amount |
| remaining_amount_kobo | BIGINT | NOT NULL | Remaining funds |
| currency | CHAR(3) | NOT NULL | NGN |
| status | VARCHAR(30) | NOT NULL | Processing state |
| financial_status | VARCHAR(30) | NOT NULL | Financial outcome |
| rules_snapshot_version | INTEGER | NOT NULL | Rule snapshot version |
| started_at | TIMESTAMPTZ | NOT NULL | Processing start |
| finalized_at | TIMESTAMPTZ | NULL | Financial finalization |
| created_at | TIMESTAMPTZ | NOT NULL | Record creation |
| updated_at | TIMESTAMPTZ | NOT NULL | Last update |

## 9.3 Cycle Status

- RECEIVED
- VALIDATED
- ALLOCATING
- ALLOCATION_READY
- EXECUTING
- RETRY_PENDING
- RECONCILIATION_REQUIRED
- FINALIZING
- FINALIZED
- COMPLETE
- REQUIRES_ATTENTION

## 9.4 Financial Status

- PENDING
- FULLY_DISTRIBUTED
- PARTIALLY_DISTRIBUTED
- FAILED
- RECONCILIATION_REQUIRED

Financial status and notification status must remain separate.

A distribution can be financially finalized while one or more notifications are still pending.

---

# 10. Rule Snapshots Table

## 10.1 Purpose

Stores the exact allocation rules used for a distribution cycle.

This protects historical processing from later rule modifications.

## 10.2 Proposed Structure

| Column | Type | Constraints | Description |
|---|---|---|---|
| id | UUID | Primary Key | Snapshot identifier |
| cycle_id | UUID | Foreign Key, NOT NULL | Distribution cycle |
| rule_id | UUID | NULL | Original rule reference |
| rule_name | VARCHAR(100) | NOT NULL | Rule name at snapshot |
| rule_type | VARCHAR(20) | NOT NULL | FIXED or PERCENTAGE |
| amount_kobo | BIGINT | NULL | Fixed amount |
| percentage_bps | INTEGER | NULL | Percentage |
| priority | INTEGER | NOT NULL | Priority at snapshot |
| destination_name | VARCHAR(100) | NOT NULL | Recipient name snapshot |
| destination_account | VARCHAR(20) | NOT NULL | Recipient account snapshot |
| destination_bank_code | VARCHAR(20) | NULL | Bank/provider snapshot |
| created_at | TIMESTAMPTZ | NOT NULL | Snapshot time |

## 10.3 Design Note

Snapshot records should preserve enough configuration to explain why a particular allocation was calculated.

They must not rely exclusively on the current allocation_rules or destinations records.

---

# 11. Allocation Results Table

## 11.1 Purpose

Stores the calculated result for each allocation rule in a distribution cycle.

## 11.2 Proposed Structure

| Column | Type | Constraints | Description |
|---|---|---|---|
| id | UUID | Primary Key | Allocation identifier |
| cycle_id | UUID | Foreign Key, NOT NULL | Distribution cycle |
| rule_snapshot_id | UUID | Foreign Key, NOT NULL | Applied rule |
| requested_amount_kobo | BIGINT | NOT NULL | Requested amount |
| funded_amount_kobo | BIGINT | NOT NULL | Allocated amount |
| shortfall_amount_kobo | BIGINT | NOT NULL | Unfunded amount |
| status | VARCHAR(20) | NOT NULL | Allocation status |
| created_at | TIMESTAMPTZ | NOT NULL | Calculation time |

## 11.3 Allocation Status

- FULLY_FUNDED
- PARTIALLY_FUNDED
- UNFUNDED

## 11.4 Integrity Rule

For each allocation:

```text
requested_amount =
funded_amount + shortfall_amount
```

For each distribution cycle:

```text
total_funded <= available_amount
```

The database and application must enforce these financial invariants.

---

# 12. Transfers Table

## 12.1 Purpose

Stores the logical transfer created from an allocation result.

A transfer is the financial instruction itself, not an individual attempt to execute it.

## 12.2 Proposed Structure

| Column | Type | Constraints | Description |
|---|---|---|---|
| id | UUID | Primary Key | Transfer identifier |
| cycle_id | UUID | Foreign Key, NOT NULL | Distribution cycle |
| allocation_id | UUID | Foreign Key, NOT NULL | Source allocation |
| idempotency_key | VARCHAR(150) | UNIQUE, NOT NULL | Stable transfer key |
| destination_name | VARCHAR(100) | NOT NULL | Recipient snapshot |
| destination_account | VARCHAR(20) | NOT NULL | Account snapshot |
| destination_bank_code | VARCHAR(20) | NULL | Provider/bank snapshot |
| amount_kobo | BIGINT | NOT NULL | Transfer amount |
| currency | CHAR(3) | NOT NULL | NGN |
| provider_reference | VARCHAR(150) | NULL | Provider reference |
| status | VARCHAR(30) | NOT NULL | Transfer state |
| attempt_count | INTEGER | NOT NULL | Number of attempts |
| created_at | TIMESTAMPTZ | NOT NULL | Creation time |
| updated_at | TIMESTAMPTZ | NOT NULL | Last update |
| completed_at | TIMESTAMPTZ | NULL | Completion time |

## 12.3 Transfer Status

- PENDING
- PROCESSING
- SUCCEEDED
- FAILED
- RETRY_PENDING
- RECONCILIATION_REQUIRED
- REQUIRES_ATTENTION

## 12.4 Idempotency

The transfer's idempotency key must remain stable across retries.

The system must not generate a new logical transfer merely because a previous execution attempt failed.

A provider may also require a provider-specific idempotency key. The adapter must map PaySplit's stable transfer identity to the provider's idempotency mechanism where supported.

---

# 13. Transfer Attempts Table

## 13.1 Purpose

Stores each individual attempt to execute a transfer.

This allows PaySplit to preserve the complete history of failures and successes.

## 13.2 Proposed Structure

| Column | Type | Constraints | Description |
|---|---|---|---|
| id | UUID | Primary Key | Attempt identifier |
| transfer_id | UUID | Foreign Key, NOT NULL | Logical transfer |
| attempt_number | INTEGER | NOT NULL | Attempt sequence |
| provider_request_id | VARCHAR(150) | NULL | Provider request reference |
| provider_reference | VARCHAR(150) | NULL | Provider transaction reference |
| status | VARCHAR(20) | NOT NULL | Attempt outcome |
| failure_code | VARCHAR(100) | NULL | Failure classification |
| failure_message | TEXT | NULL | Safe diagnostic |
| started_at | TIMESTAMPTZ | NOT NULL | Attempt start |
| completed_at | TIMESTAMPTZ | NULL | Attempt completion |
| created_at | TIMESTAMPTZ | NOT NULL | Record creation |

## 13.3 Attempt Status

- STARTED
- SUCCEEDED
- FAILED
- UNKNOWN

## 13.4 Constraints

Proposed:

```sql
UNIQUE (transfer_id, attempt_number)
```

An attempt record must be created before the provider call begins.

If the backend crashes during provider execution, the attempt remains available for reconciliation.

An UNKNOWN result must not automatically be treated as a failed transfer.

---

# 14. Ledger Entries Table

## 14.1 Purpose

Stores financial movements in a durable ledger.

The ledger should record the financial effect of salary deposits and successful transfers.

## 14.2 Proposed Structure

| Column | Type | Constraints | Description |
|---|---|---|---|
| id | UUID | Primary Key | Ledger entry identifier |
| account_id | UUID | Foreign Key, NOT NULL | Account |
| cycle_id | UUID | Foreign Key, NULL | Distribution cycle |
| transfer_id | UUID | Foreign Key, NULL | Related transfer |
| salary_event_id | UUID | Foreign Key, NULL | Related salary event |
| entry_type | VARCHAR(30) | NOT NULL | Movement type |
| amount_kobo | BIGINT | NOT NULL | Signed financial amount |
| currency | CHAR(3) | NOT NULL | NGN |
| reference | VARCHAR(150) | NOT NULL | Financial reference |
| description | TEXT | NULL | Entry explanation |
| created_at | TIMESTAMPTZ | NOT NULL | Entry time |

## 14.3 Ledger Entry Types

- SALARY_CREDIT
- TRANSFER_DEBIT
- TRANSFER_REVERSAL
- ADJUSTMENT

## 14.4 Ledger Rules

- Salary credits increase account balance.
- Transfer debits decrease account balance.
- Reversals must reference the original financial movement.
- Ledger entries must not be silently overwritten.
- Duplicate financial movements must be prevented through unique references.
- Balance calculations must use integer kobo.

## 14.5 Important Design Decision

The ledger's role must be clarified before implementation.

The simulated provider may maintain its own authoritative ledger, while PaySplit maintains an internal record of provider-confirmed movements.

The system must avoid independently debiting the same financial transfer in two competing balance models.

---

# 15. Notifications Table

## 15.1 Purpose

Stores notification delivery attempts and status.

## 15.2 Proposed Structure

| Column | Type | Constraints | Description |
|---|---|---|---|
| id | UUID | Primary Key | Notification identifier |
| user_id | UUID | Foreign Key, NOT NULL | Recipient |
| cycle_id | UUID | Foreign Key, NULL | Distribution cycle |
| channel | VARCHAR(20) | NOT NULL | EMAIL or WHATSAPP |
| notification_type | VARCHAR(40) | NOT NULL | Message category |
| status | VARCHAR(20) | NOT NULL | Delivery state |
| recipient_address | VARCHAR(255) | NOT NULL | Email or phone |
| provider_message_id | VARCHAR(150) | NULL | Provider reference |
| attempt_count | INTEGER | NOT NULL | Delivery attempts |
| last_error | TEXT | NULL | Safe diagnostic |
| created_at | TIMESTAMPTZ | NOT NULL | Creation time |
| sent_at | TIMESTAMPTZ | NULL | Delivery submission time |
| delivered_at | TIMESTAMPTZ | NULL | Delivery confirmation |

## 15.3 Notification Status

- PENDING
- PROCESSING
- SENT
- DELIVERED
- FAILED
- RETRY_PENDING

## 15.4 Notification Rules

- Financial processing must not depend on notification success.
- Notification retries must not repeat financial transfers.
- Notification attempts must be recorded.
- The system should prevent duplicate summary notifications where possible.
- Delivery status must be tracked independently from financial status.

---

# 16. Audit Events Table

## 16.1 Purpose

Records important system events for traceability.

## 16.2 Proposed Structure

| Column | Type | Constraints | Description |
|---|---|---|---|
| id | UUID | Primary Key | Audit event identifier |
| user_id | UUID | Foreign Key, NULL | Related user |
| cycle_id | UUID | Foreign Key, NULL | Related cycle |
| transfer_id | UUID | Foreign Key, NULL | Related transfer |
| event_type | VARCHAR(100) | NOT NULL | Event category |
| actor_type | VARCHAR(20) | NOT NULL | USER or SYSTEM |
| actor_id | UUID | NULL | Actor identifier |
| details | JSONB | NULL | Safe event metadata |
| created_at | TIMESTAMPTZ | NOT NULL | Event time |

## 16.3 Audit Examples

- USER_REGISTERED
- DESTINATION_CREATED
- RULE_CREATED
- RULE_UPDATED
- SALARY_EVENT_RECEIVED
- DISTRIBUTION_STARTED
- ALLOCATION_COMPLETED
- TRANSFER_STARTED
- TRANSFER_SUCCEEDED
- TRANSFER_FAILED
- TRANSFER_RECONCILIATION_STARTED
- DISTRIBUTION_FINALIZED
- NOTIFICATION_FAILED

Sensitive credentials, passwords, and full provider secrets must never be stored in audit details.

---

# 17. Relationships and Foreign Keys

The main relationships are:

| Parent | Child | Relationship |
|---|---|---|
| Users | Accounts | One-to-one |
| Users | Destinations | One-to-many |
| Users | Allocation Rules | One-to-many |
| Users | Salary Events | One-to-many |
| Salary Events | Distribution Cycles | One-to-one |
| Distribution Cycles | Rule Snapshots | One-to-many |
| Distribution Cycles | Allocation Results | One-to-many |
| Allocation Results | Transfers | One-to-one or one-to-many, depending on future design |
| Transfers | Transfer Attempts | One-to-many |
| Transfers | Ledger Entries | One-to-many |
| Distribution Cycles | Notifications | One-to-many |
| Users | Audit Events | One-to-many |

Foreign keys should prevent orphaned financial records.

Historical records should generally be retained even when related configuration is deactivated or deleted.

---

# 18. Recommended Indexes

Indexes should support common access patterns.

| Table | Index | Purpose |
|---|---|---|
| users | email | Login lookup |
| accounts | account_number | Account lookup |
| destinations | user_id | Retrieve user's destinations |
| allocation_rules | user_id, status, priority | Retrieve active rules in priority order |
| salary_events | account_id, provider_event_id | Duplicate prevention |
| distribution_cycles | user_id, created_at | Distribution history |
| distribution_cycles | status, updated_at | Recovery worker |
| transfers | cycle_id | Cycle transfer lookup |
| transfers | status, updated_at | Retry/reconciliation lookup |
| transfer_attempts | transfer_id, attempt_number | Attempt history |
| ledger_entries | account_id, created_at | Balance and statement queries |
| notifications | status, created_at | Notification worker |
| audit_events | user_id, created_at | User event history |

Unique constraints should be preferred over application-only duplicate checks when the database can enforce the required invariant.

---

# 19. Data Integrity Constraints

The following constraints must be enforced by the database or transactional application logic.

## 19.1 Financial Constraints

- Amounts must not be negative unless the ledger entry type explicitly represents a debit or reversal.
- Salary amounts must be positive.
- Transfer amounts must be positive.
- Funded allocations must not exceed available funds.
- Requested amount must equal funded amount plus shortfall.
- Distribution totals must reconcile with persisted allocation results.

## 19.2 Identity Constraints

- A provider salary event must be unique within its provider/account scope.
- A transfer idempotency key must be unique.
- Transfer attempt numbers must be unique within a transfer.
- Ledger references must be unique for each logical financial movement.

## 19.3 Ownership Constraints

- A user must not allocate funds to a destination owned by another user unless the application explicitly supports that destination type.
- Account operations must be scoped to the authenticated owner.
- Destination and rule changes must not modify historical snapshots.

---

# 20. Recovery Queries and Processing

The database must support identifying unfinished work.

Examples of records requiring recovery:

```text
Distribution cycle:
    status = EXECUTING
    updated_at older than expected
```

```text
Transfer:
    status = RETRY_PENDING
```

```text
Transfer:
    status = RECONCILIATION_REQUIRED
```

```text
Notification:
    status = RETRY_PENDING
```

The recovery worker should claim work safely so that two worker instances do not process the same transfer concurrently.

PostgreSQL mechanisms such as row locking and `FOR UPDATE SKIP LOCKED` may be used where appropriate.

A worker must not assume that a PROCESSING state means the provider never executed the transfer.

---

# 21. Outstanding Database Decisions

Before schema implementation, the following decisions must be finalized:

1. Should the account balance be derived entirely from a ledger?
2. Will the simulated provider have its own financial ledger?
3. Should PaySplit store both provider financial records and an internal accounting ledger?
4. What is the exact relationship between allocation results and transfers?
5. Should transfers support future split payments or multiple transfer instructions per allocation?
6. What database isolation level is required for salary processing?
7. How will a worker safely claim and release unfinished processing?
8. Which records can be archived, and which must remain permanently available?
9. What are the precise financial finalization rules?
10. How will provider reconciliation results be represented?

---

# 22. Conclusion

The PaySplit database must be designed around financial integrity, durable processing, and historical traceability.

The schema separates user configuration from salary events, distribution cycles, allocation results, logical transfers, transfer attempts, ledger movements, and notifications.

This separation allows the system to recover safely from interruptions while preserving the distinction between what PaySplit planned, what it attempted, and what the financial provider confirmed.

The next design document should define the **API Contract (`api-design.md`)**, including endpoint structure, request and response formats, authentication requirements, validation rules, error responses, and idempotency behavior.
