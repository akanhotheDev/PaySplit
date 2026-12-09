# PaySplit — Core Algorithms and Pseudocode

**Document:** Core Algorithms and Pseudocode  
**Version:** 1.0  
**Project:** PaySplit  
**Status:** Design Phase  
**Prerequisite:** Software Requirements Specification and System Workflow Design

---

# 1. Introduction

## 1.1 Purpose

This document defines the core algorithms responsible for processing incoming salary payments, calculating financial allocations, executing transfers, handling failures, and completing distribution cycles.

The purpose is to establish the precise decision-making logic of PaySplit before implementation.

The algorithms are expressed using plain English and pseudocode to ensure that the system's behaviour can be understood independently of any programming language.

## 1.2 Scope

This document covers:

- Incoming salary event validation.
- Duplicate event prevention.
- Allocation rule retrieval.
- Priority sorting.
- Requested allocation calculation.
- Available balance enforcement.
- Partial allocation handling.
- Transfer execution.
- Failure classification.
- Safe transfer retries.
- Distribution finalization.
- Notification generation.
- Processing recovery.

## 1.3 Algorithm Design Principles

The algorithms shall follow these principles:

1. Every incoming salary event shall have a unique identity.
2. Repeated events shall not cause duplicate distributions.
3. Allocation calculations shall be deterministic.
4. Percentage rules shall be calculated from the full incoming salary.
5. User-defined priorities shall determine allocation order.
6. Insufficient funds shall result in partial funding where applicable.
7. Successful transfers shall not be repeated.
8. Failed attempts shall remain recorded.
9. Uncertain financial outcomes shall be reconciled before retrying.
10. Processing shall be recoverable after interruption.
11. All financial calculations shall use exact monetary representations.
12. Financial execution shall be independent of allocation calculation.

---

# 2. Algorithm One: Salary Allocation

## 2.1 Objective

The Salary Allocation Algorithm determines how much of an incoming salary should be assigned to each configured financial destination.

It must consider:

- Incoming salary amount.
- Allocation rule type.
- Allocation value.
- User-defined priority.
- Available distributable balance.
- Insufficient funds.
- Partial funding.

The algorithm shall produce a complete allocation plan without initiating any financial transfer.

## 2.2 Inputs

| Input | Description |
|---|---|
| Salary Amount | Confirmed incoming salary |
| Allocation Rules | Active rules applicable to the distribution cycle |
| Rule Priority | User-defined execution order |
| Rule Type | Fixed amount or percentage |
| Rule Value | Configured amount or percentage |
| Available Balance | Funds available for allocation |

## 2.3 Outputs

The algorithm shall produce:

- Ordered allocation records.
- Requested amount for each rule.
- Funded amount for each rule.
- Allocation shortfall for each rule.
- Total requested allocations.
- Total funded allocations.
- Total allocation shortfall.
- Remaining distributable balance.

## 2.4 Monetary Representation

All monetary values shall be represented using integer minor units.

For NGN:

- ₦1 = 100 kobo.
- ₦600,000 = 60,000,000 kobo.

This prevents floating-point precision errors during financial calculations.

Percentage values shall also use an exact representation, such as integer basis points.

For example:

- 10% = 1,000 basis points.
- 25% = 2,500 basis points.
- 100% = 10,000 basis points.

The initial project shall define a consistent rounding policy for percentage calculations.

A proposed policy is to round to the nearest kobo using half-up rounding.

## 2.5 Allocation Calculation Formula

For a fixed allocation:

```text
Requested Amount = Configured Fixed Amount
```

For a percentage allocation:

```text
Requested Amount = Salary Amount × Percentage
```

Percentage calculations shall always use the full salary amount.

For example:

```text
Salary = ₦600,000

Rule = 10%

Requested Amount = ₦60,000
```

The percentage shall not be calculated from the remaining balance after previous allocations.

## 2.6 Priority-Based Funding Formula

For each allocation:

