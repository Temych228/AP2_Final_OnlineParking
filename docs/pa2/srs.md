# Software Requirements Specification - Online Parking Platform

Format: each requirement starts a line with its ID, then (priority, status). Priority: MoSCoW.
Status: **Existing** = described in the prior-work README, to be covered by acceptance tests (VERIFY in code);
**New** = to be implemented in this course.
Acceptance criteria (AC) are verifiable; tests must mention the requirement ID (e.g. `// Covers: FR-15`).
Quality guidance: ISO/IEC/IEEE 29148 (necessary, unambiguous, singular, feasible, verifiable).

## 0. Status from the code audit
The audit was done by an AI assistant over the repository (evidence in `docs/pa2/audit-summary.md`); the team must spot-check it.

| Status | Requirements |
|---|---|
| Implemented | FR-01, FR-02, FR-03, FR-05, FR-07, FR-08, FR-09, FR-10, FR-11, FR-12, FR-13 |
| Partial | FR-04 (no reset email is sent), FR-06 (no admin check), FR-14 (no password-reset email), FR-15 (DB constraint exists, spot reserve not atomic) |
| Missing | FR-16, FR-17, FR-18, FR-20 |

## 1. Functional requirements

### Accounts and security
- FR-01 (Must, Existing): A visitor shall be able to register with email and password.
  AC: registration with a valid payload returns success; duplicate email is rejected.
- FR-02 (Must, Existing): A registered user shall be able to log in and receive an access token (15 min) and a refresh token (30 days).
  AC: token lifetimes match configuration; an expired access token is rejected; refresh returns a new access token.
- FR-03 (Should, Existing): The system shall verify a user's email through a tokenised link.
  AC: a valid link marks the email verified; an expired or reused link is rejected.
- FR-04 (Should, Existing): A user shall be able to reset a forgotten password through an emailed token.
  AC: reset with a valid token succeeds once; the old password stops working.
- FR-05 (Should, Existing): A user shall be able to log out and revoke all sessions.
  AC: after revoke-all, previously issued refresh tokens are rejected.

### Parking
- FR-06 (Must, Existing): An administrator shall be able to create parking lots, spots and tariffs.
  AC: created entities are retrievable; a non-admin gets a rejection (see FR-20).
- FR-07 (Must, Existing): A user shall be able to list parking lots and the spots of a lot with their status.
  AC: list contains all created lots; spot status reflects reservations.
- FR-08 (Must, Existing): The system shall calculate the price for a given duration from the lot's tariff.
  AC: for 3 sample tariffs and durations the calculated price equals the hand-computed value.

### Booking
- FR-09 (Must, Existing): A user shall be able to book a specific spot for a time interval.
  AC: a booking is created in state pending; end time earlier than start time is rejected.
- FR-10 (Must, Existing): A user shall be able to request a quick booking (parking, vehicle plate, duration in hours) where the system assigns a free spot.
  AC: the assigned spot was free before and is reserved after the call; no free spot returns a clear error.
- FR-11 (Must, Existing): A booking shall follow the lifecycle pending, confirmed, active, completed or cancelled, and invalid transitions shall be rejected.
  AC: every allowed transition succeeds; each disallowed transition returns an error and changes nothing.

### Payment and notifications
- FR-12 (Must, Existing): The system shall create a payment for a booking using the price calculated from the tariff.
  AC: the payment amount equals the FR-08 price for the booking duration.
- FR-13 (Should, Existing): A user shall be able to cancel a pending payment and view payment history.
  AC: cancelled payment appears with status cancelled; history lists only the user's payments (see FR-20).
- FR-14 (Should, Existing): The system shall send emails for registration, booking confirmation or cancellation, and payment receipt.
  AC: for each event exactly one notification record and one send attempt exist.

### New in this course
- FR-15 (Must, New): Under concurrent requests exactly one request shall win a spot; losing requests shall receive a conflict response and shall never change the winner's reservation, and the spot status shall stay consistent with active bookings.
  AC: 100 parallel quick bookings for a parking with 1 spot give exactly 1 booking and 99 conflict (409) responses, 0 server errors, and the spot is reserved afterwards; 0 inconsistent runs in 30 repetitions. (The DB already forbids overlapping bookings; the baseline run decides how large the remaining defect is.)
