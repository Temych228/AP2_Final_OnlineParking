package service_test

import (
	"context"
	"testing"

	"github.com/Temych228/AP2_Final_OnlineParking/services/booking-service/internal/domain"
	"github.com/Temych228/AP2_Final_OnlineParking/services/booking-service/internal/service"
)

type voidSpy struct{ ids []string }

func (v *voidSpy) VoidByBooking(_ context.Context, id string) error {
	v.ids = append(v.ids, id)
	return nil
}

// Covers: FR-17
func TestCancelBookingVoidsPayment(t *testing.T) {
	repo := newFakeBookingRepo()
	b, _ := repo.Create(context.Background(), domain.CreateInput{UserID: "u1", ParkingID: 1, SpotID: 1})
	spy := &voidSpy{}
	svc := service.New(repo, nil, nil, nil)
	svc.SetPayments(spy)

	if _, err := svc.CancelBooking(context.Background(), b.ID, "test"); err != nil {
		t.Fatal(err)
	}
	if len(spy.ids) != 1 || spy.ids[0] != b.ID {
		t.Fatalf("voided = %v", spy.ids)
	}
}
