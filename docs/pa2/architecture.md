# Architecture and Diagrams

Editable sources are in `docs/pa2/diagrams/*.mmd` (Mermaid; GitHub renders them, or paste into mermaid.live).
Facts were checked against the code by an AI-assisted audit (`audit-summary.md`); the team must spot-check at least five references.
Where README and code disagree, the diagrams follow the code (core NATS instead of JetStream, HTTP calls from booking and payment).

## Diagrams and explanations
| Diagram | Purpose | Main elements | Alternatives considered | Link to implementation |
|---|---|---|---|---|
| context.mmd | Show system boundary and external actors | Customer, administrator, SMTP provider | Adding a payment gateway (out of scope) | Nginx gateway, notification-service |
| usecase.mmd | Main user goals | Customer and admin use cases | Splitting by role in separate diagrams | Endpoints in API reference (FR-01 to FR-14) |
| component.mmd | Static structure | 6 services, gateway, databases, broker | Showing every internal package (too detailed) | `services/*`, docker-compose.yml |
| booking-sequence.mmd | The riskiest scenario: booking, payment, compensation | Booking, parking, payment, NATS | Event-driven saga over NATS (see ADR-001) | booking-service, parking-service, payment-service (FR-15, FR-17); VERIFY that booking cancel releases the spot |
| booking-state.mmd | Allowed booking transitions incl. new expiry | States and triggers | Adding a separate "expired" state | booking domain model (FR-11, FR-18) |
| deployment.mmd | Runtime layout | Containers and ports | Kubernetes (out of scope; `infra/terraform` is a placeholder) | docker-compose.yml |

## Quality attributes that drive the design
Consistency (spot status and bookings agree), compensation after failures, security (access control), reproducibility.
These map to NFR-01, NFR-03, NFR-05, NFR-06 and to ADR-001, ADR-002, ADR-004 (ADR-003 is deferred).

## Data / domain
TODO (Daniyar): add an ER diagram per service from the SQL migrations. Take the tables from
`services/*/migrations/`, do not invent them.
