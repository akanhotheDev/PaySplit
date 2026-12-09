# PaySplit — Deployment and DevOps Design

**Document:** `deployment-design.md`  
**Project:** PaySplit  
**Version:** 1.0  
**Status:** Design Phase

---

## 1. Introduction

This document defines the deployment, infrastructure, environment management, and operational approach for PaySplit.

The goal is to provide a reliable development and demonstration environment while keeping the project within a zero-cost or free-tier budget.

PaySplit will initially operate as a simulated financial platform. Deployment infrastructure must support the application, database, background processing, and notification integrations without implying that the system is ready for real-money financial operations.

The deployment design should be simple enough for a short project timeline but structured to support future improvements.

## 2. Deployment Objectives

The deployment approach must:

1. Support local development and testing.
2. Provide an accessible online demonstration.
3. Minimize infrastructure cost.
4. Separate application configuration from source code.
5. Protect credentials and sensitive configuration.
6. Support database persistence.
7. Allow application updates without unnecessary manual work.
8. Provide basic monitoring and diagnostic information.
9. Support recovery after application restart.
10. Keep simulated financial infrastructure separate from any future real provider.

## 3. Deployment Environments

PaySplit will use three logical environments.

### 3.1 Local Development

The local environment is used for feature development and debugging.

It should include:

- React frontend
- Go backend
- PostgreSQL database
- Simulated financial provider
- Background recovery worker
- Notification adapters or test doubles

Developers should be able to start the application locally and run the complete salary distribution workflow without relying on a real financial provider.

### 3.2 Testing Environment

The testing environment is used for automated integration and end-to-end tests.

It should:

- Use a dedicated test database.
- Use deterministic provider responses.
- Support failure injection.
- Reset test data when necessary.
- Avoid real financial operations.
- Avoid sending actual user notifications during automated tests.

This environment should be isolated from the demonstration environment.

### 3.3 Demonstration Environment

The demonstration environment allows users or assessors to access the deployed application.

It should include:

- Hosted frontend
- Hosted backend API
- Persistent database where supported
- Simulated financial provider
- Background processing
- Basic logs and health checks

The demonstration environment must clearly communicate that financial transactions are simulated.

## 4. Proposed Deployment Architecture

The proposed deployment structure is:

```text
                  User Browser
                       |
                       v
                React Frontend
                       |
                  HTTPS / API
                       |
                       v
                 Go Backend
                       |
         +-------------+-------------+
         |             |             |
         v             v             v
   PostgreSQL     Allocation     Transfer
    Database        Engine        Service
                       |             |
                       |             v
                       |      Provider Adapter
                       |             |
                       |             v
                       |     Simulated Provider
                       |
                       v
                Recovery Worker
                       |
                       v
                Notification Service
                   /         \
                  v           v
                Email      WhatsApp
```

The frontend should communicate with the backend through a documented API.

The backend remains responsible for financial calculations, transfer instructions, state transitions, and execution decisions.

The database stores durable financial and operational records.

## 5. Proposed Hosting Strategy

The project should initially use free-tier hosting services where available.

Potential service categories include:

| Component | Hosting Approach |
|---|---|
| Frontend | Static hosting platform |
| Backend | Free-tier application hosting or container platform |
| Database | Free-tier managed PostgreSQL |
| Source code | GitHub repository |
| CI/CD | GitHub Actions or equivalent |
| Email | Free-tier email integration or test adapter |
| WhatsApp | Sandbox integration or simulated adapter |

Free-tier availability, limits, and service policies may change. The final hosting choices must be verified before deployment.

A free service may suspend inactive applications, limit execution time, restrict database storage, or require a payment method.

The design should therefore avoid depending on continuous uptime for the demonstration.

## 6. Containerization

Docker may be used to standardize the local environment.

A possible development setup includes:

- Frontend container
- Backend container
- PostgreSQL container
- Optional separate worker container

A Docker Compose configuration can start the application components together.

The backend container should:

- Use a reproducible build process.
- Run as a non-root user where practical.
- Receive configuration through environment variables.
- Avoid embedding credentials in the image.
- Expose only the required application port.
- Support graceful shutdown.

