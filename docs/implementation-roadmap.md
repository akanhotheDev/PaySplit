# PaySplit — 6-Day Implementation Roadmap

**Document:** `implementation-roadmap.md`  
**Project:** PaySplit  
**Version:** 1.0  
**Status:** Design and Planning Phase  
**Available Development Time:** 6 Days

---

## 1. Purpose

This document translates the PaySplit design specifications into a practical six-day implementation plan.

The roadmap prioritizes a complete, reliable, and demonstrable salary distribution workflow over excessive features or premature complexity.

The objective is to deliver a working application that allows a user to configure allocation rules, simulate salary receipt, distribute funds according to priority, track transfers, recover from failures, and receive a final summary.

The application will initially use simulated financial infrastructure.

## 2. Delivery Strategy

The project will follow a vertical-slice approach.

Rather than building every frontend feature first, then every backend feature, development will proceed through complete functional layers.

Each stage should produce something testable.

The development priorities are:

1. Financial correctness
2. Complete distribution workflow
3. Durable transaction records
4. Safe transfer execution and recovery
5. User-facing interface
6. Testing and security
7. Deployment and demonstration readiness

The six-day deadline means advanced features must be deferred if they threaten the reliability of the core workflow.

## 3. Minimum Viable Product

The MVP must support:

- User registration and authentication
- Simulated account creation
- Account balance display
- Destination management
- Fixed-amount allocation rules
- Percentage-based allocation rules
- User-defined priority
- Simulated salary receipt
- Allocation based on the full incoming salary
- Partial funding when salary is insufficient
- Simulated transfers
- Transfer and distribution history
- Failed transfer handling
- Safe retry of failed transfers
- Duplicate salary event prevention
- Durable transaction persistence
- Distribution summary
- Email and WhatsApp notification integration or clearly demonstrated simulation
- Basic deployment

The MVP must not claim to support real-money transfers.

## 4. Six-Day Schedule

### Day 1 — Project Foundation and Core Financial Model

**Objective:** Establish the application structure and implement the foundation of financial correctness.

#### Backend
- Initialize Go backend project.
- Establish package and module structure.
- Configure application startup.
- Configure PostgreSQL connectivity.
- Implement database migration setup.
- Define core domain entities.
- Implement monetary representation using integer kobo.
- Define account, destination, allocation rule, salary event, cycle, allocation, and transfer models.

#### Financial Domain
- Implement allocation rule validation.
- Define priority ordering.
- Define percentage calculation from full salary.
- Define partial funding behaviour.
- Define rounding policy.
- Define allocation status values.

#### Testing
- Unit tests for allocation calculations.
- Tests for priority ordering.
- Tests for partial funding.
- Tests proving allocations cannot exceed available salary.

**Day 1 Deliverable:** A tested allocation engine and the initial persistent domain model.

**Exit Criteria:**
- Allocation calculations are deterministic.
- Percentage calculations use the full salary.
- Priority rules work.
- Partial funding is correct.
- Financial values do not rely on floating-point arithmetic.

---

### Day 2 — Database, Authentication, and Core API

**Objective:** Make the financial domain accessible through a secure and persistent backend.

#### Backend
- Implement user registration.
- Implement authentication.
- Implement account creation.
- Implement destination CRUD operations.
- Implement allocation rule CRUD operations.
- Implement user ownership validation.
- Implement database repositories.
- Implement salary event creation.
- Implement distribution cycle creation.

#### API
- Define consistent JSON responses.
- Implement request validation.
- Implement authentication middleware.
- Implement authorization checks.
- Implement error handling.

#### Testing
- Registration and authentication tests.
- Destination CRUD tests.
- Rule CRUD tests.
- User isolation tests.
- Database persistence tests.
- Duplicate salary event tests.

**Day 2 Deliverable:** A working backend API with authentication, account setup, destinations, rules, and persistent salary event creation.

**Exit Criteria:**
- User data is isolated.
- Rules and destinations persist.
- Duplicate salary events are rejected or safely deduplicated.
- Invalid requests cannot modify financial records.

