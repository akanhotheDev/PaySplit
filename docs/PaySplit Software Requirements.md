# PaySplit
## Software Requirements Specification (SRS)

**Project:** PaySplit  
**Document:** Software Requirements Specification  
**Version:** 1.0  
**Project Duration:** 7 Days  
**Platform:** Web Application  
**Deployment:** Free-tier hosting  
**Financial Environment:** Sandbox or simulated financial infrastructure  

---

## 1. Introduction

### 1.1 Purpose

PaySplit is a web-based financial automation application designed to help users automatically distribute incoming salary payments among multiple financial destinations according to predefined rules.

The purpose of the system is to eliminate the need for users to manually perform repetitive financial transfers after receiving their salary.

This document defines the functional requirements, business constraints, system behaviour, and quality requirements that will guide the design and implementation of PaySplit.

### 1.2 Problem Statement

Many individuals receive their income into a single bank account but need to distribute it across multiple financial obligations.

These obligations may include:
- Personal savings.
- Family support.
- Bills and expenses.
- Transfers to other individuals.
- Investments or other financial destinations.

Currently, users may need to calculate these allocations manually and initiate multiple transfers themselves.

This process can be repetitive, time-consuming, and susceptible to calculation errors or forgotten payments.

PaySplit aims to automate this process through configurable financial distribution rules.

### 1.3 Proposed Solution

PaySplit will provide users with an account-based financial management interface where they can:

1. Create an account.
2. Access their PaySplit financial account.
3. Configure income distribution rules.
4. Receive or simulate incoming salary payments.
5. Automatically calculate the required allocations.
6. Execute or simulate the resulting transfers.
7. Track their remaining balance.
8. View the complete history of financial activities.

The system will be designed with a financial integration layer that can support a real provider in the future.

For the current project, the financial infrastructure will operate through a sandbox or simulated provider.

---

## 2. Project Objectives

The project aims to:

1. Develop a complete full-stack financial automation application.
2. Implement a reliable income distribution algorithm.
3. Provide a user-friendly financial dashboard.
4. Support percentage-based and fixed-amount allocation rules.
5. Automatically process incoming salary events.
6. Prevent duplicate salary distribution.
7. Maintain accurate financial transaction records.
8. Demonstrate safe handling of financial operations.
9. Deploy the complete application using free-tier infrastructure.
10. Establish an architecture that can later support real financial provider integration.

---

## 3. Scope

### 3.1 Features Included

The initial release will include:

- User registration and authentication.
- User dashboard.
- Simulated PaySplit account provisioning.
- Account number display.
- Account balance management.
- Financial destination management.
- Salary distribution rule configuration.
- Percentage-based allocation.
- Fixed-amount allocation.
- Incoming salary simulation.
- Automatic allocation calculation.
- Automated simulated transfers.
- Transaction history.
- Allocation execution status.
- Basic transfer failure handling.
- Rule modification and deactivation.
- Financial operation audit records.

### 3.2 Features Excluded

The following are outside the scope of the seven-day release:

- Real bank account connectivity.
- Real-money transfers.
- Production financial account provisioning.
- Lending and credit facilities.
- Investment execution.
- Foreign currency exchange.
- Cryptocurrency transactions.
- Advanced fraud detection.
- Regulatory licensing.
- Production-grade financial reconciliation with external banks.

These exclusions do not prevent the architecture from supporting future extensions.

---

## 4. User Roles

### 4.1 Registered User

A registered user is the primary customer of PaySplit.

The user can:

- Register and log in.
- View their financial account.
- View account balance.
- Create financial destinations.
- Configure distribution rules.
- Enable or disable rules.
- Simulate salary deposits.
- View allocation results.
- View transfer records.
- Review previous salary distribution cycles.

### 4.2 System

The system represents PaySplit's backend processing components.

The system can:

- Receive incoming payment events.
- Validate incoming payment records.
- Identify qualifying salary deposits.
- Retrieve applicable allocation rules.
- Calculate allocations.
- Execute transfers through the financial provider interface.
- Record transaction results.
- Handle failures.
- Prevent duplicate processing.

Administrative functions will be limited to what is necessary for the project.

---

## 5. Functional Requirements

### FR-01: User Registration

The system shall allow a new user to create an account using valid registration information.

The system shall prevent duplicate accounts using the same unique email address.

### FR-02: User Authentication

The system shall authenticate registered users before granting access to protected financial information.

Users shall only access their own account, destinations, rules, and transaction history.

### FR-03: Financial Account Provisioning

The system shall provision a simulated or sandbox financial account for each eligible registered user.

The account shall have a unique account identifier and account number.

The system shall associate the financial account with its owner.

### FR-04: Account Balance

The system shall maintain an account balance representing the available funds in the simulated financial environment.

The balance shall be updated according to successful financial operations.

### FR-05: Destination Management

The system shall allow users to create and manage financial destinations.

Destinations may represent:

- Personal savings.
- Another PaySplit account.
- An external bank beneficiary represented within the simulated environment.

Each destination shall have a unique identifier and associated details.

### FR-06: Distribution Rule Configuration

The system shall allow users to create income distribution rules.

A rule shall contain:

- Rule identifier.
- Owner.
- Destination.
- Allocation type.
- Allocation value.
- Priority.
- Active or inactive status.