- FR-16 (Should, Existing): A booking shall have at most one payment. (E2 baseline: already holds; keep a regression test.)
  AC: 10 parallel payment requests and one more after 60 s create exactly 1 payment.
- FR-17 (Must, New): A failed booking confirmation or a cancelled paid booking shall leave booking, spot and payment consistent.
  AC: after a paid booking is cancelled its payment is no longer paid; with booking-service stopped during payment, no payment stays paid.
- FR-18 (Won't, Deferred): A pending booking that is not paid within a configurable time (default 15 min) shall expire and release its spot.
  AC: with TTL set to 10 s in the test configuration, the booking becomes cancelled and the spot free after 10-20 s.
- FR-19 (Won't, Deferred): Booking and payment events shall not be lost if the message broker is temporarily unavailable. Deferred: team reduced to two members, see ADR-003.
  AC: 20 bookings made while the broker is stopped yield 20 notifications after the broker restarts.
- FR-20 (Must, New): Every user-facing endpoint shall require a valid token, and users shall access only their own bookings, payments and notifications; admin-only operations shall reject normal users.
  AC: request without token returns 401; access to another user's booking returns 403; admin endpoint with user token returns 403. (Audit: no route in any service is protected today and Nginx has no auth_request; see ADR-004.)
- FR-22 (Won't, Deferred): The system shall send a password-reset email (audit: token is created but no event is published).
  AC: requesting a reset publishes an event and exactly one email is attempted.
- FR-21 (Won't, Deferred): A user shall be able to list free spots of a lot for a given time interval.
  AC: spots with an overlapping active reservation are excluded from the result.

Scope note: the project is now done by one person (about 90 h for weeks 5-10); FR-18, FR-19, FR-21 and FR-22 are deferred and booking idempotency keys are out of scope.
Deferred items stay in the document so that the decision is traceable.

## 2. Non-functional requirements
- NFR-01 Consistency (Must): Zero double bookings in the E1 concurrency test (see verification plan).
- NFR-02 Performance (Should): p95 latency of quick booking under 500 ms at 50 concurrent users (target; fix after baseline measurement).
- NFR-03 Security (Must): No secrets, keys or personal data in the repository; passwords stored as salted hashes. Audit: no real `.env` is tracked or was ever committed; remaining issues are literal credentials in docker-compose.yml and the default JWT secret "change-me" in auth-service config, which must be removed so the service refuses to start without a secret. Service ports must not be reachable around the gateway (ADR-004).
- NFR-04 Observability (Could): All 6 services expose health and metrics endpoints scraped by Prometheus.
- NFR-05 Reproducibility (Must): A clean clone starts the full stack with documented steps and example env files, no manual database setup. (Audit: currently failing - README refers to `.env.example` files that do not exist and `frontend/dist` is not built.)
- NFR-06 Maintainability (Should): CI runs all unit tests on every push and they pass (audit: notification-service tests currently fail); line coverage of at least 50% in the services changed in this course (target).
- NFR-07 Recoverability (Could): After restarting any single service, confirmed bookings are not lost and the flow continues.

## 3. Product backlog (priority order)
1. FR-15 atomic reservation with the E1 harness (proof of concept, done on a branch)
2. FR-17 compensation
3. FR-20 authentication, ownership, roles
4. FR-16 regression test (behaviour already exists)
5. NFR-05 clean clone, NFR-06 CI

## 4. Acceptance test mapping
| Test ID | Covers | Description | Status |
|---|---|---|---|
| AT-01 | FR-15, NFR-01 | Concurrent booking harness: 100 parallel requests, 1 spot and 5 spots | written; baseline and fix measured |
| AT-02 | FR-16 | Idempotency key replay x10 | to write |
| AT-03 | FR-17 | Payment failure triggers cancellation and release | to write |
| AT-04 | FR-18 | Expiry with short TTL | to write |
| AT-05 | FR-19 | Broker outage test | deferred |
| AT-06 | FR-20 | Authorization matrix (no token, other user, user on admin endpoint) | to write |
| AT-07 | FR-08, FR-12 | Price calculation and payment amount | verify existing tests |
| AT-08 | FR-11 | Booking state machine transition table | verify existing tests |
| AT-09 | FR-01 to FR-05 | Auth flows | verify existing tests |
| AT-10 | FR-14 | Notification on events | to write |
