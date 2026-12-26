# Initial test results

Measured in the AI assistant's sandbox (no Docker, Go 1.26.2, PostgreSQL 16). Reproduce on your machine and replace.

| Service | Result | Coverage of tested packages |
|---|---|---|
| auth | pass | service 75.4% |
| user | pass | service 73.9% |
| parking | pass | usecase 53.6% |
| booking | pass | service 55.6%, domain 46.4% |
| payment | pass | service 65.0%, domain 100%, integration 0% |
| notification | pass (failed before) | service 96.6% |

- Core scenario (`tests/e2e/demo`): 11 of 11 steps pass.
- E1: 0 inconsistent runs of 30 for 1 and for 5 spots (`e1-results.csv`).
- E2: one payment per booking (201 x1, 409 x9).
- E3: cancel booking -> payment cancelled; failed confirmation -> payment failed, booking cancelled.
- E6 (authorization): not fixed yet, baseline 0 of 11 rejected.
