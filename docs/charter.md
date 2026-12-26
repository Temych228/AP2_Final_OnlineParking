# Project Charter - Online Parking Platform: Consistency, Security and Reproducibility

**Team:** Artyom Safaryan (course work). The prior work was co-authored with Alikhan Faizrakhman and Daniyar Ayazbaev.
**Supervisor:** TODO
**Repository:** AP2_Final_OnlineParking (tags `baseline-prior-work`, `pa2`)

## 1. Prior-work snapshot
The repository existed before this course as a previous project of the same authors: six Go microservices (auth, user, parking, booking, payment, notification),
Nginx gateway, React frontend, PostgreSQL, Redis, NATS, gRPC and HTTP between services, Prometheus/Grafana, Docker Compose, unit tests.

| | |
|---|---|
| First commit date | TODO (`git log`) |
| Last commit before the course | ddc713a (21 May 2026), tag `baseline-prior-work` |
| Done in this course | Everything listed as New in `docs/pa2/srs.md` |
| Permission | The instructor allowed reusing and completing the old project. Date and form of confirmation: TODO (keep the message) |

Earlier contributions remain in the history as prior work; new work is what Artyom commits after the baseline tag.

## 2. Problem (evidence from the code audit, `docs/pa2/audit-summary.md`)
- No route of any service requires authentication; any user can read or cancel other users' bookings and payments; no admin enforcement.
- Payment is marked paid before the booking is confirmed; only pending payments can be cancelled; cancelling a booking leaves its payment paid.
- Spot reservation is not atomic (the booking table does forbid overlaps); no idempotency; payments have no UNIQUE(booking_id).
- A clean clone cannot be started from the README (missing `.env.example`, unbuilt frontend); notification tests fail; README claims features the code lacks.

## 3. Aim
Make the platform consistent under concurrency and failure, secure at its API boundary and reproducible, and show the improvement with before/after measurements.

## 4. Objectives (measurable)
1. Measure baselines E1, E2, E3, E6 on the unchanged code before any fix.
2. Make reservation consistent under concurrency (FR-15).
3. Make booking and payment creation idempotent (FR-16).
4. Add compensation (FR-17).
5. Enforce authentication, ownership and roles at the gateway and services (FR-20).
6. Make a clean clone start, CI green, README correct (NFR-05, NFR-06).

## 5. Scope
**In:** the booking-payment-parking flow, authentication enforcement, clean-clone setup, tests, CI.
**Out (deferred):** reliable event publishing (outbox), free-spot search by interval, real payment gateway, JetStream migration, mobile app, frontend redesign, Kubernetes/Terraform.

## 6. Success criteria (targets, fix final numbers after the baseline)
- E1: 0 inconsistent runs in 30 runs of 100 parallel requests; losing requests get 409.
- E2: at most one payment per booking.
- E3: a cancelled booking has no paid payment; no paid payment without a confirmed booking.
- E6: 100% of unauthorised attempts rejected through the gateway.
- `docker compose up` works from a clean clone following the README; all unit tests pass in CI.

## 7. Responsibilities
Artyom does all course work, about 90 h in weeks 5-10. Details in `docs/pa2/project-plan.md`.
