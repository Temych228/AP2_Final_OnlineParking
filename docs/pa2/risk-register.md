# Risk Register

P and I from 1 to 5; score = P x I; cost = extra effort in hours. Owner of all risks: Artyom. Money: only if leaked credentials are misused (R-08).

| ID | Risk | P | I | Score | Cost | Response |
|---|---|---|---|---|---|---|
| R-01 | One person, no backup, deadlines collide | 4 | 4 | 16 | 20 h | Narrow scope, weekly check, cut order |
| R-02 | Proof of concept cannot be reproduced on the author's machine | 3 | 5 | 15 | 6 h | Run E1 locally before submission |
| R-03 | Authentication breaks the frontend or internal calls | 4 | 4 | 16 | 10 h | Gateway approach, E6 and manual UI check |
| R-04 | Clean clone does not start for assessors (init.sql is duplicated, env examples missing) | 4 | 4 | 16 | 7 h | Fix init.sql, add example env files, test on an empty folder |
| R-05 | Code written by former teammates is poorly understood | 3 | 4 | 12 | 10 h | Walkthrough, read before changing |
| R-06 | Spot status is not time-based, later intervals cannot be booked | 3 | 3 | 9 | 8 h | Document the limit; consider deriving availability from bookings |
| R-07 | Prior work is judged as not new | 2 | 5 | 10 | 5 h | Baseline tag, written permission, separate commits |
| R-08 | Literal passwords and default JWT secret in the repository | 3 | 4 | 12 | 4 h | Move to environment, rotate real values |
| R-09 | No supervisor feedback in time | 3 | 4 | 12 | 3 h | Ask the instructor |
| R-10 | AI use or own understanding judged insufficient | 2 | 5 | 10 | 6 h | AI log, review every change until able to explain it |

## Update at midterm
| ID | Risk | P | I | Score | Cost | Response |
|---|---|---|---|---|---|---|
| R-04 (reduced) | Clean clone: init.sql fixed; env example files and frontend build still missing | 3 | 4 | 12 | 4 h | Add example env files |
| R-11 | Live demo fails: the stack was not verified with Docker Compose | 3 | 5 | 15 | 4 h | Rehearse, record a backup video |
| R-12 | New void endpoint is unauthenticated like the other routes | 4 | 4 | 16 | in FR-20 | Protect with FR-20; keep it off the public gateway |
| R-13 | Author cannot explain AI-written code in the oral review | 4 | 5 | 20 | 8 h | Read every diff, run it, rehearse answers |
