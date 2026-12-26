# Verification and Evaluation Plan

**Baseline:** the repository at tag `baseline-prior-work`. Run E1, E2, E3 and E6 on it BEFORE any fix and commit the raw results to
`docs/pa2/baseline/`. Re-run the same harnesses after each fix.

**Conditions:** one laptop, `docker compose up -d --build`, fresh parking lot per run, record OS, CPU, RAM, Docker version and commit hash.
Repeat each experiment 30 times unless stated. Statuses counted as active bookings: pending, confirmed, active.

| ID | Question | Method | Metrics | Baseline expectation (hypothesis) | Target |
|---|---|---|---|---|---|
| E1 | Is spot state consistent under concurrency? | S1: 1 spot, 100 parallel quick bookings. S2: 5 spots, 100 parallel | active bookings (expect 1 / 5), HTTP outcomes (2xx / 409 / 5xx), spot status after the run vs active bookings (inconsistent runs), overlapping active bookings (duplicates) | duplicates 0 because of the DB constraint; some inconsistent runs and 5xx instead of 409 | 0 inconsistent runs of 30, 0 5xx, losers get 409 |
| E2 | Can a booking be paid twice? | 10 parallel payments for one booking, one more after 31 s | paid payments per booking | a second paid payment is possible after the lock expires | exactly 1 |
| E3 | Do payment and booking stay consistent? | (a) cancel a paid booking; (b) stop booking-service during a payment | booking, spot and payment status | payment stays paid in both cases | no paid payment without a confirmed booking |
| E4 | (Deferred) Performance | load test | p95 latency | not measured | - |
| E5 | (Deferred with FR-19) Events lost during a broker outage | stop NATS, 20 bookings, restart | notifications delivered / 20 | measure only if time remains | - |
| E6 | Is authorization enforced? | No token, other user's booking and payment, normal user on admin routes; through the gateway and directly on service ports | rejected (401/403) / attempted | 0% rejected (audit found no protection) | 100% rejected through the gateway; service ports not reachable from outside |

**Test levels:** unit (Go `testing`), integration (service + database), system (E1-E6 against the running stack). Tests mention requirement IDs (`// Covers: FR-15`).
