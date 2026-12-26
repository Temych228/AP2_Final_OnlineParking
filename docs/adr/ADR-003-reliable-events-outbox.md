# ADR-003: Reliable event publishing with a transactional outbox

Status: Deferred (out of scope for this course after the team shrank to two members). Date: TODO
Kept as a recorded decision: the risk of lost events is accepted for now and listed in the risk register.

## Context
Booking and payment services publish events to NATS after changing their database (audit: core NATS publish/subscribe with no acknowledgements, durable consumers or retries, although the README says JetStream). Publish errors are returned to the caller after the state has already changed, which can report failure for a completed action. If the process crashes
or NATS is down between the two steps, the state changes but the event is lost, so no email is sent and the saga
(ADR-001) cannot continue. Related: FR-19, FR-17, NFR-07.

## Options
1. **Transactional outbox**: write the event to an `outbox` table in the same transaction, a relay publishes and marks it sent.
2. **Publish directly with retries** (current approach, VERIFY).
3. **Change data capture** (e.g. a database log reader).

## Decision (proposed)
Option 1 with at-least-once delivery; consumers must be idempotent (FR-16 mechanism reused: store processed event IDs).

## Consequences
+ No lost events after a crash or broker outage.
- Duplicate deliveries are possible; extra table and a background relay per publishing service.
Rejected: CDC (heavy infrastructure for a 10-week project); plain retries (lost on process crash).
