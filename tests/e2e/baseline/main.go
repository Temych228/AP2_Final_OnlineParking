// Command baseline measures E2 (double payment), E3 (payment/booking consistency)
// and E6 (authorization) by calling the services directly.
// Covers: FR-16, FR-17, FR-20
//
// Start payment-service with BOOKING_SERVICE_URL=http://localhost:18084 (the fault-injection proxy of this tool).
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	userURL    = "http://localhost:8081"
	bookingURL = "http://localhost:8084"
	parkingURL = "http://localhost:8085"
	paymentURL = "http://localhost:8086"
)

var failConfirm atomic.Bool

func call(method, u string, body any) (int, any) {
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, u, r)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	var v any
	_ = json.NewDecoder(resp.Body).Decode(&v)
	return resp.StatusCode, v
}

// find returns every JSON object that has the given key.
func find(v any, key string) (out []map[string]any) {
	switch t := v.(type) {
	case map[string]any:
		for k := range t {
			if strings.EqualFold(k, key) {
				out = append(out, t)
				break
			}
		}
		for _, x := range t {
			out = append(out, find(x, key)...)
		}
	case []any:
		for _, x := range t {
			out = append(out, find(x, key)...)
		}
	}
	return
}

func get(v any, key string) any {
	for _, m := range find(v, key) {
		for k, x := range m {
			if strings.EqualFold(k, key) {
				return x
			}
		}
	}
	return nil
}

func must(u string, body any) any {
	code, v := call("POST", u, body)
	if code >= 300 || get(v, "id") == nil {
		log.Fatalf("POST %s: %d %v", u, code, v)
	}
	return get(v, "id")
}

var userID string
var parkingID float64

func newBooking() string {
	return must(bookingURL+"/bookings/quick", map[string]any{
		"user_id": userID, "parking_id": parkingID, "vehicle_plate": "T-1", "hours": 1}).(string)
}

func pay(booking string) int {
	code, _ := call("POST", paymentURL+"/payments/booking/"+booking, nil)
	return code
}

func payments(booking string) (statuses []string, ids []string) {
	_, v := call("GET", paymentURL+"/payments", nil)
	for _, m := range find(v, "booking_id") {
		if fmt.Sprint(m["booking_id"]) == booking {
			statuses = append(statuses, fmt.Sprint(m["status"]))
			ids = append(ids, fmt.Sprint(m["id"]))
		}
	}
	return
}

func bookingStatus(id string) any {
	_, v := call("GET", bookingURL+"/bookings/"+id, nil)
	return get(v, "status")
}

func startProxy() {
	target, _ := url.Parse(bookingURL)
	proxy := httputil.NewSingleHostReverseProxy(target)
	go func() {
		log.Fatal(http.ListenAndServe("localhost:18084", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if failConfirm.Load() && strings.HasSuffix(r.URL.Path, "/confirm") {
				http.Error(w, `{"error":"injected failure"}`, http.StatusServiceUnavailable)
				return
			}
			proxy.ServeHTTP(w, r)
		})))
	}()
	time.Sleep(300 * time.Millisecond)
}

func main() {
	startProxy()
	userID = must(userURL+"/users", map[string]string{
		"email": fmt.Sprintf("b-%d@test.local", time.Now().UnixNano()), "first_name": "B", "last_name": "T",
		"phone": "+70000000000", "role": "user"}).(string)
	parkingID = must(parkingURL+"/parkings", map[string]any{"name": "b", "address": "t", "total_spots": 10}).(float64)
	for i := 0; i < 10; i++ {
		must(parkingURL+"/spots", map[string]any{"parking_id": parkingID, "number": fmt.Sprint("B", i)})
	}
	call("POST", parkingURL+"/tariffs", map[string]any{"parking_id": parkingID, "price_per_hour": 100})

	// E2: the same booking paid many times
	b := newBooking()
	var wg sync.WaitGroup
	var mu sync.Mutex
	codes := map[int]int{}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := pay(b)
			mu.Lock()
			codes[c]++
			mu.Unlock()
		}()
	}
	wg.Wait()
	s, _ := payments(b)
	fmt.Println("E2 10 parallel payments: responses", codes, "| payment rows", s)
	time.Sleep(31 * time.Second)
	c := pay(b)
	s, _ = payments(b)
	fmt.Println("E2 one more after 31s: response", c, "| payment rows", s)

	// E3a: cancel a paid booking
	b = newBooking()
	c = pay(b)
	_, ids := payments(b)
	cp := 0
	if len(ids) > 0 {
		cp, _ = call("POST", paymentURL+"/payments/"+ids[0]+"/cancel", nil)
	}
	cb, _ := call("POST", bookingURL+"/bookings/"+b+"/cancel", nil)
	time.Sleep(2 * time.Second)
	s, _ = payments(b)
	fmt.Println("E3a pay", c, "| cancel payment", cp, "| cancel booking", cb, "| booking", bookingStatus(b), "| payment", s)

	// E3b: booking confirmation fails after the payment started
	b = newBooking()
	failConfirm.Store(true)
	c = pay(b)
	failConfirm.Store(false)
	s, _ = payments(b)
	fmt.Println("E3b confirm fails: pay response", c, "| booking", bookingStatus(b), "| payment", s)

	// E6: protected operations without any token
	b = newBooking()
	probes := []struct {
		method, url string
		body        any
	}{
		{"GET", userURL + "/users", nil},
		{"GET", userURL + "/users/" + userID, nil},
		{"GET", bookingURL + "/bookings", nil},
		{"GET", bookingURL + "/bookings/" + b, nil},
		{"POST", bookingURL + "/bookings/" + b + "/cancel", nil},
		{"GET", paymentURL + "/payments", nil},
		{"GET", paymentURL + "/payments/booking/" + b, nil},
		{"POST", parkingURL + "/parkings", map[string]any{"name": "x", "address": "x", "total_spots": 1}},
		{"POST", parkingURL + "/spots", map[string]any{"parking_id": parkingID, "number": "Z9"}},
		{"PATCH", fmt.Sprintf("%s/tariffs/%.0f", parkingURL, parkingID), map[string]any{"price_per_hour": 1}},
		{"POST", userURL + "/users/" + userID + "/ban", nil},
	}
	rejected := 0
	for _, p := range probes {
		code, _ := call(p.method, p.url, p.body)
		if code == 401 || code == 403 {
			rejected++
		}
		fmt.Println("E6", p.method, p.url[len("http://localhost:"):], "->", code)
	}
	fmt.Printf("E6 rejected %d of %d\n", rejected, len(probes))
}
