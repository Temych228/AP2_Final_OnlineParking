package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/Temych228/AP2_Final_OnlineParking/services/booking-service/internal/client"
	"github.com/Temych228/AP2_Final_OnlineParking/services/booking-service/internal/domain"
	"github.com/Temych228/AP2_Final_OnlineParking/services/booking-service/internal/publisher"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Repository interface {
	Create(ctx context.Context, input domain.CreateInput) (*domain.Booking, error)
	GetByID(ctx context.Context, id string) (*domain.Booking, error)
	List(ctx context.Context, filter domain.ListFilter) ([]*domain.Booking, int, error)
	UpdateStatus(ctx context.Context, id string, status domain.BookingStatus, cancelReason string) (*domain.Booking, error)
}

type UserLookup interface {
	GetUserEmail(ctx context.Context, userID string) (string, error)
}

type ParkingLookup interface {
	GetParkingLot(ctx context.Context, parkingLotID string) error
	GetParkingSpotParkingLotID(ctx context.Context, parkingSpotID string) (string, error)
	ListParkingSpots(ctx context.Context, parkingLotID string) ([]client.SpotInfo, error)
	ReserveSpot(ctx context.Context, spotID string) error
	ReleaseSpot(ctx context.Context, spotID string) error
	UpdateSpotStatus(ctx context.Context, spotID string, status string) error
}

// PaymentVoider cancels the payment of a cancelled booking.
type PaymentVoider interface {
	VoidByBooking(ctx context.Context, bookingID string) error
}

type BookingService struct {
	payments  PaymentVoider
	repo      Repository
	users     UserLookup
	parking   ParkingLookup
	publisher *publisher.NATSPublisher
	now       func() time.Time
}

func New(repo Repository, users UserLookup, parking ParkingLookup, pub *publisher.NATSPublisher) *BookingService {
	return &BookingService{
		repo:      repo,
		users:     users,
		parking:   parking,
		publisher: pub,
		now:       time.Now,
	}
}

func (s *BookingService) CreateBooking(ctx context.Context, input domain.CreateInput) (*domain.Booking, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	if s.users != nil {
		if _, err := s.users.GetUserEmail(ctx, input.UserID); err != nil {
			return nil, normalizeDependencyError(err, domain.ErrUserNotFound)
		}
	}

	parkingID := strconv.FormatInt(input.ParkingID, 10)

	if s.parking != nil {
		if err := s.parking.GetParkingLot(ctx, parkingID); err != nil {
			return nil, normalizeDependencyError(err, domain.ErrParkingLotNotFound)
		}

		var candidates []int64
		if input.SpotID <= 0 {
			ids, err := s.availableSpots(ctx, parkingID)
			if err != nil {
				return nil, err
			}
			candidates = ids
		} else {
			spotParkingLotID, err := s.parking.GetParkingSpotParkingLotID(ctx, strconv.FormatInt(input.SpotID, 10))
			if err != nil {
				return nil, normalizeDependencyError(err, domain.ErrParkingSpotNotFound)
			}
			if spotParkingLotID != parkingID {
				return nil, domain.ErrInvalidInput
			}
			candidates = []int64{input.SpotID}
		}

		spotID, err := s.reserveFirstFree(ctx, candidates)
		if err != nil {
			return nil, err
		}
		input.SpotID = spotID

		booking, err := s.repo.Create(ctx, input)
		if err != nil {
			// This request owns the reservation, so it is safe to release it,
			// even if the client has already gone away.
			_ = s.parking.ReleaseSpot(context.WithoutCancel(ctx), strconv.FormatInt(spotID, 10))
			return nil, err
		}

		return s.enrichBooking(ctx, booking), nil
	}

	booking, err := s.repo.Create(ctx, input)
	if err != nil {
		return nil, err
	}

	return s.enrichBooking(ctx, booking), nil
}

func (s *BookingService) GetBooking(ctx context.Context, id string) (*domain.Booking, error) {
	booking, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.enrichBooking(ctx, booking), nil
}

func (s *BookingService) ListBookings(ctx context.Context, filter domain.ListFilter) ([]*domain.Booking, int, error) {
	if err := filter.Normalize(); err != nil {
		return nil, 0, err
	}

	bookings, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	for i, booking := range bookings {
		bookings[i] = s.enrichBooking(ctx, booking)
	}

	return bookings, total, nil
}

func (s *BookingService) ConfirmBooking(ctx context.Context, id string) (*domain.Booking, error) {
	booking, err := s.transition(ctx, id, domain.StatusConfirmed, "")
	if err != nil {
		return nil, err
	}

	booking = s.enrichBooking(ctx, booking)

	if s.publisher != nil {
		userEmail := booking.UserEmail
		if userEmail == "" && s.users != nil {
			email, err := s.users.GetUserEmail(ctx, booking.UserID)
			if err == nil {
				userEmail = email
			}
		}
		if err := s.publisher.PublishBookingConfirmed(booking, userEmail); err != nil {
			return nil, err
		}
	}

	return booking, nil
}

