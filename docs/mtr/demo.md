# Midterm demo

1. `docker compose up -d --build` (your local service `.env` files are needed).
2. Core scenario, 11 checked steps: `cd tests/e2e/demo && go run .`
3. Concurrency proof: `cd tests/e2e/e1 && go run . -runs 3`
4. Automated tests: in each `services/<name>-service`: `go test ./... -cover`
5. Rehearse the day before. Record a backup video of a successful run.
