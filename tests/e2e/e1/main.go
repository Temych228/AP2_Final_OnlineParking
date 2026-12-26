// Command e1 measures spot-state consistency under concurrent quick bookings.
// Covers: FR-15, NFR-01
package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	parkingURL = flag.String("parking", "http://localhost:8085", "parking-service URL")
	bookingURL = flag.String("booking", "http://localhost:8084", "booking-service URL")
	userURL    = flag.String("user", "http://localhost:8081", "user-service URL")
	runs       = flag.Int("runs", 30, "runs per scenario")
	n          = flag.Int("n", 100, "parallel requests per run")
	out        = flag.String("out", "e1.csv", "CSV output file")
	client     = &http.Client{Timeout: 30 * time.Second}
)

func call(method, url string, body any) (int, []byte) {
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, r)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return 0, []byte(err.Error())
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

// field returns the first value stored under key (case-insensitive) anywhere in the JSON.
func field(v any, key string) any {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if strings.EqualFold(k, key) {
				return val
			}
		}
		for _, val := range t {
			if f := field(val, key); f != nil {
				return f
			}
		}
	}
	return nil
}

func create(url string, body any) any {
	code, b := call("POST", url, body)
	var v any
	_ = json.Unmarshal(b, &v)
	id := field(v, "id")
	if code >= 300 || id == nil {
		log.Fatalf("POST %s: %d %s", url, code, b)
	}
	return id
}

func spotStatuses(parkingID int64) (reserved, available int) {
	code, b := call("GET", fmt.Sprintf("%s/parkings/%d/spots", *parkingURL, parkingID), nil)
	var list []map[string]any
	if code != 200 || json.Unmarshal(b, &list) != nil {
		log.Fatalf("list spots: %d %s", code, b)
	}
	for _, s := range list {
		switch strings.ToUpper(fmt.Sprint(field(s, "status"))) {
		case "RESERVED":
			reserved++
		case "AVAILABLE":
			available++
		}
	}
	return
}

func main() {
	flag.Parse()
	userID := create(*userURL+"/users", map[string]string{
		"email": fmt.Sprintf("e1-%d@test.local", time.Now().UnixNano()), "first_name": "E1",
		"last_name": "Test", "phone": "+70000000000", "role": "user"}).(string)

	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()
	_ = w.Write([]string{"spots", "run", "201", "400", "409", "other", "reserved", "available", "inconsistent"})

	for _, spots := range []int{1, 5} {
		total := map[int]int{}
		bad, shortfall := 0, 0
		for run := 1; run <= *runs; run++ {
			pid := int64(create(*parkingURL+"/parkings", map[string]any{
				"name": "e1", "address": "test", "total_spots": spots}).(float64))
			for i := 0; i < spots; i++ {
				create(*parkingURL+"/spots", map[string]any{"parking_id": pid, "number": "A" + strconv.Itoa(i)})
			}
			codes := make([]int, *n)
			start := make(chan struct{})
			var wg sync.WaitGroup
			for i := 0; i < *n; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					<-start
					codes[i], _ = call("POST", *bookingURL+"/bookings/quick", map[string]any{
						"user_id": userID, "parking_id": pid, "vehicle_plate": "E1-TEST", "hours": 1})
				}(i)
			}
			close(start)
			wg.Wait()

			c := map[int]int{}
			other := 0
			for _, code := range codes {
				c[code]++
				total[code]++
				if code != 201 && code != 400 && code != 409 {
					other++
				}
			}
			reserved, available := spotStatuses(pid)
			// every 201 is a committed active booking, each on its own spot
			inconsistent := reserved != c[201]
			if inconsistent {
				bad++
			}
			if c[201] != spots {
				shortfall++
			}
			_ = w.Write([]string{strconv.Itoa(spots), strconv.Itoa(run), strconv.Itoa(c[201]), strconv.Itoa(c[400]),
				strconv.Itoa(c[409]), strconv.Itoa(other), strconv.Itoa(reserved), strconv.Itoa(available),
				strconv.FormatBool(inconsistent)})
		}
		fmt.Printf("spots=%d runs=%d requests/run=%d | responses: %v | inconsistent runs: %d | runs without %d bookings: %d\n",
			spots, *runs, *n, total, bad, spots, shortfall)
	}
}
