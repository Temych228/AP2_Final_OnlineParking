package service_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Temych228/AP2_Final_OnlineParking/services/payment-service/internal/domain"
	"github.com/Temych228/AP2_Final_OnlineParking/services/payment-service/internal/integration"
	"github.com/Temych228/AP2_Final_OnlineParking/services/payment-service/internal/service"
)

// payWith runs CreatePayment against stub booking and parking services.
func payWith(t *testing.T, bookingStatus string, confirmCode int) (*fakePaymentRepo, *bool, error) {
	t.Helper()
	cancelled := false
	booking := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/confirm"):
			w.WriteHeader(confirmCode)
		case strings.HasSuffix(r.URL.Path, "/cancel"):
			cancelled = true
		default:
			w.Write([]byte(`{"id":"b1","user_id":"u1","parking_id":1,"spot_id":1,"status":"` + bookingStatus +
				`","start_time":"2026-01-01T10:00:00Z","end_time":"2026-01-01T11:00:00Z"}`))
		}
	}))
	parking := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"total_price":100,"price":100,"amount":100}`))
	}))
	t.Cleanup(booking.Close)
	t.Cleanup(parking.Close)

	repo := newFakePaymentRepo()
	svc := service.NewPaymentServiceWithRepo(repo,
		integration.NewBookingIntegration(booking.URL), integration.NewParkingIntegration(parking.URL), nil, nil)
	_, err := svc.CreatePayment(context.Background(), domain.CreatePaymentInput{BookingID: "b1", Method: domain.MethodCard})
	return repo, &cancelled, err
}

func onlyStatus(t *testing.T, repo *fakePaymentRepo) domain.PaymentStatus {
	t.Helper()
	if len(repo.payments) != 1 {
		t.Fatalf("expected 1 payment, got %d", len(repo.payments))
	}
	for _, p := range repo.payments {
		return p.Status
	}
	return ""
}

// Covers: FR-17
func TestPaymentNotPaidWhenConfirmationFails(t *testing.T) {
	repo, cancelled, err := payWith(t, "pending", http.StatusServiceUnavailable)
	if err == nil {
		t.Fatal("expected an error")
	}
	if got := onlyStatus(t, repo); got != domain.StatusFailed {
		t.Fatalf("payment status = %s, want failed", got)
	}
	if !*cancelled {
		t.Fatal("booking was not cancelled")
	}
}

// Covers: FR-17
func TestPaymentPaidAfterConfirmation(t *testing.T) {
	repo, cancelled, err := payWith(t, "pending", http.StatusOK)
	if err != nil {
		t.Fatal(err)
	}
	if got := onlyStatus(t, repo); got != domain.StatusPaid {
		t.Fatalf("payment status = %s, want paid", got)
	}
	if *cancelled {
		t.Fatal("booking must not be cancelled")
	}
}

// Covers: FR-17
func TestAlreadyConfirmedBookingIsNeverCancelled(t *testing.T) {
	repo, cancelled, err := payWith(t, "confirmed", http.StatusBadRequest)
	if err != nil {
		t.Fatal(err)
	}
	if got := onlyStatus(t, repo); got != domain.StatusPaid || *cancelled {
		t.Fatalf("status = %s, cancelled = %v", got, *cancelled)
	}
}

// Covers: FR-17
func TestVoidByBookingIsIdempotent(t *testing.T) {
	repo := newFakePaymentRepo()
	seedPayment(repo, "p1", "b1", "u1", domain.StatusPaid)
	svc := service.NewPaymentServiceWithRepo(repo, nil, nil, nil, nil)
	first, _ := svc.VoidByBooking(context.Background(), "b1")
	second, _ := svc.VoidByBooking(context.Background(), "b1")
	if first != 1 || second != 0 || repo.payments["p1"].Status != domain.StatusCancelled {
		t.Fatalf("first=%d second=%d status=%s", first, second, repo.payments["p1"].Status)
	}
}
