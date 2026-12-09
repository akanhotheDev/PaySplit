# PaySplit — Security and Threat Model

**Document:** Security and Threat Model  
**Project:** PaySplit  
**Version:** 1.0  
**Status:** Proposed Design  
**Scope:** Initial simulated fintech application

---

# 1. Introduction

## 1.1 Purpose

This document defines the security requirements, threats, mitigations, and financial integrity controls for PaySplit.

PaySplit processes incoming salary events and distributes funds according to user-defined rules. Even when the initial implementation uses simulated financial infrastructure, the application must be designed with financial security principles.

The system must protect:

- User identities and credentials.
- Account information.
- Allocation rules.
- Transfer destinations.
- Salary events.
- Financial balances.
- Distribution cycles.
- Transfer instructions.
- Transaction history.
- Notification information.

## 1.2 Security Objectives

PaySplit must provide:

1. Confidentiality of user financial data.
2. Integrity of allocation rules and financial records.
3. Authentication of users accessing private resources.
4. Authorization of all account and transaction operations.
5. Prevention of duplicate salary processing.
6. Prevention of duplicate financial transfers.
7. Safe handling of uncertain transfer outcomes.
8. Protection against unauthorized financial configuration changes.
9. Recovery from application failures without financial duplication.
10. Traceability of important financial operations.

---

# 2. Security Boundaries

PaySplit contains several security boundaries.

```text
                    USER
                     |
                     v
             +---------------+
             | React Client  |
             +---------------+
                     |
               HTTPS / API
                     |
                     v
             +---------------+
             | Backend API   |
             | Auth + Access |
             +---------------+
                     |
                     v
             +---------------+
             | Financial     |
             | Processing    |
             +---------------+
                     |
          +----------+----------+
          |                     |
          v                     v
    +-----------+        +-------------+
    | PostgreSQL|        | Provider    |
    | Database |        | Adapter     |
    +-----------+        +-------------+
                                |
                                v
                        +---------------+
                        | Simulated or  |
                        | External      |
                        | Provider      |
                        +---------------+
```

## 2.1 Frontend Boundary

The frontend is an untrusted environment.

A user can:

- Modify browser requests.
- Change request bodies.
- Replay requests.
- Alter displayed values.
- Attempt to access another user's resources.
- Manipulate client-side validation.

Therefore, all important validation and financial decisions must occur on the backend.

## 2.2 Backend Boundary

The backend is responsible for:

- Authentication.
- Authorization.
- Financial validation.
- Allocation calculation.
- Transfer orchestration.
- Provider interaction.
- Durable transaction records.

The backend must not trust financial values supplied by the frontend without validating them.

## 2.3 Database Boundary

The database contains sensitive and authoritative application records.

Access must be restricted to trusted backend operations.

The database must enforce integrity constraints where possible and preserve historical financial records.

## 2.4 Provider Boundary

The simulated or future external provider is a separate financial execution boundary.

The backend must not assume that a request was successful merely because it was submitted.

Provider responses, references, and status information must be validated and recorded.

---

# 3. Threat Model

The threat model identifies what could go wrong, how an attacker or failure could cause harm, and what controls are required.

| Threat | Potential Impact | Mitigation |
|---|---|---|
| Unauthorized account access | Exposure of financial data | Authentication and ownership checks |
| Weak passwords | Account takeover | Password hashing and password policy |
| Token theft | Unauthorized operations | Secure token handling and expiry |
| IDOR attacks | Access to another user's records | Backend ownership enforcement |
| SQL injection | Database compromise | Parameterized queries |
| Duplicate salary events | Duplicate distribution | Unique event identifiers and idempotency |
| Duplicate transfer execution | Financial loss | Stable transfer identity and provider idempotency |
| Allocation manipulation | Incorrect distribution | Backend calculation and validation |
| Destination manipulation | Funds sent to wrong recipient | Destination ownership and snapshots |
| API replay | Repeated financial requests | Idempotency keys and state validation |
| Provider timeout | Unknown transfer outcome | Reconciliation before retry |
| Database corruption | Incorrect balances or history | Constraints, backups, reconciliation |
| Notification failure | User unaware of results | Independent notification retry |
| Secret leakage | Provider or account compromise | Environment-based secrets and access restrictions |
| Log leakage | Exposure of credentials or personal data | Structured safe logging |
| Worker concurrency | Duplicate financial processing | Database locking and claim mechanisms |
| Malicious rule changes | Unauthorized distribution | Authentication, validation, audit records |