func (s *BookingService) CancelBooking(ctx context.Context, id, reason string) (*domain.Booking, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "cancelled"
	}

	booking, err := s.transition(ctx, id, domain.StatusCancelled, reason)
	if err != nil {
		return nil, err
	}

	if s.parking != nil && booking.SpotID > 0 {
		_ = s.parking.ReleaseSpot(ctx, strconv.FormatInt(booking.SpotID, 10))
	}

	s.voidPayment(ctx, booking.ID)

	booking = s.enrichBooking(ctx, booking)

	if s.publisher != nil {
		userEmail := booking.UserEmail
		if userEmail == "" && s.users != nil {
			email, err := s.users.GetUserEmail(ctx, booking.UserID)
			if err == nil {
				userEmail = email
			}
		}
		if err := s.publisher.PublishBookingCancelled(booking, userEmail, reason); err != nil {
			return nil, err
		}
	}

	return booking, nil
}

func (s *BookingService) StartBooking(ctx context.Context, id string) (*domain.Booking, error) {
	booking, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if booking.Status != domain.StatusConfirmed {
		return nil, domain.ErrInvalidStatusTransition
	}

	if s.now().Before(booking.StartTime) {
		return nil, domain.ErrInvalidStatusTransition
	}

	updated, err := s.repo.UpdateStatus(ctx, id, domain.StatusActive, "")
	if err != nil {
		return nil, err
	}

	if s.parking != nil && updated.SpotID > 0 {
		_ = s.parking.UpdateSpotStatus(ctx, strconv.FormatInt(updated.SpotID, 10), "OCCUPIED")
	}

	return s.enrichBooking(ctx, updated), nil
}

func (s *BookingService) CompleteBooking(ctx context.Context, id string) (*domain.Booking, error) {
	booking, err := s.transition(ctx, id, domain.StatusCompleted, "")
	if err != nil {
		return nil, err
	}

	if s.parking != nil && booking.SpotID > 0 {
		_ = s.parking.ReleaseSpot(ctx, strconv.FormatInt(booking.SpotID, 10))
	}

	return s.enrichBooking(ctx, booking), nil
}

// SetPayments enables voiding payments on cancellation (FR-17).
func (s *BookingService) SetPayments(p PaymentVoider) { s.payments = p }

// voidPayment retries a few times. A final failure is logged for a manual check:
// the booking stays cancelled.
func (s *BookingService) voidPayment(ctx context.Context, bookingID string) {
	if s.payments == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	var err error
	for attempt := 1; attempt <= 3; attempt++ {
		if err = s.payments.VoidByBooking(ctx, bookingID); err == nil {
			return
		}
		time.Sleep(time.Duration(attempt) * 200 * time.Millisecond)
	}
	log.Printf("booking %s: payment not voided, manual check needed: %v", bookingID, err)
}

func (s *BookingService) transition(ctx context.Context, id string, next domain.BookingStatus, cancelReason string) (*domain.Booking, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, domain.ErrInvalidInput
	}

	booking, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if !booking.CanTransitionTo(next) {
		return nil, domain.ErrInvalidStatusTransition
	}

	return s.repo.UpdateStatus(ctx, id, next, cancelReason)
}

func (s *BookingService) enrichBooking(ctx context.Context, booking *domain.Booking) *domain.Booking {
	if booking == nil || s.users == nil {
		return booking
	}

	email, err := s.users.GetUserEmail(ctx, booking.UserID)
	if err == nil {
		booking.UserEmail = email
	}

	return booking
}

func (s *BookingService) availableSpots(ctx context.Context, parkingLotID string) ([]int64, error) {
	spots, err := s.parking.ListParkingSpots(ctx, parkingLotID)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(spots))
	for _, spot := range spots {
		if spot.ID > 0 && strings.EqualFold(strings.TrimSpace(spot.Status), "AVAILABLE") {
			ids = append(ids, spot.ID)
		}
	}
	if len(ids) == 0 {
		return nil, domain.ErrNoAvailableSpots
	}
	// The top-level rand functions are safe for concurrent use.
	rand.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	return ids, nil
}

// reserveFirstFree tries the candidates in order and returns the first one this request reserved.
func (s *BookingService) reserveFirstFree(ctx context.Context, ids []int64) (int64, error) {
	err := domain.ErrNoAvailableSpots
	for _, id := range ids {
		reserveErr := s.parking.ReserveSpot(ctx, strconv.FormatInt(id, 10))
		if reserveErr == nil {
			return id, nil
		}
		err = normalizeParkingError(reserveErr)
		if !errors.Is(err, domain.ErrBookingConflict) {
			return 0, err
		}
	}
	return 0, err
}

func normalizeDependencyError(err error, notFound error) error {
	if err == nil {
		return nil
	}

	if status.Code(err) == codes.NotFound {
		return notFound
	}

	if status.Code(err) == codes.InvalidArgument {
		return domain.ErrInvalidInput
	}

	return fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
}

func normalizeParkingError(err error) error {
	if err == nil {
		return nil
	}

	msg := strings.ToLower(err.Error())

	switch {
	case strings.Contains(msg, "not found"):
		return domain.ErrParkingSpotNotFound
	case strings.Contains(msg, "not available"),
		strings.Contains(msg, "not reserved"),
		strings.Contains(msg, "already reserved"),
		strings.Contains(msg, "already occupied"),
		strings.Contains(msg, "limit reached"):
		return domain.ErrBookingConflict
	case strings.Contains(msg, "invalid"):
		return domain.ErrInvalidInput
	default:
		return fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
	}
}