The system shall support percentage-based and fixed-amount rules.

### FR-07: Incoming Salary Processing

The system shall support incoming salary events through a simulated deposit mechanism or sandbox integration.

Each incoming salary event shall contain:

- Unique transaction identifier.
- Account identifier.
- Amount.
- Currency.
- Transaction timestamp.
- Processing status.

### FR-08: Allocation Calculation

When a qualifying salary deposit is received, the system shall calculate the distribution using the user's applicable rules.

The calculation shall be performed using the actual available salary amount rather than assuming that every salary is identical.

### FR-09: Automated Transfer Execution

The system shall initiate the required transfers through the financial execution layer.

The execution layer shall return a result indicating whether each transfer succeeded, failed, or remains pending.

### FR-10: Transaction History

The system shall maintain a record of financial activities.

Users shall be able to view:

- Incoming salary payments.
- Distribution cycles.
- Individual allocations.
- Transfers.
- Transaction amounts.
- Destinations.
- Execution status.
- Transaction timestamps.

### FR-11: Rule Modification

Users shall be able to modify or deactivate their distribution rules.

The system shall apply the appropriate rule version to each distribution cycle.

Changes to rules shall not silently alter the allocation instructions of an already executing cycle.

### FR-12: Duplicate Processing Prevention

The system shall prevent the same incoming salary event from initiating multiple distribution cycles.

Repeated delivery of an identical event shall not result in duplicate transfers.

### FR-13: Failure Handling

The system shall record unsuccessful transfers.

The system shall not treat a failed transfer as a completed financial operation.

The system shall support safe retry handling without duplicating successful transfers.

### FR-14: Financial Operation Auditability

The system shall retain records of the operations used to calculate and execute a distribution.

A completed distribution shall be traceable to:

- Its incoming salary event.
- The applicable rule configuration.
- The calculated allocation plan.
- The resulting transfer operations.

---

## 6. Business Constraints

### BR-01: Currency

The initial system shall operate using Nigerian Naira (NGN).

### BR-02: Financial Precision

All monetary calculations shall use an integer representation of the currency's smallest unit or another explicitly defined exact monetary representation.

Floating-point arithmetic shall not be used for financial allocation calculations.

### BR-03: Allocation Validity

The system shall not execute an allocation plan that exceeds the available distributable funds.

### BR-04: Remaining Balance

Any funds not allocated by the user's rules shall remain in the user's main PaySplit account.

### BR-05: Rule Consistency

The system shall use a consistent set of active rules for each distribution cycle.

### BR-06: Transfer Integrity

A transfer shall not be recorded as successful until the financial execution layer confirms success.

### BR-07: Financial Isolation

One user's financial operations shall not affect another user's account or allocation records.

### BR-08: Execution Safety

A distribution cycle shall not execute the same transfer more than once because of repeated events, application restarts, or retry attempts.

---

## 7. Non-Functional Requirements

### NFR-01: Security

The system shall protect user authentication information and financial records.

Passwords shall be stored using secure password hashing.

Protected API operations shall require authentication and authorization.

### NFR-02: Reliability

The system shall preserve financial operation records across application restarts.

Incomplete processing shall be recoverable without creating duplicate transfers.

### NFR-03: Correctness

Allocation calculations shall produce consistent results for the same input salary and rule configuration.

### NFR-04: Usability

The application shall provide an understandable dashboard showing the user's account balance, destinations, rules, and financial activity.

### NFR-05: Maintainability

The application shall separate business logic, financial execution, persistence, API handling, and presentation.

### NFR-06: Testability

The allocation engine and financial processing logic shall be testable independently of the frontend and external financial provider.

### NFR-07: Deployment

The application shall be deployable using free-tier hosting and database infrastructure, subject to provider limits and availability.

### NFR-08: Integration Independence

The core allocation logic shall not depend on the specific financial provider used to execute transfers.

---

## 8. System Acceptance Criteria

The application shall be considered functionally complete when:

1. A user can register and log in.
2. A financial account is provisioned for the user.
3. The user can configure multiple destinations.
4. The user can create percentage and fixed-amount rules.
5. The user can simulate an incoming salary.
6. The system calculates the correct distribution.
7. The system executes the distribution through the financial execution layer.
8. The account balance reflects successful financial operations.
9. The transaction history reflects the complete distribution.
10. Repeated salary events do not create duplicate transfers.
11. Failed transfers are recorded correctly.
12. The frontend communicates successfully with the backend.
13. The complete application is accessible through its deployed URL.
14. The system can demonstrate a complete salary distribution cycle without manual intervention in the allocation process.

---

## 9. Project Constraints

- Development duration: Seven days.
- Budget: Zero-cost target.
- Deployment: Free-tier infrastructure.
- Financial integration: Sandbox or simulated provider.
- Implementation: Full-stack application.
- Design and algorithm specification must precede implementation.

---

## 10. Future Extensions

The architecture may later support:

- Real financial account provisioning.
- Production payment provider integrations.
- Bank transaction monitoring.
- Multiple currencies.
- Scheduled recurring payments.
- Advanced allocation priorities.
- User approval workflows.
- Financial analytics.
- Savings goals.
- More sophisticated financial automation.

These features are not required for the initial release.

---

**End of Specification — Version 1.0**