---

# 4. Authentication Security

## 4.1 Password Storage

Passwords must never be stored in plaintext.

The backend must use a suitable password hashing algorithm such as Argon2id or bcrypt.

Password hashing must use:

- A unique salt per password.
- A configurable work factor.
- Secure password verification.
- No reversible password encryption.

The chosen hashing parameters should be appropriate for the deployment environment.

## 4.2 Login Protection

The login endpoint must implement:

- Input validation.
- Rate limiting.
- Generic invalid-credential responses.
- Logging of suspicious login activity.
- Protection against repeated automated login attempts.

The API should avoid revealing whether an email address is registered.

## 4.3 Session and Token Security

The authentication implementation must define:

- Access token lifetime.
- Refresh token behavior, if used.
- Logout and token invalidation.
- Secure storage on the frontend.
- Session expiry.
- Token rotation where appropriate.

For a browser application, secure HTTP-only cookies are a strong option because JavaScript cannot directly read them.

If bearer tokens are used, their storage and lifecycle must be carefully designed to reduce theft through browser vulnerabilities.

## 4.4 Account Recovery

Password reset must use a secure, expiring recovery token.

The recovery mechanism must:

- Avoid revealing whether an account exists.
- Expire reset tokens.
- Prevent token reuse.
- Avoid sending credentials in notifications.

---

# 5. Authorization Security

Authentication identifies a user.

Authorization determines what that user is permitted to access.

## 5.1 Ownership Enforcement

Every user-specific resource must be checked against the authenticated user.

For example:

```text
GET /api/v1/transfers/{transfer_id}
```

The backend must verify that the transfer belongs to the authenticated user.

A UUID is not a substitute for authorization.

## 5.2 IDOR Prevention

An attacker may attempt to access another user's resource by changing an identifier in the request.

Example:

```text
User A requests:
GET /api/v1/transfers/transfer-A
```

Then changes the identifier:

```text
GET /api/v1/transfers/transfer-B
```

If transfer B belongs to User B, PaySplit must deny access.

The same control applies to:

- Accounts.
- Destinations.
- Allocation rules.
- Salary events.
- Distribution cycles.
- Transfers.
- Notifications.
- Audit records.

## 5.3 Administrative Access

The initial project should minimize administrative privileges.

Administrative operations must not be exposed through ordinary user endpoints.

If an administrative interface is added later, it must have separate authorization rules and audit logging.

---

# 6. Financial Integrity Security

Financial integrity is one of the most important security requirements.

## 6.1 Backend-Controlled Allocation

The frontend must not determine the authoritative funded amounts.

The backend must:

1. Retrieve the confirmed salary event.
2. Retrieve active allocation rules.
3. Validate the rules.
4. Snapshot the rules.
5. Calculate requested allocations.
6. Apply priority funding.
7. Persist the allocation plan.
8. Generate transfer instructions.

A modified frontend request must not be able to change the result without valid backend authorization.

## 6.2 Monetary Precision

All financial values must use integer kobo.

Floating-point calculations must not be used for authoritative monetary amounts.

Percentage calculations must use a defined rounding policy.

The allocation engine must preserve financial invariants:

```text
funded_amount <= requested_amount
```

```text
total_funded <= available_amount
```

```text
requested_amount = funded_amount + shortfall_amount
```

## 6.3 Destination Integrity

A user must not be able to change a transfer destination simply by modifying a request body after a distribution cycle has been prepared.

