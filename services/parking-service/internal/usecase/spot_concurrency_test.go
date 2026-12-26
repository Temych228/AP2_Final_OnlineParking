package usecase_test

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Temych228/AP2_Final_OnlineParking/services/parking-service/internal/domain"
)

// Covers: FR-15
func TestReserveSpotConcurrentOnlyOneWins(t *testing.T) {
	uc, _, spots := newSpotUC()
	spot := &domain.Spot{ParkingID: 1, Number: "A1", Status: domain.StatusAvailable}
	if err := spots.Create(spot); err != nil {
		t.Fatal(err)
	}

	var wins int32
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if uc.ReserveSpot(spot.ID) == nil {
				atomic.AddInt32(&wins, 1)
			}
		}()
	}
	close(start)
	wg.Wait()

	if wins != 1 {
		t.Fatalf("expected exactly 1 successful reservation, got %d", wins)
	}
}