```text
Funded Amount = MIN(Requested Amount, Remaining Balance)
```

Then:

```text
Allocation Shortfall = Requested Amount - Funded Amount
```

And:

```text
Remaining Balance = Remaining Balance - Funded Amount
```

The algorithm shall process the allocations in ascending priority order, where priority 1 is the highest.

Rules with equal priority shall use a deterministic secondary ordering, such as rule creation sequence or rule identifier.

## 2.7 Allocation Pseudocode

```text
FUNCTION CalculateAllocations(salary, rules):

    IF salary <= 0:
        RETURN INVALID_SALARY

    remainingBalance = salary

    totalRequested = 0
    totalFunded = 0

    allocationPlan = EMPTY_LIST

    orderedRules = SORT rules BY:
        priority ASCENDING
        secondaryOrder ASCENDING

    FOR EACH rule IN orderedRules:

        IF rule.isActive == FALSE:
            CONTINUE

        IF rule.type == FIXED:

            requestedAmount = rule.fixedAmount

        ELSE IF rule.type == PERCENTAGE:

            requestedAmount =
                CALCULATE_PERCENTAGE(
                    salary,
                    rule.percentage
                )

        ELSE:

            RETURN INVALID_RULE_TYPE

        IF requestedAmount < 0:
            RETURN INVALID_RULE_AMOUNT

        fundedAmount = MIN(
            requestedAmount,
            remainingBalance
        )

        shortfall = requestedAmount - fundedAmount

        remainingBalance =
            remainingBalance - fundedAmount

        totalRequested =
            totalRequested + requestedAmount

        totalFunded =
            totalFunded + fundedAmount

        allocation = {
            ruleId: rule.id,
            destinationId: rule.destinationId,
            priority: rule.priority,
            requestedAmount: requestedAmount,
            fundedAmount: fundedAmount,
            shortfall: shortfall,
            status: DETERMINE_ALLOCATION_STATUS(
                requestedAmount,
                fundedAmount
            )
        }

        ADD allocation TO allocationPlan

    END FOR

    totalShortfall = totalRequested - totalFunded

    RETURN {
        allocations: allocationPlan,
        totalRequested: totalRequested,
        totalFunded: totalFunded,
        totalShortfall: totalShortfall,
        remainingBalance: remainingBalance
    }

END FUNCTION
```

## 2.8 Allocation Status

Each allocation shall have an outcome.

| Status | Meaning |
|---|---|
| FULLY_FUNDED | Requested amount was fully allocated |
| PARTIALLY_FUNDED | Only part of the requested amount was allocated |
| UNFUNDED | No amount could be allocated |

A fully funded allocation may still fail during transfer execution.

Therefore, allocation status and transfer status shall be maintained separately.

## 2.9 Allocation Example

Incoming salary:

₦250,000

Rules:

| Priority | Destination | Rule | Requested |
|---|---|---|---:|
| 1 | Mother | Fixed | ₦100,000 |
| 2 | Savings | 10% | ₦25,000 |
| 3 | Brother | Fixed | ₦50,000 |
| 4 | Personal Savings | Fixed | ₦200,000 |

Calculation:

| Destination | Requested | Funded | Shortfall |
|---|---:|---:|---:|
| Mother | ₦100,000 | ₦100,000 | ₦0 |
| Savings | ₦25,000 | ₦25,000 | ₦0 |
| Brother | ₦50,000 | ₦50,000 | ₦0 |
| Personal Savings | ₦200,000 | ₦75,000 | ₦125,000 |

Final result:

```text
Salary:             ₦250,000
Total Requested:    ₦375,000
Total Funded:       ₦250,000
Total Shortfall:    ₦125,000
Remaining Balance:  ₦0
```

The algorithm produces this plan without executing any transfers.

---

# 3. Algorithm Two: Transfer Execution and Retry

## 3.1 Objective

The Transfer Execution Algorithm is responsible for carrying out the funded allocations through the financial provider.

It must:

- Execute individual transfers.
- Record each attempt.
- Preserve successful transfers.
- Identify failed transfers.
- Classify failures.
- Retry eligible failed transfers.
- Prevent duplicate execution.
- Recover from uncertain outcomes.
- Maintain accurate transaction records.

## 3.2 Inputs

| Input | Description |
|---|---|
| Allocation Plan | Calculated funded allocations |
| Distribution Cycle ID | Unique distribution cycle |
| Financial Provider | Simulated or sandbox provider |
| Transfer Reference | Unique logical transfer identity |
| Retry Policy | Rules governing automatic retries |

## 3.3 Outputs

The algorithm shall produce:

- Individual transfer records.
- Transfer attempt records.
- Successful transfer results.
- Failed transfer results.
- Retry history.
- Final transfer statuses.

## 3.4 Transfer Identity

Every logical transfer shall have a unique identifier.

Example:

```text
Distribution Cycle: DC10001
Allocation Rule: R003
Transfer ID: TR10001-003
```

All attempts associated with the logical transfer shall reference the same transfer identity.

Each attempt shall have its own attempt identifier.

This distinction is essential.

A retry is another attempt to execute the same logical transfer, not the creation of an entirely new financial obligation.

## 3.5 Transfer States

| State | Meaning |
|---|---|
| PENDING | Transfer instruction created |
| PROCESSING | Execution is in progress |
| SUCCEEDED | Provider confirmed successful execution |
| FAILED | Attempt failed |
| RETRY_PENDING | Eligible for another attempt |
| RECONCILIATION_REQUIRED | Outcome is uncertain |
| REQUIRES_ATTENTION | Automatic processing exhausted or blocked |

## 3.6 Failure Classification

The system shall distinguish between different failure types.

### Retryable Failures

Examples:

- Temporary provider outage.
- Network interruption where the provider confirms no execution occurred.
- Temporary service unavailability.
- Recoverable provider processing error.

These may be retried automatically.

### Permanent Failures

Examples:

- Invalid destination.
- Invalid transfer instruction.
- Account closed.
- Transfer rejected for a permanent validation reason.

These shall not be retried automatically without correction.

### Uncertain Outcomes

Examples:

- Provider accepted the transfer but the response timed out.
- Network interruption occurred after submission.
- Provider response was lost.

These require reconciliation.

The system shall not assume that an uncertain transfer failed.

## 3.7 Retry Policy

The initial project shall use a bounded automatic retry policy.

A proposed default is:

- Maximum of 3 automatic attempts per logical transfer.
- Retry only eligible failures.
- Apply a delay between attempts.
- Use increasing delays for repeated temporary failures.
- Stop automatic retries when the limit is reached.
- Record the transfer as requiring attention if it remains unsuccessful.

The retry policy shall be configurable independently of the execution algorithm.

## 3.8 Transfer Execution Pseudocode

```text
FUNCTION ExecuteTransfer(transfer):

    IF transfer.status == SUCCEEDED:

        RETURN ALREADY_COMPLETED

    IF transfer.status == RECONCILIATION_REQUIRED:

        RETURN RECONCILIATION_REQUIRED

    IF transfer.fundedAmount <= 0:

        RETURN INVALID_TRANSFER_AMOUNT

    IF transfer.fundedAmount >
       transfer.reservedAmount:

        RETURN INSUFFICIENT_RESERVED_FUNDS

    IF transfer.attemptCount >= MAX_ATTEMPTS:

        SET transfer.status = REQUIRES_ATTENTION

        RETURN RETRY_LIMIT_REACHED

    attempt = CREATE_TRANSFER_ATTEMPT(
        transferId = transfer.id,
        attemptNumber = transfer.attemptCount + 1
    )

    SAVE attempt

    SET transfer.status = PROCESSING

    SAVE transfer

    providerResult = FINANCIAL_PROVIDER.EXECUTE(
        transfer,
        idempotencyKey = transfer.id
    )

    IF providerResult.status == SUCCESS:

        RECORD attempt.result = SUCCESS

        SET transfer.status = SUCCEEDED

        RECORD CONFIRMED FINANCIAL MOVEMENT

        SAVE attempt
        SAVE transfer

        RETURN SUCCESS

    ELSE IF providerResult.status == CONFIRMED_FAILURE:

        RECORD attempt.result = FAILURE

        RECORD attempt.failureReason

        SAVE attempt

        IF providerResult.failureType == RETRYABLE
           AND transfer.attemptCount < MAX_ATTEMPTS:

            SET transfer.status = RETRY_PENDING

        ELSE:

            SET transfer.status = REQUIRES_ATTENTION

        SAVE transfer

        RETURN FAILURE

    ELSE:

        RECORD attempt.result = UNKNOWN

        SET transfer.status = RECONCILIATION_REQUIRED

        SAVE attempt
        SAVE transfer

        RETURN UNKNOWN_OUTCOME

END FUNCTION
```

