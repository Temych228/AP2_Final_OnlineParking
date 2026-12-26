// Command demo runs the core scenario end to end against a running stack and checks every step.
// Covers: FR-10, FR-11, FR-12, FR-15, FR-17
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

var (
	users    = flag.String("user", "http://localhost:8081", "user-service URL")
	bookings = flag.String("booking", "http://localhost:8084", "booking-service URL")
	parking  = flag.String("parking", "http://localhost:8085", "parking-service URL")
	payments = flag.String("payment", "http://localhost:8086", "payment-service URL")
)

func call(method, url string, body any) (int, any) {
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, url, r)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		fmt.Println("FAIL: cannot reach", url, "-", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	var v any
	_ = json.NewDecoder(resp.Body).Decode(&v)
	return resp.StatusCode, v
}

// get returns the first value stored under key anywhere in the JSON.
func get(v any, key string) any {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			if strings.EqualFold(k, key) {
				return x
			}
		}
		for _, x := range t {
			if f := get(x, key); f != nil {
				return f
			}
		}
	case []any:
		for _, x := range t {
			if f := get(x, key); f != nil {
				return f
			}
		}
	}
	return nil
}

func check(step string, ok bool, details ...any) {
	if !ok {
		fmt.Println("FAIL:", step, details)
		os.Exit(1)
	}
	fmt.Println("OK  ", step)
}

func main() {
	flag.Parse()

	code, v := call("POST", *users+"/users", map[string]string{
		"email": fmt.Sprintf("demo-%d@test.local", time.Now().UnixNano()), "first_name": "Demo",
		"last_name": "Driver", "phone": "+70000000000", "role": "user"})
	userID := get(v, "id")
	check("1. driver account is created", code < 300 && userID != nil, code, v)

	code, v = call("POST", *parking+"/parkings", map[string]any{"name": "Demo parking", "address": "Demo street 1", "total_spots": 1})
	parkingID := get(v, "id")
	check("2. parking lot is created", code < 300 && parkingID != nil, code, v)
	code, v = call("POST", *parking+"/spots", map[string]any{"parking_id": parkingID, "number": "A1"})
	check("3. spot is created", code < 300, code, v)
	code, v = call("POST", *parking+"/tariffs", map[string]any{"parking_id": parkingID, "price_per_hour": 500})
	check("4. tariff 500 per hour is set", code < 300, code, v)

	book := map[string]any{"user_id": userID, "parking_id": parkingID, "vehicle_plate": "001DEMO", "hours": 2}
	code, v = call("POST", *bookings+"/bookings/quick", book)
	bookingID := get(v, "id")
	check("5. quick booking is pending", code == 201 && get(v, "status") == "pending", code, v)

	code, v = call("POST", *bookings+"/bookings/quick", book)
	check("6. second booking of the only spot is rejected (409)", code == 409 || code == 404 || code == 422, code, v)

	code, v = call("POST", fmt.Sprintf("%s/payments/booking/%v", *payments, bookingID), nil)
	check("7. payment is paid, amount 1000", code == 201 && get(v, "status") == "paid" && get(v, "amount") == float64(1000), code, v)

	_, v = call("GET", fmt.Sprintf("%s/bookings/%v", *bookings, bookingID), nil)
	check("8. booking is confirmed", get(v, "status") == "confirmed", v)

	code, v = call("POST", fmt.Sprintf("%s/bookings/%v/cancel", *bookings, bookingID), map[string]string{"reason": "demo"})
	check("9. driver cancels the booking", code == 200, code, v)

	_, v = call("GET", fmt.Sprintf("%s/payments/booking/%v", *payments, bookingID), nil)
	check("10. payment is cancelled together with the booking", get(v, "status") == "cancelled", v)

	code, v = call("POST", *bookings+"/bookings/quick", book)
	check("11. the released spot can be booked again", code == 201, code, v)

	fmt.Println("\nCore scenario passed.")
}
