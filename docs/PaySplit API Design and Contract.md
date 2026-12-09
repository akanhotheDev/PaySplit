# PaySplit — API Design and Contract

**Document:** API Design and Contract  
**Project:** PaySplit  
**Version:** 1.0  
**Status:** Proposed Design  
**API Style:** REST  
**Base Path:** `/api/v1`  
**Currency:** NGN

---

# 1. Introduction

## 1.1 Purpose

This document defines the API contract between the PaySplit frontend and backend.

It specifies the endpoints, HTTP methods, request structures, response structures, authentication requirements, validation rules, and error handling conventions.

The API must support the complete user journey:

1. Register and authenticate.
2. View simulated account information.
3. Manage transfer destinations.
4. Create and manage allocation rules.
5. Simulate incoming salary deposits.
6. View salary distribution results.
7. Inspect individual transfers.
8. Retry eligible failed transfers.
9. View transaction history.
10. Receive and inspect notification status.

## 1.2 API Principles

The API follows these principles:

- Financial calculations happen on the backend.
- The frontend cannot directly execute provider transfers.
- All private resources require authentication.
- Financial amounts are represented in integer kobo.
- Requests and responses use JSON.
- Financial operations must be idempotent where appropriate.
- Errors must have consistent response formats.
- The API must not expose internal provider credentials.
- A successful HTTP response does not automatically mean a financial transfer succeeded.

---

# 2. API Conventions

## 2.1 Base URL

Local development:

```text
http://localhost:8080/api/v1
```

Deployed application:

```text
https://api.paysplit.example/api/v1
```

The deployed hostname is illustrative and must be replaced with the actual hosting address.

## 2.2 Content Type

Requests containing JSON must use:

```http
Content-Type: application/json
```

Responses will use:

```http
Content-Type: application/json
```

## 2.3 Authentication

Private endpoints require an authenticated user.

Proposed initial authentication approach:

```http
Authorization: Bearer <access_token>
```

The backend must derive the authenticated user from the token rather than trusting a user ID supplied in the request body.

The exact token/session implementation will be finalized during security design.

## 2.4 Monetary Representation

All API monetary values use integer kobo.

Example:

```json
{
  "amount_kobo": 10000000,
  "currency": "NGN"
}
```

This represents ₦100,000.

The frontend may display the value as naira, but must not send floating-point amounts as the authoritative financial input.

---

# 3. Standard Response Format

## 3.1 Successful Response

```json
{
  "success": true,
  "data": {
    "id": "resource-id"
  },
  "message": "Operation completed successfully"
}
```

