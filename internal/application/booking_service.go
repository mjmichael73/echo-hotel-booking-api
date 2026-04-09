// internal/application/booking_service.go
package application

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/repository"
	apperrors "github.com/mjmichael73/echo-hotel-booking-api/pkg/errors"
)

const dateLayout = "2006-01-02"

// BookingService handles reservations
type BookingService struct {
	bookings repository.BookingRepository
	rooms    repository.RoomRepository
	hotels   repository.HotelRepository
}

// NewBookingService constructs BookingService
func NewBookingService(
	bookings repository.BookingRepository,
	rooms repository.RoomRepository,
	hotels repository.HotelRepository,
) *BookingService {
	return &BookingService{
		bookings: bookings,
		rooms:    rooms,
		hotels:   hotels,
	}
}

// CreateForUser creates and confirms a booking for the authenticated user
func (s *BookingService) CreateForUser(ctx context.Context, userID uuid.UUID, req *dto.CreateBookingRequest) (*entity.Booking, error) {
	roomID, err := uuid.Parse(req.RoomID)
	if err != nil {
		return nil, apperrors.NewBadRequestError("invalid room_id")
	}
	room, err := s.rooms.GetByIDWithHotel(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room.Hotel == nil || !room.Hotel.IsActive {
		return nil, apperrors.NewBadRequestError("hotel is not available for booking")
	}
	if !room.IsAvailable {
		return nil, apperrors.NewBadRequestError("room is marked unavailable")
	}
	checkIn, err := time.ParseInLocation(dateLayout, req.CheckInDate, time.UTC)
	if err != nil {
		return nil, apperrors.NewBadRequestError("invalid check_in_date (use YYYY-MM-DD)")
	}
	checkOut, err := time.ParseInLocation(dateLayout, req.CheckOutDate, time.UTC)
	if err != nil {
		return nil, apperrors.NewBadRequestError("invalid check_out_date (use YYYY-MM-DD)")
	}
	if req.GuestCount > room.Capacity {
		return nil, apperrors.NewBadRequestError("guest count exceeds room capacity")
	}
	ok, err := s.rooms.CheckAvailability(ctx, room.ID, checkIn, checkOut)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, apperrors.NewConflictError(apperrors.ErrRoomNotAvailable.Error())
	}
	booking, err := entity.NewBooking(
		userID,
		room.ID,
		room.HotelID,
		checkIn,
		checkOut,
		room.PricePerNight,
		req.GuestCount,
		req.SpecialRequests,
	)
	if err != nil {
		return nil, apperrors.NewBadRequestError(err.Error())
	}
	if err := booking.Confirm(); err != nil {
		return nil, apperrors.NewInternalError(err)
	}
	if err := s.bookings.Create(ctx, booking); err != nil {
		return nil, err
	}
	return booking, nil
}

// ListForUser returns the user's bookings
func (s *BookingService) ListForUser(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]*entity.Booking, int64, error) {
	offset, limit := paginationValues(page, pageSize)
	return s.bookings.ListByUserID(ctx, userID, offset, limit)
}

// AdminList returns all bookings paginated
func (s *BookingService) AdminList(ctx context.Context, page, pageSize int) ([]*entity.Booking, int64, error) {
	offset, limit := paginationValues(page, pageSize)
	return s.bookings.List(ctx, offset, limit)
}

// AdminGet returns one booking with relations for admin
func (s *BookingService) AdminGet(ctx context.Context, id uuid.UUID) (*entity.Booking, error) {
	return s.bookings.GetByIDWithDetails(ctx, id)
}