---

### Day 3 — Distribution Orchestration and Transfer Execution

**Objective:** Complete the core salary distribution workflow.

#### Backend
- Implement distribution coordinator.
- Implement rule snapshotting.
- Persist allocation results.
- Persist transfer instructions before execution.
- Implement simulated financial provider.
- Implement transfer execution service.
- Implement transfer attempt records.
- Implement transfer status management.
- Implement failure classification.
- Implement safe retry logic.
- Implement provider status reconciliation for uncertain outcomes.

#### Workflow
- Receive salary event.
- Validate event.
- Create distribution cycle.
- Snapshot rules.
- Calculate allocations.
- Persist allocation results.
- Execute transfers.
- Record transfer outcomes.
- Finalize financial cycle when outcomes are known.

#### Testing
- Successful distribution tests.
- Failed transfer tests.
- Partial allocation tests.
- Retry only failed transfers.
- Idempotency tests.
- Uncertain provider outcome tests.

**Day 3 Deliverable:** A complete backend salary distribution engine using a simulated provider.

**Exit Criteria:**
- One salary event produces one distribution cycle.
- Allocations obey the configured priorities.
- Successful transfers are not repeated.
- Failed transfers can be retried safely.
- Uncertain transfers are reconciled before retry.
- Financial records persist.

---

### Day 4 — Frontend and Complete User Journey

**Objective:** Build a usable interface for the core PaySplit workflow.

#### Frontend
- Initialize React application.
- Implement registration and login screens.
- Implement dashboard.
- Display simulated account balance.
- Implement destination management interface.
- Implement allocation rule management.
- Allow users to set priorities.
- Display fixed and percentage allocations.
- Implement simulated salary input.
- Display distribution processing status.
- Display allocation results.
- Display transfer history.
- Display distribution summary.

#### Integration
- Connect frontend to backend API.
- Implement authentication state.
- Handle API errors.
- Display validation messages.
- Display loading and processing states.
- Prevent repeated user submissions where appropriate.

#### Testing
- Verify complete user journey.
- Verify UI validation.
- Verify API integration.
- Verify history and summary consistency.

**Day 4 Deliverable:** A functional frontend connected to the backend.

**Exit Criteria:**
- A user can configure rules and destinations.
- A user can simulate salary receipt.
- The interface displays the resulting allocations and transfers.
- The user can inspect distribution history.

---

### Day 5 — Recovery, Notifications, Security, and Regression

**Objective:** Strengthen reliability and demonstrate that failure does not corrupt financial processing.

#### Recovery
- Implement recovery worker.
- Recover pending transfer instructions.
- Recover retry-pending transfers.
- Reconcile uncertain transfer outcomes.
- Prevent duplicate worker execution.
- Resume notification delivery independently of financial execution.

#### Notifications
- Implement distribution summary generation.
- Implement email adapter or test adapter.
- Implement WhatsApp adapter or sandbox integration.
- Track notification status.
- Implement notification retry.
- Ensure notification failures do not trigger financial execution.

#### Security
- Review authentication and authorization.
- Review user isolation.
- Validate request handling.
- Review secret management.
- Review API error responses.
- Verify no secrets are committed.

#### Testing
- Crash recovery tests.
- Duplicate processing tests.
- Provider failure injection.
- Notification failure tests.
- Regression test suite.
- Security tests.

**Day 5 Deliverable:** A resilient core system with recovery, notifications, and tested security controls.

**Exit Criteria:**
- Financial operations recover safely.
- Duplicate execution is prevented.
- Notification failures are isolated.
- User ownership checks pass.
- Critical regression tests pass.

---

### Day 6 — Deployment, End-to-End Testing, and Demonstration Preparation

**Objective:** Deliver a stable, deployed, and demonstrable project.

#### Deployment
- Configure frontend hosting.
- Configure backend hosting.
- Configure PostgreSQL.
- Configure environment variables.
- Configure secrets.
- Apply database migrations.
- Deploy application.
- Verify HTTPS.
- Verify API connectivity.
- Verify health checks.