## 3.9 Retry Pseudocode

```text
FUNCTION RetryTransfer(transfer):

    IF transfer.status != RETRY_PENDING:

        RETURN NOT_ELIGIBLE

    IF transfer.attemptCount >= MAX_ATTEMPTS:

        SET transfer.status = REQUIRES_ATTENTION

        SAVE transfer

        RETURN RETRY_LIMIT_REACHED

    WAIT RETRY_DELAY

    RETURN ExecuteTransfer(transfer)

END FUNCTION
```

## 3.10 Transfer History Example

Suppose a transfer of ₦50,000 fails twice and succeeds on the third attempt.

| Transfer ID | Attempt | Amount | Result |
|---|---:|---:|---|
| TR003 | 1 | ₦50,000 | Failed |
| TR003 | 2 | ₦50,000 | Failed |
| TR003 | 3 | ₦50,000 | Successful |

Final logical transfer status:

```text
Transfer ID: TR003
Amount: ₦50,000
Attempts: 3
Final Status: SUCCEEDED
```

The earlier failures shall remain part of the transaction history.

## 3.11 Execution Safety

The system shall enforce the following rules:

- Successful transfers shall not be retried.
- Retries shall preserve the logical transfer identifier.
- Each attempt shall have a unique attempt record.
- Uncertain outcomes shall be reconciled before retry.
- Provider idempotency shall be used where supported.
- Financial ledger updates shall reflect confirmed operations.
- Duplicate provider responses shall not create duplicate ledger movements.

The system shall not rely solely on a local status check to prevent duplicate transfers.

The financial provider must also support an appropriate idempotency or reconciliation mechanism.

---

# 4. Algorithm Three: Distribution Orchestration

## 4.1 Objective

The Distribution Orchestration Algorithm coordinates the complete salary distribution lifecycle.

It connects the salary event handler, allocation engine, transfer execution service, transaction repository, and notification system.

It is responsible for:

- Validating incoming salary events.
- Preventing duplicate cycles.
- Creating distribution records.
- Retrieving allocation rules.
- Generating allocation plans.
- Creating transfer instructions.
- Coordinating execution.
- Tracking processing states.
- Finalizing distribution cycles.
- Generating notifications.
- Recovering incomplete processing.

## 4.2 Distribution States

| State | Meaning |
|---|---|
| RECEIVED | Salary event received |
| VALIDATED | Salary event validated |
| ALLOCATING | Allocation calculation in progress |
| ALLOCATION_READY | Allocation plan persisted |
| EXECUTING | Transfers are being processed |
| RETRY_PENDING | Eligible transfer retries remain |
| RECONCILIATION_REQUIRED | One or more outcomes are uncertain |
| FINALIZING | Final distribution result being calculated |
| FINALIZED | Financial processing has reached a final state |
| COMPLETE | Distribution finalized and notification workflow completed |

Financial finalization and notification completion shall be tracked separately.

## 4.3 Orchestration Pseudocode

