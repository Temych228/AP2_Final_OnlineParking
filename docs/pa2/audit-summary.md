# Code Audit Summary (prior-work baseline)

Produced by an AI assistant reading the repository (see `docs/ai-log.md`). References are `path:line` as reported by the assistant;
**the team must open and confirm at least five of them before submission.**

| Topic | Finding | Evidence |
|---|---|---|
| Overlap protection | EXCLUDE USING gist on (spot_id, tstzrange) for pending/confirmed/active bookings | booking-service/migrations/0001_init.sql:30-40 |
| Spot reserve | SELECT, status check, then unconditional UPDATE (not atomic) | parking-service usecase/spot_usecase.go:65-75; repository/spot_repository.go:84-93 |
| Booking flow | Reserve spot via HTTP, then insert booking in a transaction; release on insert failure | booking_service.go:79-98; booking_repository.go:21-70 |
| Idempotency | None; payment uses a 30 s Redis SETNX lock, no UNIQUE(booking_id) | payment_service.go:63-77; migrations/001_create_payments_table.sql:3-21 |
| Booking lifecycle | Transition table coded and enforced; no expiry timer for pending | booking/domain/booking.go:55-67; booking_service.go:232-246 |
| Payment | Marked paid immediately, then booking confirm via HTTP; only pending payments can be cancelled | payment_service.go:62-162, 185-200 |
| Events | Core NATS, no ack, no durable consumers, no retries; notification consumer idempotent via Redis | publishers and app.go files, notification_service.go:172-193 |
| Auth | No JWT middleware on any route; user_id from body; no ownership or role checks; Nginx has no auth_request | handlers of all services; nginx.conf:19-56 |
| Secrets | No tracked .env; literal DB and Grafana credentials in compose; default JWT secret "change-me" | docker-compose.yml:3-12, 39-42; auth config.go:64-68 |
| Observability | /health and /metrics in all six services; default metrics only | handlers/app.go of each service |
| Tests | Auth, user, parking, booking, payment pass; notification fails (SMTP config, body mismatch). Coverage: auth 75%, user 74%, parking usecase 55%, booking service 52%, payment service 29%, notification 88% | `go test ./... -cover` |
| DB | Parking: no UNIQUE(parking_id, number), no status CHECK; payments: no FK, no UNIQUE(booking_id) | migrations of parking and payment |
| README vs code | JetStream claimed, core NATS used; verify-email is POST not GET; /quick takes hours not start/end; refresh tokens in PostgreSQL not Redis; SMS/push without providers; Terraform is a placeholder; no `.env.example`; `frontend/dist` not built | see audit |