#### Final Testing
- Run backend tests.
- Run frontend tests.
- Run integration tests.
- Run end-to-end tests.
- Verify complete salary distribution.
- Verify partial allocation.
- Verify transfer failure and retry.
- Verify duplicate event prevention.
- Verify restart and recovery.
- Verify distribution history.
- Verify notification summary.

#### Documentation
- Update README.
- Document local setup.
- Document deployment.
- Document simulated financial provider.
- Document known limitations.
- Prepare demonstration steps.
- Capture screenshots or evidence of completed workflows.

#### Final Deliverable
A deployed PaySplit MVP with a complete simulated salary distribution workflow, persistent records, tested failure handling, and demonstration documentation.

**Exit Criteria:**
- Application is accessible.
- Complete user journey works.
- Financial invariants hold.
- Critical failure scenarios pass.
- No known critical defects remain.
- Demonstration is repeatable.

---

## 5. Feature Prioritization

### Priority 1 — Must Deliver

These features are necessary for the project to be considered functional:

- Authentication
- Account creation
- Destinations
- Allocation rules
- Priorities
- Salary event processing
- Allocation engine
- Simulated transfer execution
- Transaction persistence
- Distribution history
- Duplicate prevention
- Basic failure handling
- End-to-end workflow

### Priority 2 — Deliver If Core Is Stable

- Automatic recovery worker
- Provider reconciliation simulation
- Email summary
- WhatsApp sandbox or simulation
- Enhanced dashboard
- Detailed audit history
- Deployment automation

### Priority 3 — Defer If Time Is Limited

- Real bank integration
- Real-money transfers
- Advanced account provisioning
- Complex analytics
- Multiple currencies
- Investment features
- Sophisticated financial reporting
- Advanced notification preferences
- Extensive administrative dashboard
- Production-grade fraud detection

## 6. Scope Control

The six-day deadline requires strict scope control.

If a feature threatens the core workflow, it should be simplified or deferred rather than implemented unsafely.

Examples:

- Use a simulated provider instead of real financial integration.
- Use simple but secure authentication rather than a complex identity platform.
- Use a basic dashboard rather than advanced analytics.
- Use a simple recovery worker rather than a large distributed job system.
- Use a notification adapter interface with a simulation fallback.
- Use one currency initially: NGN.
- Use one account per user initially.

The project should prioritize a correct financial workflow over a large feature list.

## 7. Daily Engineering Discipline

Each day should follow a repeatable process:

1. Review the day's objective.
2. Identify the smallest deliverable.
3. Implement the functionality.
4. Test the functionality.
5. Verify the result through execution.
6. Fix critical defects.
7. Update documentation.
8. Commit stable work.
9. Confirm the next day's dependency.

Avoid postponing testing until the final day.

## 8. Risk Management

| Risk | Mitigation |
|---|---|
| Scope exceeds six days | Prioritize MVP and defer advanced features |
| Incorrect allocation | Unit tests and financial invariants |
| Duplicate transfers | Idempotency and durable transfer identity |
| Provider uncertainty | Reconciliation before retry |
| Database inconsistency | Persistent records and transaction boundaries |
| Deployment delays | Validate hosting early |
| Notification integration delays | Adapter interface and simulation fallback |
| Frontend consumes too much time | Build only essential user journey |
| Recovery complexity | Implement a focused recovery model |
| Insufficient final testing | Reserve Day 6 for regression and demonstration |

## 9. Final Delivery Definition

PaySplit is considered delivered when a user can:

1. Register and sign in.
2. Create a simulated account.
3. Add transfer destinations.
4. Configure fixed and percentage-based allocation rules.
5. Assign priorities.
6. Simulate receiving salary.
7. View calculated allocations.
8. Execute simulated transfers.
9. Inspect transfer history.
10. See partially funded allocations and shortfalls.
11. Recover safely from simulated failures.
12. Receive or view a distribution summary.
13. Repeat the workflow without duplicate financial execution.

The final delivery must demonstrate a working system rather than only a collection of screens or disconnected backend endpoints.

---

**End of Document**