```text
FUNCTION ProcessSalaryEvent(salaryEvent):

    VALIDATE salaryEvent

    IF validation fails:

        RECORD INVALID EVENT

        RETURN REJECTED

    existingCycle = FIND DISTRIBUTION
        USING salaryEvent.transactionId

    IF existingCycle exists:

        RETURN EXISTING CYCLE STATUS

    BEGIN DURABLE TRANSACTION

        CREATE distributionCycle

        RECORD salaryEvent

        SET distributionCycle.status = VALIDATED

    COMMIT DURABLE TRANSACTION

    availableFunds = CONFIRM AVAILABLE FUNDS(
        salaryEvent.accountId
    )

    rules = LOAD ACTIVE RULES(
        salaryEvent.userId
    )

    ruleSnapshot = CREATE RULE SNAPSHOT(rules)

    allocationPlan = CalculateAllocations(
        availableFunds,
        ruleSnapshot
    )

    BEGIN DURABLE TRANSACTION

        SAVE allocationPlan

        CREATE transfer instructions
            FOR funded allocations

        SET distributionCycle.status =
            ALLOCATION_READY

    COMMIT DURABLE TRANSACTION

    SET distributionCycle.status = EXECUTING

    SAVE distributionCycle

    FOR EACH transfer IN allocationPlan.transfers:

        ExecuteTransfer(transfer)

    END FOR

    RETRY ELIGIBLE FAILED TRANSFERS

    RECONCILE UNCERTAIN TRANSFERS

    IF unresolved transfer outcomes exist:

        SET distributionCycle.status =
            RECONCILIATION_REQUIRED

        SAVE distributionCycle

        RETURN REQUIRES_ATTENTION

    FINALIZE distributionCycle

    summary = GENERATE DISTRIBUTION SUMMARY(
        distributionCycle
    )

    SAVE summary

    SEND NOTIFICATIONS(summary)

    SET notificationWorkflow.status =
        COMPLETE OR DELIVERY_PENDING

    SAVE notificationWorkflow

    RETURN distributionCycle.status

END FUNCTION
```

## 4.4 Distribution Finalization

The final distribution status shall be derived from the persisted transfer outcomes.

```text
FUNCTION FinalizeDistribution(cycle):

    transfers = LOAD TRANSFERS(cycle.id)

    IF any transfer has uncertain outcome:

        RETURN RECONCILIATION_REQUIRED

    IF any funded transfer remains unsuccessful:

        SET cycle.status = PARTIALLY_COMPLETED

    ELSE:

        SET cycle.status = COMPLETED

    SAVE cycle

    RETURN cycle.status

END FUNCTION
```

Allocation shortfalls shall be recorded separately.

A distribution may be COMPLETED while one or more allocations are PARTIALLY_FUNDED due to insufficient salary.

---

# 5. Notification Algorithm

## 5.1 Objective

The notification algorithm informs users of the final distribution outcome.

It shall operate independently of financial execution.

## 5.2 Notification Inputs

- Distribution cycle ID.
- Final distribution summary.
- User notification preferences.
- Available notification channels.

## 5.3 Notification Pseudocode

```text
FUNCTION SendDistributionNotifications(summary):

    channels = LOAD USER NOTIFICATION PREFERENCES(
        summary.userId
    )

    FOR EACH channel IN channels:

        notification = CREATE NOTIFICATION(
            distributionCycleId = summary.cycleId,
            channel = channel,
            content = summary
        )

        SAVE notification

        result = SEND notification

        RECORD notification attempt

        IF result == SUCCESS:

            SET notification.status = DELIVERED

        ELSE:

            SET notification.status = DELIVERY_FAILED

            SCHEDULE SAFE NOTIFICATION RETRY

        SAVE notification

    END FOR

END FUNCTION
```

A notification retry shall never initiate or repeat a financial transfer.

## 5.4 Notification Summary

The notification shall contain:

- Incoming salary.
- Total requested allocations.
- Total funded allocations.
- Individual destination results.
- Successful transfers.
- Failed transfers.
- Allocation shortfalls.
- Remaining account balance.
- Final distribution status.