The backend must:

- Validate destination ownership.
- Validate destination status.
- Snapshot destination information.
- Persist the transfer instruction.
- Prevent subsequent destination edits from silently modifying that instruction.

---

# 7. Duplicate Processing Prevention

## 7.1 Salary Event Idempotency

A salary event must have a stable unique identifier.

The database must prevent the same provider event from being credited and distributed twice.

The system should enforce uniqueness at the database level rather than relying exclusively on an application check.

## 7.2 Transfer Idempotency

Each logical transfer must have a stable idempotency key.

The same transfer must retain that key through:

- Initial execution.
- Automatic retries.
- User-requested retries.
- Worker recovery.
- Provider reconciliation.

## 7.3 Concurrent Processing

Two workers must not execute the same logical transfer simultaneously.

The database should support safe work claiming through transactions and row locks.

The transfer state must be validated before a worker starts execution.

## 7.4 Retry Safety

A failed transfer may be retried if the failure is known to be safe to retry.

An uncertain transfer must be reconciled before another execution attempt.

The system must never treat a network timeout as proof that the provider did not execute the transfer.

---

# 8. Provider Security

## 8.1 Provider Credentials

Provider credentials must:

- Be stored outside source code.
- Be loaded from secure environment configuration.
- Never be committed to Git.
- Never be exposed to the frontend.
- Never be printed in application logs.
- Be rotated if compromised.

## 8.2 Provider Response Validation

The backend must validate provider responses.

It should not trust:

- Unrecognized transfer status values.
- Missing provider references.
- Unexpected amount values.
- Responses for unrelated transfer identifiers.
- Inconsistent account information.

## 8.3 Provider Failure Handling

Provider failures must be classified.

Possible categories:

- Temporary failure.
- Permanent failure.
- Authentication failure.
- Validation failure.
- Insufficient funds.
- Rate limit.
- Unknown execution outcome.

Each category must have an appropriate recovery strategy.

---

# 9. Database Security

## 9.1 Database Access

The database must not be directly exposed to the frontend.

Only trusted backend components should access financial records.

## 9.2 SQL Injection Prevention

All database queries must use parameterized statements or safe ORM/query-builder methods.

User-provided values must never be concatenated directly into SQL commands.

## 9.3 Integrity Constraints

The database should enforce:

- Unique salary event references.
- Unique transfer idempotency keys.
- Unique transfer attempt numbers.
- Valid foreign-key relationships.
- Positive salary and transfer amounts.
- Valid financial state transitions where practical.

## 9.4 Financial Record Preservation

Historical financial records should not be silently overwritten.

Corrections must use explicit reversal or adjustment records.

The system must retain enough information to explain past financial operations.

## 9.5 Backup and Recovery

The deployment must have a defined backup strategy.

The initial project should document:

- Database backup method.
- Backup frequency.
- Recovery procedure.
- Data loss limitations of free-tier hosting.
- How restored data will be checked for financial consistency.

---

# 10. API Security

## 10.1 Input Validation

All endpoints must validate incoming data.

Examples:

- Email format.
- Phone number format.
- Account number length.
- Currency.
- Allocation rule type.
- Percentage range.
- Fixed amount.
- Priority.
- Destination ownership.
- Transfer retry eligibility.

## 10.2 Request Limits

The API should impose:

- Request body size limits.
- Rate limits.
- Pagination limits.
- Login attempt limits.
- Appropriate timeouts.

## 10.3 CORS

Cross-origin requests must be restricted to trusted frontend origins.

The backend must not allow arbitrary origins with credentials.

## 10.4 Error Handling

API errors must not expose:

- Stack traces.
- Database credentials.
- SQL statements.
- Provider secrets.
- Internal authentication tokens.
- Other users' financial data.

---

# 11. Notification Security

Notifications may contain sensitive financial information.

PaySplit must:

- Send messages only to verified user contact details.
- Avoid including credentials or authentication tokens.
- Avoid exposing full account numbers unnecessarily.
- Use approved notification provider credentials.
- Record delivery status safely.
- Prevent notification retries from triggering financial execution.

