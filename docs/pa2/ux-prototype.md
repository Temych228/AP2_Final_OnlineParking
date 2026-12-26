# UX / Prototype and API Examples

Existing React SPA covers the main flows. New or changed screens/responses are sketched below
(replace with screenshots of the real UI or Figma frames for the report).

## 1. Booking conflict (FR-15)
```
+------------------------------------------+
| Central Parking - spot A-12              |
| 10:00 - 12:00                  [ Book ]  |
+------------------------------------------+
After click when taken meanwhile:
  "Sorry, this spot was just booked. Choose another spot."  [ Show free spots ]
```
API: `POST /api/bookings/quick` -> `409 {"error":"spot_unavailable"}`

## 2. Pending booking with expiry (FR-18)
```
+------------------------------------------+
| Booking #123 - PENDING                   |
| Pay within 14:32 to keep your spot       |
| Total: 1200      [ Pay now ] [ Cancel ]  |
+------------------------------------------+
```
## 3. Idempotent request (FR-16)
```
POST /api/bookings/quick
Idempotency-Key: 7c1b...   (same key, repeated)
-> 201 {"id":"...", "status":"pending"}  first call
-> 200 same body                          repeated calls, no new booking
```
## 4. Authorization (FR-20)
```
GET /api/bookings/{other-user-booking}   no token  -> 401
GET /api/bookings/{other-user-booking}   user token -> 403
```
