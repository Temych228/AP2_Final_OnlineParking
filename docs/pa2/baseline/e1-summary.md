# E1: concurrent quick bookings (FR-15, NFR-01)

100 parallel `POST /bookings/quick` per run, 30 runs per scenario. A run is inconsistent when the number of RESERVED spots
differs from the number of successful (201) bookings.

| Scenario | Version | 201 | 400 | 409 | 500 | Inconsistent runs |
|---|---|---|---|---|---|---|
| 1 spot | baseline ddc713a | 30 | 681 | 2268 | 21 | 26 / 30 |
| 1 spot | fix | 30 | 0 | 2970 | 0 | 0 / 30 |
| 5 spots | baseline ddc713a | 150 | 1175 | 1632 | 43 | 29 / 30 |
| 5 spots | fix | 150 | 0 | 2850 | 0 | 0 / 30 |

Environment: AI assistant's Linux sandbox, services run natively (no Docker): Go 1.26.2, PostgreSQL 16, Redis, NATS 2.10.22.
Dependencies were fetched from their GitHub mirrors. **Re-run on your own machine and replace these numbers with yours.**

Run: `docker compose up -d --build`, then `cd tests/e2e/e1 && go run . -out e1.csv`