Notification content should be designed to balance usefulness with privacy.

For example, a summary may show the recipient's display name and transfer amount without unnecessarily revealing the full destination account number.

---

# 12. Audit and Monitoring

## 12.1 Audit Events

The system should record significant financial and security events.

Examples:

- Successful login.
- Failed login.
- Destination created.
- Allocation rule changed.
- Salary event received.
- Distribution cycle created.
- Transfer initiated.
- Transfer failed.
- Transfer succeeded.
- Transfer reconciled.
- Distribution finalized.
- Notification failed.

## 12.2 Safe Logging

Logs must not contain:

- Plaintext passwords.
- Access tokens.
- Provider secrets.
- Full payment credentials.
- Sensitive personal data without a clear need.

## 12.3 Monitoring

The system should monitor:

- Repeated authentication failures.
- Duplicate salary events.
- Transfer failures.
- Transfers awaiting reconciliation.
- Stuck distribution cycles.
- Repeated notification failures.
- Unexpected balance discrepancies.

---

# 13. Security Testing

Security controls must be tested rather than assumed.

## 13.1 Authentication Tests

- Invalid login is rejected.
- Password hashes are stored instead of plaintext.
- Expired tokens are rejected.
- Logout invalidates the relevant session.
- Unauthorized requests cannot access private endpoints.

## 13.2 Authorization Tests

- User A cannot access User B's account.
- User A cannot update User B's allocation rules.
- User A cannot retry User B's transfer.
- User A cannot access User B's notification history.

## 13.3 Financial Integrity Tests

- Duplicate salary events are rejected.
- Duplicate transfer instructions are prevented.
- Funded allocations do not exceed available funds.
- Percentage allocations use the full salary amount.
- Priority ordering is respected.
- Transfer retries do not repeat successful transfers.
- Uncertain transfers require reconciliation.
- Notification failures do not initiate financial retries.

## 13.4 Recovery Tests

- Application restart does not lose transfer state.
- Processing workers do not execute the same transfer concurrently.
- A transfer left in PROCESSING is reconciled safely.
- Historical attempt records remain intact.
- Finalized financial records are not recalculated from changed user rules.

---

# 14. Initial Security Scope

The initial project will implement:

- Secure password hashing.
- Authenticated API access.
- User resource ownership checks.
- Backend-controlled allocation.
- Integer monetary representation.
- Database idempotency constraints.
- Transfer state management.
- Safe retry and reconciliation rules.
- Environment-based secrets.
- Safe error responses.
- Financial and audit history.
- Simulated provider failure testing.

The project will not claim production banking security certification, regulatory compliance, or permission to process real customer funds.

---

# 15. Outstanding Security Decisions

Before implementation, the following must be finalized:

1. Cookie-based sessions or bearer-token authentication?
2. Which password hashing algorithm and parameters?
3. How will email and phone verification work?
4. How will the system handle account recovery?
5. What exact provider idempotency guarantees will the simulated adapter implement?
6. What happens when the provider cannot confirm transfer status?
7. Which audit records must be immutable?
8. How will database backups be verified?
9. What security testing is realistic within the seven-day development window?
10. What additional controls would be required before integrating real financial infrastructure?

---

# 16. Conclusion

PaySplit's security design must protect both user information and financial correctness.

Authentication and authorization prevent unauthorized access. Backend-controlled allocation protects the distribution logic. Database constraints and stable identifiers prevent duplicate financial processing. Provider reconciliation protects against uncertain transfer outcomes. Audit records and durable state enable recovery and investigation.

Even though the initial system uses simulated financial infrastructure, these controls establish the foundation for a reliable financial application.

The next design document should define the **Testing and Quality Assurance Strategy (`testing-strategy.md`)**, covering unit tests, integration tests, financial invariant tests, failure simulation, recovery testing, API security testing, and end-to-end acceptance criteria.