If any allocation is partially funded, the message shall clearly inform the user of the shortfall.

---

# 6. Processing Recovery Algorithm

## 6.1 Objective

The recovery algorithm allows PaySplit to resume incomplete distribution cycles after an application restart or processing interruption.

## 6.2 Recovery Pseudocode

```text
FUNCTION RecoverDistributions():

    incompleteCycles = LOAD INCOMPLETE DISTRIBUTIONS

    FOR EACH cycle IN incompleteCycles:

        transfers = LOAD TRANSFERS(cycle.id)

        FOR EACH transfer IN transfers:

            IF transfer.status == SUCCEEDED:

                CONTINUE

            ELSE IF transfer.status == PROCESSING:

                SET transfer.status =
                    RECONCILIATION_REQUIRED

                SAVE transfer

            ELSE IF transfer.status == RETRY_PENDING:

                RetryTransfer(transfer)

            ELSE IF transfer.status ==
                    RECONCILIATION_REQUIRED:

                RECONCILE transfer

            ELSE IF transfer.status ==
                    REQUIRES_ATTENTION:

                PRESERVE transfer status

        END FOR

        IF all transfer outcomes are resolved:

            FinalizeDistribution(cycle)

            GENERATE SUMMARY

            ENSURE NOTIFICATION WORKFLOW EXISTS

    END FOR

END FUNCTION
```

Recovery shall use persisted transaction records.

It shall not depend on the memory of the previous application process.

---

# 7. Algorithm Execution Order

The complete processing sequence shall be:

```text
1. Receive Salary Event
2. Validate Salary Event
3. Check Duplicate Event
4. Create Distribution Cycle
5. Confirm Available Funds
6. Load Allocation Rules
7. Snapshot Applicable Rules
8. Calculate Requested Allocations
9. Sort by Priority
10. Calculate Funded Allocations
11. Persist Allocation Plan
12. Create Transfer Instructions
13. Execute Transfers
14. Record Execution Attempts
15. Retry Eligible Failures
16. Reconcile Uncertain Outcomes
17. Finalize Distribution
18. Generate Summary
19. Send Notifications
20. Record Notification Outcomes
```

---

# 8. Algorithm Guarantees

The algorithms shall provide the following guarantees:

1. A salary event cannot create multiple distribution cycles.
2. Allocation calculations are deterministic.
3. Percentage rules use the full incoming salary.
4. User priority determines allocation order.
5. Funded allocations cannot exceed available distributable funds.
6. Allocation shortfalls are recorded.
7. Transfers are individually identifiable.
8. Successful transfers are preserved during retries.
9. Failed attempts remain auditable.
10. Uncertain outcomes are reconciled before retry.
11. Financial operations can be recovered after interruption.
12. Notification failures cannot repeat financial execution.
13. Financial execution remains independent of allocation calculation.
14. Final summaries are derived from persisted records.

---

# 9. Outstanding Algorithm Decisions

The following decisions shall be finalized during architecture design:

- Whether allocation execution is sequential or concurrent.
- Exact percentage rounding policy.
- Handling of duplicate destinations.
- Maximum retry attempts.
- Retry delay and backoff policy.
- Provider reconciliation strategy.
- Handling of transfers that remain unresolved.
- Account reservation and ledger behaviour.
- Whether allocation rules can be edited during an active cycle.
- Notification delivery retry limits.

---

# 10. Conclusion

The PaySplit core algorithms define the logic required to transform an incoming salary event into a controlled, auditable distribution process.

The allocation engine determines the requested and funded amounts.

The transfer execution engine carries out the funded allocations while recording outcomes and safely handling failures.

The orchestration engine coordinates the complete process and ensures that the distribution can be finalized, recovered, and communicated to the user.

The algorithms establish the foundation for implementing PaySplit in a backend language such as Go while keeping the financial execution layer independent of any specific provider.

**End of Document**
