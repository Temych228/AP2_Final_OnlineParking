# ADR-001: Consistency of booking, payment and parking by synchronous compensation

Status: Proposed. Date: TODO

## Context (verified by the code audit; spot-check the references)
- Payment creation fetches the booking and the tariff over HTTP, creates a pending payment, marks it paid locally at once,
  and then calls `POST /bookings/{id}/confirm` (payment_service.go:62-162).
- Only pending payments can be cancelled (payment_service.go:185-200), so a paid payment cannot be cancelled; cancelling a booking leaves its payment paid.
- If confirmation fails after the payment is marked paid, nothing is rolled back.
- Events use core NATS (no acknowledgements, no durable consumers, no retries) and only feed notifications; they do not drive control flow.
- Booking reserves the spot over HTTP, then inserts the booking; on insert failure it tries to release the spot.
Related: FR-15, FR-17, FR-18, NFR-01.

## Options
1. **Synchronous orchestration with compensation over the existing HTTP endpoints.** Booking-service owns the state machine; payment-service marks a payment paid only after confirmation succeeds and calls booking cancel on failure or payment cancellation; booking cancel releases the spot.
2. **Event-driven saga over NATS.** Needs JetStream with durable consumers and acknowledgements first (the README claims JetStream, the code does not use it).
3. **Two-phase commit** across separate databases.
4. **Do nothing.**

## Decision (proposed)
Option 1. Order in payment: create pending payment -> confirm booking -> on success mark paid; on failure mark failed and call booking cancel.
Cancelling a paid booking marks its payment cancelled. Booking cancel already releases the spot.

## Consequences
+ Small change that reuses existing endpoints and is testable end to end (E3).
+ No new messaging infrastructure.
- Synchronous coupling: if booking-service is down, payment fails fast (acceptable for this scope).
- A compensation call can itself fail: record the failed state visibly and retry with backoff; full reliability needs ADR-003 (deferred).
Rejected: option 2 (too large for two people), option 3 (not supported across these services).