Containerization is primarily intended to make local development and deployment reproducible. The final hosting platform may use containers or another deployment mechanism.

## 7. Environment Configuration

The application should use separate configuration for each environment.

Example configuration categories:

```text
APP_ENV
APP_PORT
APP_BASE_URL

DATABASE_URL

AUTH_SECRET
TOKEN_EXPIRY

FINANCIAL_PROVIDER
PROVIDER_MODE

EMAIL_PROVIDER
EMAIL_API_KEY

WHATSAPP_PROVIDER
WHATSAPP_API_KEY

LOG_LEVEL
```

These names are examples and may change during implementation.

### Configuration Rules

- Development, testing, and demonstration environments must have separate configuration.
- Secrets must not be committed to source control.
- Production-like environments must not use development authentication secrets.
- Financial provider mode must be explicitly configured.
- The application should refuse unsafe startup configurations.
- Configuration must be validated during startup.

## 8. Secrets Management

Sensitive values may include:

- Authentication signing keys
- Database credentials
- Email provider credentials
- WhatsApp provider credentials
- External provider API keys

Secrets must be stored in environment configuration or the hosting platform's secret-management facility.

They must not be:

- Hardcoded in application source
- Included in frontend bundles
- Committed to Git
- Printed in application logs
- Exposed in API error responses
- Included in screenshots or public documentation

A local `.env` file may be used for development, but it must be excluded from source control.

A safe `.env.example` file should contain placeholders only.

## 9. Database Deployment

PostgreSQL is the proposed database for PaySplit.

The deployment process must account for:

- Database initialization
- Schema migrations
- Persistent storage
- Connection configuration
- Backup and recovery where supported
- Connection limits
- Application restart behaviour

The application should not assume that database data remains available after a hosting platform recreates a temporary filesystem.

The database must use a persistent managed service or storage configuration appropriate to the environment.

### Migration Strategy

Database changes should be managed through versioned migrations.

The deployment process should:

1. Build the application.
2. Validate the migration files.
3. Apply required migrations.
4. Start or update the application.
5. Verify database connectivity.
6. Verify the health endpoint.

Destructive migrations should not be applied automatically without a deliberate review.

## 10. CI/CD Pipeline

The project should use automated checks before deployment.

A proposed pipeline:

```text
Code Push
    |
    v
Dependency Validation
    |
    v
Formatting and Static Analysis
    |
    v
Unit Tests
    |
    v
Integration Tests
    |
    v
Build Frontend and Backend
    |
    v
Deployment
    |
    v
Health Check
```

### CI Responsibilities

The pipeline should:

- Validate code formatting.
- Run backend unit tests.
- Run frontend tests.
- Run integration tests where practical.
- Build the backend.
- Build the frontend.
- Detect configuration errors.
- Prevent deployment when required checks fail.

Deployment should only occur after the required checks pass.

## 11. Health Checks and Monitoring

PaySplit should expose a health endpoint.

Example:

```http
GET /healthz
```

A healthy response might be:

```json
{
  "status": "healthy"
}
```

The health check should confirm that the application process is running.

A separate readiness check may verify that required dependencies, such as the database, are available.

Monitoring should cover:

- Application startup and shutdown
- Database connection failures
- Distribution processing failures
- Transfer retry activity
- Unresolved provider outcomes
- Recovery worker activity
- Notification failures
- API errors

The initial project may use platform-provided logs and basic health checks rather than a full monitoring stack.

## 12. Logging and Operational Visibility

Logs should provide enough information to diagnose application problems without exposing sensitive data.

Useful log fields include:

- Timestamp
- Log level
- Request or correlation ID
- Distribution cycle ID
- Transfer ID
- Component name
- Operation status
- Error category

Logs should not contain:

- Passwords
- Authentication tokens
- Provider secrets
- Full sensitive account information
- Private notification content

Financial events should be traceable through durable database records and audit events rather than relying only on application logs.

## 13. Background Processing

