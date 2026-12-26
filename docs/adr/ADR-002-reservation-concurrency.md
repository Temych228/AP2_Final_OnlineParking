# ADR-002: Consistent spot reservation under concurrency

Status: Accepted; implemented on branch poc/fr-15-atomic-reservation. See docs/pa2/baseline/e1-summary.md.

## Context (verified by the code audit; spot-check the references)
- The booking table already has an exclusion constraint on (spot_id, time range) for pending, confirmed and active bookings
  (booking-service migrations/0001_init.sql:30-40), so overlapping bookings for one spot cannot be stored.
- Parking reserve does SELECT, checks the status, then runs an unconditional `UPDATE spots SET status=$1 WHERE id=$2`
  (spot_usecase.go:65-75, spot_repository.go:84-93): the check and the update are not atomic.
- Booking-service reserves the spot first and inserts the booking afterwards; a request whose insert fails tries to release the spot.
- Hypothesis to measure in E1: a losing request may release a spot that belongs to the winning booking, leaving status AVAILABLE
  with an active booking, and a constraint violation may surface as a server error instead of a conflict.
- Parking tables have no UNIQUE(parking_id, number) and no CHECK on status.
Related: FR-15, NFR-01.

## Options
A. Conditional update: `UPDATE spots SET status='RESERVED' WHERE id=$1 AND status='AVAILABLE'`, check affected rows, return conflict if 0.
B. `SELECT ... FOR UPDATE` in a transaction.
C. Redis distributed lock.
D. Derive availability from bookings only (status flag becomes a cache).
E. Keep the current approach.

## Decision (proposed)
A, plus: a request that received a conflict never releases anything; map the exclusion-constraint violation to HTTP 409;
add UNIQUE(parking_id, number) and a status CHECK. Keep the booking exclusion constraint as the final safety net (defence in depth).
D is the cleaner long-term model but too large for this scope; C adds a failure mode without fixing the missing invariant.

## Consequences
+ One-statement change, easy to test with the E1 harness; correctness does not depend on timing.
- Under contention most requests fail fast with 409; the frontend must show a clear message.
- If E1 shows no inconsistency in the baseline, FR-15 shrinks to the 409 mapping and constraints; report that honestly.