## 3.2 Error Response

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "The request contains invalid data",
    "details": {
      "amount_kobo": "Must be greater than zero"
    }
  }
}
```

## 3.3 Error Principles

The API must:

- Use consistent error codes.
- Provide useful but safe error messages.
- Avoid exposing database internals.
- Avoid exposing stack traces.
- Avoid revealing whether another user's private resource exists.
- Distinguish validation failures from financial execution failures.

---

# 4. Authentication Endpoints

## 4.1 Register User

**Endpoint**

```http
POST /api/v1/auth/register
```

**Purpose**

Create a new PaySplit user.

**Request**

```json
{
  "full_name": "Akanho Yusuf",
  "email": "user@example.com",
  "phone_number": "+2348000000000",
  "password": "StrongPassword123!"
}
```

**Response — 201 Created**

```json
{
  "success": true,
  "data": {
    "user": {
      "id": "user-uuid",
      "full_name": "Akanho Yusuf",
      "email": "user@example.com",
      "status": "ACTIVE"
    }
  },
  "message": "Account created successfully"
}
```

**Validation**

- Full name is required.
- Email must be valid and unique.
- Password must meet security requirements.
- Phone number must be valid if provided.

The password must never appear in the response.

## 4.2 Login

**Endpoint**

```http
POST /api/v1/auth/login
```

**Request**

```json
{
  "email": "user@example.com",
  "password": "StrongPassword123!"
}
```

**Response — 200 OK**

```json
{
  "success": true,
  "data": {
    "access_token": "example-token",
    "token_type": "Bearer",
    "expires_in": 900,
    "user": {
      "id": "user-uuid",
      "full_name": "Akanho Yusuf",
      "email": "user@example.com"
    }
  }
}
```

The token shown here is illustrative.

## 4.3 Get Current User

**Endpoint**

```http
GET /api/v1/auth/me
```

**Authentication**

Required.

**Response — 200 OK**

```json
{
  "success": true,
  "data": {
    "id": "user-uuid",
    "full_name": "Akanho Yusuf",
    "email": "user@example.com",
    "status": "ACTIVE"
  }
}
```

## 4.4 Logout

**Endpoint**

```http
POST /api/v1/auth/logout
```

**Authentication**

Required.

**Purpose**

Invalidate the current session or refresh token, depending on the selected authentication design.

---

# 5. Account Endpoints

## 5.1 Get Account

**Endpoint**

```http
GET /api/v1/account
```

**Authentication**

Required.

**Response — 200 OK**

```json
{
  "success": true,
  "data": {
    "account_id": "account-uuid",
    "account_number": "0123456789",
    "currency": "NGN",
    "balance_kobo": 60000000,
    "status": "ACTIVE"
  }
}
```

The account number and balance are simulated in the initial project.

## 5.2 Get Account Balance

**Endpoint**

```http
GET /api/v1/account/balance
```

**Response — 200 OK**

```json
{
  "success": true,
  "data": {
    "balance_kobo": 60000000,
    "currency": "NGN",
    "as_of": "2026-12-09T12:00:00Z"
  }
}
```

The balance must come from the authoritative financial model rather than a frontend calculation.

---

# 6. Destination Endpoints

## 6.1 Create Destination

**Endpoint**

```http
POST /api/v1/destinations
```

**Request**

```json
{
  "display_name": "Mother",
  "account_number": "0123456789",
  "bank_code": "SIM001",
  "destination_type": "SIMULATED_BANK_ACCOUNT",
  "currency": "NGN"
}
```

**Response — 201 Created**

```json
{
  "success": true,
  "data": {
    "id": "destination-uuid",
    "display_name": "Mother",
    "account_number": "0123456789",
    "bank_code": "SIM001",
    "status": "ACTIVE"
  }
}
```

## 6.2 List Destinations

**Endpoint**

```http
GET /api/v1/destinations
```

**Response — 200 OK**

```json
{
  "success": true,
  "data": [
    {
      "id": "destination-uuid",
      "display_name": "Mother",
      "account_number": "0123456789",
      "bank_code": "SIM001",
      "status": "ACTIVE"
    }
  ]
}
```

## 6.3 Get Destination

**Endpoint**

```http
GET /api/v1/destinations/{destination_id}
```

## 6.4 Update Destination

**Endpoint**

```http
PATCH /api/v1/destinations/{destination_id}
```

**Request**

```json
{
  "display_name": "Mother's Account"
}
```

The endpoint must not modify destination details already snapshotted into an existing transfer.

## 6.5 Deactivate Destination

**Endpoint**

```http
PATCH /api/v1/destinations/{destination_id}/deactivate
```

**Response**

```json
{
  "success": true,
  "message": "Destination deactivated successfully"
}
```

A destination referenced by historical transactions must remain available in historical snapshots.

---

# 7. Allocation Rule Endpoints

## 7.1 Create Allocation Rule

**Endpoint**

```http
POST /api/v1/allocation-rules
```

**Fixed Rule Request**

```json
{
  "rule_name": "Mother",
  "destination_id": "destination-uuid",
  "rule_type": "FIXED",
  "amount_kobo": 10000000,
  "priority": 1
}
```

This represents a fixed allocation of ₦100,000.

**Percentage Rule Request**

```json
{
  "rule_name": "Savings",
  "destination_id": "destination-uuid",
  "rule_type": "PERCENTAGE",
  "percentage_bps": 1000,
  "priority": 2
}
```

This represents 10% of the full incoming salary.

**Response — 201 Created**

```json
{
  "success": true,
  "data": {
    "id": "rule-uuid",
    "rule_name": "Mother",
    "rule_type": "FIXED",
    "amount_kobo": 10000000,
    "priority": 1,
    "status": "ACTIVE"
  }
}
```

## 7.2 List Allocation Rules

**Endpoint**

```http
GET /api/v1/allocation-rules
```

**Response**

```json
{
  "success": true,
  "data": [
    {
      "id": "rule-uuid-1",
      "rule_name": "Mother",
      "rule_type": "FIXED",
      "amount_kobo": 10000000,
      "priority": 1,
      "status": "ACTIVE"
    },
    {
      "id": "rule-uuid-2",
      "rule_name": "Savings",
      "rule_type": "PERCENTAGE",
      "percentage_bps": 1000,
      "priority": 2,
      "status": "ACTIVE"
    }
  ]
}
```

## 7.3 Get Allocation Rule

**Endpoint**

```http
GET /api/v1/allocation-rules/{rule_id}
```

## 7.4 Update Allocation Rule

**Endpoint**

```http
PATCH /api/v1/allocation-rules/{rule_id}
```

**Request**

```json
{
  "amount_kobo": 12000000,
  "priority": 1
}
```

The backend must validate the updated rule.

## 7.5 Deactivate Allocation Rule

**Endpoint**

```http
PATCH /api/v1/allocation-rules/{rule_id}/deactivate
```

Inactive rules are excluded from future distribution cycles.

---

# 8. Salary Event Endpoints

## 8.1 Simulate Salary Deposit

**Endpoint**

```http
POST /api/v1/salary-events/simulate
```

**Purpose**

Simulate an incoming salary deposit for development and demonstration.

**Request**

```json
{
  "amount_kobo": 60000000,
  "source_reference": "SALARY-2026-12-001"
}
```

**Response — 202 Accepted**

```json
{
  "success": true,
  "data": {
    "salary_event_id": "salary-event-uuid",
    "distribution_cycle_id": "cycle-uuid",
    "amount_kobo": 60000000,
    "currency": "NGN",
    "status": "RECEIVED"
  },
  "message": "Salary event accepted for processing"
}
```

The endpoint should return the created event and cycle identifiers.

The cycle may still be processing when the request returns.

## 8.2 Get Salary Event

**Endpoint**

```http
GET /api/v1/salary-events/{salary_event_id}
```

## 8.3 List Salary Events

**Endpoint**

```http
GET /api/v1/salary-events
```

Supports pagination and chronological ordering.

---

# 9. Distribution Cycle Endpoints

## 9.1 Get Distribution Cycle

**Endpoint**

```http
GET /api/v1/distribution-cycles/{cycle_id}
```

**Response**

```json
{
  "success": true,
  "data": {
    "id": "cycle-uuid",
    "salary_amount_kobo": 60000000,
    "requested_amount_kobo": 70000000,
    "funded_amount_kobo": 60000000,
    "shortfall_amount_kobo": 10000000,
    "remaining_amount_kobo": 0,
    "status": "FINALIZED",
    "financial_status": "PARTIALLY_DISTRIBUTED",
    "created_at": "2026-12-09T12:00:00Z",
    "finalized_at": "2026-12-09T12:00:05Z"
  }
}
```

## 9.2 Get Distribution Summary

**Endpoint**

```http
GET /api/v1/distribution-cycles/{cycle_id}/summary
```

**Response**

```json
{
  "success": true,
  "data": {
    "cycle_id": "cycle-uuid",
    "salary_amount_kobo": 60000000,
    "requested_amount_kobo": 70000000,
    "funded_amount_kobo": 60000000,
    "successful_transfers_kobo": 50000000,
    "pending_transfers_kobo": 0,
    "failed_transfers_kobo": 10000000,
    "shortfall_amount_kobo": 0,
    "remaining_amount_kobo": 0,
    "financial_status": "PARTIALLY_DISTRIBUTED",
    "notification_status": "PENDING"
  }
}
```

This summary distinguishes allocation shortfall from transfer failure.

A cycle may have enough funds to satisfy its allocation plan while still having a failed transfer.

## 9.3 List Distribution Cycles

**Endpoint**

```http
GET /api/v1/distribution-cycles
```

Supports:

- Pagination.
- Date filtering.
- Status filtering.
- Chronological ordering.

---

# 10. Transfer Endpoints

## 10.1 Get Transfer

**Endpoint**

```http
GET /api/v1/transfers/{transfer_id}
```

**Response**

```json
{
  "success": true,
  "data": {
    "id": "transfer-uuid",
    "cycle_id": "cycle-uuid",
    "destination_name": "Mother",
    "destination_account": "0123456789",
    "amount_kobo": 10000000,
    "currency": "NGN",
    "status": "FAILED",
    "attempt_count": 1,
    "provider_reference": null
  }
}
```

## 10.2 List Transfers

**Endpoint**

```http
GET /api/v1/transfers
```

Supports:

- Pagination.
- Status filtering.
- Distribution cycle filtering.
- Date filtering.

## 10.3 Get Transfer Attempts

**Endpoint**

```http
GET /api/v1/transfers/{transfer_id}/attempts
```

**Response**

```json
{
  "success": true,
  "data": [
    {
      "attempt_number": 1,
      "status": "FAILED",
      "failure_code": "TEMPORARY_PROVIDER_ERROR",
      "started_at": "2026-12-09T12:00:00Z",
      "completed_at": "2026-12-09T12:00:01Z"
    }
  ]
}
```

---

# 11. Retry Endpoints

## 11.1 Retry Failed Transfer

**Endpoint**

```http
POST /api/v1/transfers/{transfer_id}/retry
```

**Purpose**

Request a retry for an eligible failed transfer.

**Request**

```json
{
  "reason": "User requested retry"
}
```

**Response — 202 Accepted**

```json
{
  "success": true,
  "data": {
    "transfer_id": "transfer-uuid",
    "status": "RETRY_PENDING"
  },
  "message": "Transfer retry accepted"
}
```

## 11.2 Retry Rules

The backend must:

- Verify transfer ownership.
- Verify that the transfer is eligible for retry.
- Prevent simultaneous duplicate retry requests.
- Preserve previous attempt records.
- Reuse the same logical transfer identity.
- Confirm that the previous outcome is known before retrying.
- Never blindly retry an uncertain provider outcome.

If the provider may already have executed the transfer, the API must initiate reconciliation rather than a new transfer attempt.

---

# 12. Notification Endpoints

## 12.1 List Notifications

**Endpoint**

```http
GET /api/v1/notifications
```

## 12.2 Get Notification

**Endpoint**

```http
GET /api/v1/notifications/{notification_id}
```

## 12.3 Retry Notification

**Endpoint**

```http
POST /api/v1/notifications/{notification_id}/retry
```

Notification retries must not initiate financial execution.

---

# 13. Audit Endpoints

## 13.1 Get User Audit History

**Endpoint**

```http
GET /api/v1/audit-events
```

**Purpose**

Retrieve authorized historical activity records.

Users should see relevant financial activity, but internal diagnostic events and sensitive provider information should not be exposed indiscriminately.

---

# 14. HTTP Status Codes

| Status | Meaning | Example |
|---|---|---|
| 200 | OK | Read or update completed |
| 201 | Created | New destination or rule |
| 202 | Accepted | Salary event or retry queued |
| 204 | No Content | Successful operation without body |
| 400 | Bad Request | Malformed JSON |
| 401 | Unauthorized | Missing or invalid authentication |
| 403 | Forbidden | Authenticated user lacks permission |
| 404 | Not Found | Resource unavailable |
| 409 | Conflict | Duplicate event or invalid state transition |
| 422 | Unprocessable Entity | Business validation failure |
| 429 | Too Many Requests | Rate limit exceeded |
| 500 | Internal Server Error | Unexpected application error |
| 503 | Service Unavailable | Provider or service unavailable |

A financial transfer failure should be represented in the transfer's persisted status.

It must not be confused with a failed API request that prevented a transfer from being created.

---

# 15. Error Codes

| Error Code | Meaning |
|---|---|
| VALIDATION_ERROR | Invalid request data |
| AUTHENTICATION_REQUIRED | Authentication missing |
| INVALID_CREDENTIALS | Login failed |
| RESOURCE_NOT_FOUND | Resource unavailable |
| RESOURCE_FORBIDDEN | Resource access denied |
| DUPLICATE_SALARY_EVENT | Salary event already processed |
| INSUFFICIENT_BALANCE | Funds unavailable |
| DESTINATION_INVALID | Destination invalid |
| RULE_INVALID | Allocation rule invalid |
| TRANSFER_NOT_RETRYABLE | Transfer cannot be retried |
| TRANSFER_RECONCILIATION_REQUIRED | Outcome must be reconciled |
| DISTRIBUTION_IN_PROGRESS | Cycle still processing |
| IDEMPOTENCY_CONFLICT | Same key used with different request |
| PROVIDER_UNAVAILABLE | Financial provider unavailable |
| INTERNAL_ERROR | Unexpected application error |

---

# 16. Idempotency Contract

## 16.1 Salary Event Idempotency

A salary event must have a stable provider event ID.

Repeated requests containing the same event ID must not create multiple salary credits or distribution cycles.

For simulated salary deposits, the backend should generate or accept a unique simulation reference.

## 16.2 Transfer Idempotency

Each logical transfer has a stable idempotency key.

The same transfer must preserve its identity through retries and recovery.

## 16.3 API Request Idempotency

For financial operations that may be retried by clients, the API may support:

```http
Idempotency-Key: unique-client-generated-key
```

The backend should store the key, the operation identity, and the resulting response or resource reference.

If the same key is reused with a different request body, the backend must reject it with an idempotency conflict.

This is especially important when the client loses its connection after submitting a salary simulation request.

---

# 17. API Security Requirements

- All private endpoints require authentication.
- User ownership must be checked for every resource.
- Financial execution endpoints must never be exposed without authorization.
- Request bodies must be validated.
- Request sizes must be limited.
- API rate limits should protect login and financial simulation endpoints.
- Tokens and credentials must not appear in logs.
- HTTPS must be used in deployment.
- Sensitive provider responses must be filtered before returning to clients.
- The backend must not trust frontend-calculated amounts or transfer statuses.

---

# 18. API Endpoint Summary

| Method | Endpoint | Purpose |
|---|---|---|
| POST | `/auth/register` | Register user |
| POST | `/auth/login` | Login |
| GET | `/auth/me` | Current user |
| POST | `/auth/logout` | Logout |
| GET | `/account` | Account overview |
| GET | `/account/balance` | Balance |
| POST | `/destinations` | Create destination |
| GET | `/destinations` | List destinations |
| GET | `/destinations/{id}` | Get destination |
| PATCH | `/destinations/{id}` | Update destination |
| PATCH | `/destinations/{id}/deactivate` | Deactivate destination |
| POST | `/allocation-rules` | Create rule |
| GET | `/allocation-rules` | List rules |
| GET | `/allocation-rules/{id}` | Get rule |
| PATCH | `/allocation-rules/{id}` | Update rule |
| PATCH | `/allocation-rules/{id}/deactivate` | Deactivate rule |
| POST | `/salary-events/simulate` | Simulate salary |
| GET | `/salary-events` | List salary events |
| GET | `/salary-events/{id}` | Get salary event |
| GET | `/distribution-cycles` | List cycles |
| GET | `/distribution-cycles/{id}` | Get cycle |
| GET | `/distribution-cycles/{id}/summary` | Distribution summary |
| GET | `/transfers` | List transfers |
| GET | `/transfers/{id}` | Get transfer |
| GET | `/transfers/{id}/attempts` | Transfer attempt history |
| POST | `/transfers/{id}/retry` | Retry eligible transfer |
| GET | `/notifications` | List notifications |
| GET | `/notifications/{id}` | Get notification |
| POST | `/notifications/{id}/retry` | Retry notification |
| GET | `/audit-events` | Activity history |

---

# 19. Conclusion

The PaySplit API provides a controlled interface between the frontend and backend.

It exposes account information, allocation configuration, salary simulation, distribution results, transfer history, and retry operations without allowing the frontend to independently control financial execution.

The API design supports authenticated access, consistent error handling, durable financial processing, idempotency, and safe recovery.

The next design document should define the **Security and Threat Model (`security-design.md`)**, covering authentication, authorization, financial abuse scenarios, duplicate processing, API security, provider integration, secrets, and auditability.