PaySplit requires background processing for:

- Pending distribution execution
- Transfer retries
- Provider reconciliation
- Recovery after application restart
- Notification delivery
- Notification retries

The deployment must ensure that background processing is not tied exclusively to a single temporary web request.

The worker should retrieve pending work from durable storage.

If the hosting platform does not support a separate continuously running worker on its free tier, the initial deployment may run the worker within the backend process, provided that:

- Work is persisted before execution.
- Startup recovery is supported.
- Duplicate execution is prevented.
- Worker failure does not corrupt financial state.

## 14. Graceful Shutdown and Restart

The backend should support graceful shutdown.

During shutdown, it should:

1. Stop accepting new background work.
2. Allow safe in-progress operations to complete where possible.
3. Persist current operation state.
4. Release database connections and worker resources.
5. Exit without leaving financial work dependent on memory.

After restart, the recovery worker should inspect persisted records and resume safe processing.

Uncertain provider outcomes must be reconciled before retrying.

## 15. Deployment Security

Deployment security requirements include:

- HTTPS for public application access
- Secure authentication configuration
- Restricted database access
- Secret storage outside source control
- Validated environment variables
- Secure CORS configuration
- Appropriate API rate limits
- Non-root container execution where practical
- Dependency updates and vulnerability checks
- No real financial provider credentials in the demo environment

The public demonstration should use synthetic user data and simulated balances.

## 16. Cost Control

The initial deployment must remain within the free-tier target.

Cost-control measures include:

- Choosing free-tier services
- Avoiding unnecessary infrastructure
- Using a simulated provider
- Keeping background processing lightweight
- Limiting stored demonstration data
- Avoiding paid monitoring services
- Using test adapters instead of paid notification APIs where needed

If a service requires payment information or may incur charges, that must be reviewed before use.

Zero-cost deployment is a target, not a guarantee that every third-party service will remain free indefinitely.

## 17. Deployment Procedure

The proposed deployment procedure is:

1. Confirm the application passes automated tests.
2. Review the deployment configuration.
3. Confirm no secrets are committed.
4. Build the frontend and backend.
5. Apply database migrations.
6. Configure environment variables and secrets.
7. Deploy the backend.
8. Deploy the frontend.
9. Verify HTTPS and API connectivity.
10. Verify database connectivity.
11. Verify health and readiness endpoints.
12. Create a demonstration user.
13. Run a simulated salary distribution.
14. Verify allocation and transfer history.
15. Verify notification behaviour.
16. Review logs for errors.
17. Record the deployment version and commit.

## 18. Rollback Strategy

If a deployment introduces a serious defect:

- Revert to a known working application version where supported.
- Avoid destructive database changes.
- Preserve financial transaction records.
- Reconcile any transfer whose provider outcome is uncertain.
- Do not repeat successful transfers during rollback or recovery.
- Verify the health endpoint and distribution history after rollback.

Application rollback must not reverse or duplicate financial operations already confirmed by the provider.

## 19. Deployment Acceptance Criteria

The deployment is considered ready for demonstration when:

- The frontend is accessible through HTTPS.
- The backend API is reachable.
- Database records persist across application restarts.
- A user can register and configure allocation rules.
- A simulated salary event can be processed.
- Transfer results are stored durably.
- Failed operations can be recovered safely.
- Notifications are generated or simulated correctly.
- Health checks work.
- Secrets are not exposed in the repository or frontend.
- The deployed application clearly identifies simulated financial functionality.
- The hosting approach meets the project's zero-cost target or any required exceptions are documented.

## 20. Open Deployment Decisions

The following decisions remain to be finalized:

- Exact frontend hosting platform
- Exact backend hosting platform
- Managed PostgreSQL provider
- Whether the worker runs separately or within the backend
- CI/CD deployment mechanism
- Email provider or simulation approach
- WhatsApp sandbox or simulation approach
- Database backup and restore approach
- Hosting platform sleep and restart behaviour
- Free-tier limitations and required workarounds

These choices should be made after the architecture and implementation stack are finalized.

---

**End of Document**
