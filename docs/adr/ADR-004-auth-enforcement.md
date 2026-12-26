# ADR-004: Where to enforce authentication and ownership

Status: Proposed. Date: TODO

## Context (verified by the code audit; spot-check the references)
- No JWT or role middleware on any route of any service; Nginx has no `auth_request`.
- `user_id` comes from the request body; any user can read or cancel another user's booking or payment; no route is admin-only.
- Auth-service already validates an access token in `GET /session` (VERIFY that it can return the user id and role).
- Services call each other over HTTP (for example payment -> booking confirm) and must keep working.
- Compose publishes service ports to the host (VERIFY), so a gateway-only check could be bypassed.
- The React frontend must send the token (VERIFY it does).
Related: FR-20, FR-06, NFR-03, risk R-12.

## Options
A. **Gateway authentication**: Nginx `auth_request` to auth-service, pass `X-User-Id` and `X-User-Role` to services; services enforce ownership and role from these headers; service ports are not published.
B. **Per-service JWT middleware** (shared package, shared secret) in all six services; internal calls need service credentials.
C. Do nothing.

## Decision (proposed)
A. Reasons: one place for authentication, internal calls are unaffected, far less code than B for a team of two.
Ownership and admin checks are implemented in booking, payment, user and parking handlers using the trusted headers.

## Consequences
+ Smaller change, fewer secrets to distribute, easy to test with the E6 matrix.
- Services trust headers, so they must be reachable only through the gateway (remove published ports, internal network). Weaker than B if the network is misconfigured.
- Gateway and auth-service become critical for latency; measure in E4.
- Frontend must send `Authorization` on every call.
