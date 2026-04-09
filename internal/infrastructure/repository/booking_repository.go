// internal/infrastructure/repository/booking_repository.go
package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/repository"
	apperrors "github.com/mjmichael73/echo-hotel-booking-api/pkg/errors"
)

// bookingRepository implements repository.BookingRepository
type bookingRepository struct {
	db *gorm.DB
}

// NewBookingRepository creates a new booking repository
func NewBookingRepository(db *gorm.DB) repository.BookingRepository {
	return &bookingRepository{db: db}
}

// Create creates a new booking
func (r *bookingRepository) Create(ctx context.Context, booking *entity.Booking) error {
	if err := booking.BaseEntity.BeforeCreate(); err != nil {
		return err
	}

	result := r.db.WithContext(ctx).Create(booking)
	if result.Error != nil {
		return apperrors.NewInternalError(result.Error)
	}
	return nil
}

// GetByID retrieves a booking by ID
func (r *bookingRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Booking, error) {
	var booking entity.Booking
	result := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&booking)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError("Booking")
		}
		return nil, apperrors.NewInternalError(result.Error)
	}
	return &booking, nil
}

// GetByIDWithDetails retrieves a booking by ID with user, room, and hotel details
func (r *bookingRepository) GetByIDWithDetails(ctx context.Context, id uuid.UUID) (*entity.Booking, error) {
	var booking entity.Booking
	result := r.db.WithContext(ctx).
		Preload("User").
		Preload("Room").
		Preload("Hotel").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&booking)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError("Booking")
		}
		return nil, apperrors.NewInternalError(result.Error)
	}
	return &booking, nil
}

// Update updates an existing booking
func (r *bookingRepository) Update(ctx context.Context, booking *entity.Booking) error {
	result := r.db.WithContext(ctx).Save(booking)
	if result.Error != nil {
		return apperrors.NewInternalError(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.NewNotFoundError("Booking")
	}
	return nil
}

// Delete soft deletes a booking
func (r *bookingRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.Booking{})
	if result.Error != nil {
		return apperrors.NewInternalError(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.NewNotFoundError("Booking")
	}
	return nil
}

// List retrieves bookings with pagination
func (r *bookingRepository) List(ctx context.Context, offset, limit int) ([]*entity.Booking, int64, error) {
	var bookings []*entity.Booking
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Booking{}).Where("deleted_at IS NULL")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	if err := query.
		Preload("User").
		Preload("Room").
		Preload("Hotel").
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&bookings).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	return bookings, total, nil
}

// ListByUserID retrieves bookings for a specific user
func (r *bookingRepository) ListByUserID(ctx context.Context, userID uuid.UUID, offset, limit int) ([]*entity.Booking, int64, error) {
	var bookings []*entity.Booking
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Booking{}).
		Where("user_id = ? AND deleted_at IS NULL", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	if err := query.
		Preload("Room").
		Preload("Hotel").
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&bookings).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	return bookings, total, nil
}

// ListByHotelID retrieves bookings for a specific hotel
func (r *bookingRepository) ListByHotelID(ctx context.Context, hotelID uuid.UUID, offset, limit int) ([]*entity.Booking, int64, error) {
	var bookings []*entity.Booking
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Booking{}).
		Where("hotel_id = ? AND deleted_at IS NULL", hotelID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	if err := query.
		Preload("User").
		Preload("Room").
		Offset(offset).
		Limit(limit).
		Order("check_in_date DESC").
		Find(&bookings).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	return bookings, total, nil
}

// Search searches bookings with filters
func (r *bookingRepository) Search(ctx context.Context, filter repository.BookingFilter, offset, limit int) ([]*entity.Booking, int64, error) {
	var bookings []*entity.Booking
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Booking{}).Where("deleted_at IS NULL")

	if filter.UserID != uuid.Nil {
		query = query.Where("user_id = ?", filter.UserID)
	}

	if filter.HotelID != uuid.Nil {
		query = query.Where("hotel_id = ?", filter.HotelID)
	}

	if filter.RoomID != uuid.Nil {
		query = query.Where("room_id = ?", filter.RoomID)
	}

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	if !filter.StartDate.IsZero() {
		query = query.Where("check_in_date >= ?", filter.StartDate)
	}

	if !filter.EndDate.IsZero() {
		query = query.Where("check_out_date <= ?", filter.EndDate)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	if err := query.
		Preload("User").
		Preload("Room").
		Preload("Hotel").
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&bookings).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	return bookings, total, nil
}

// GetConflictingBookings retrieves bookings that conflict with given dates
func (r *bookingRepository) GetConflictingBookings(ctx context.Context, roomID uuid.UUID, checkIn, checkOut time.Time, excludeBookingID *uuid.UUID) ([]*entity.Booking, error) {
	var bookings []*entity.Booking

	query := r.db.WithContext(ctx).
		Where("room_id = ? AND deleted_at IS NULL", roomID).
		Where("status NOT IN ?", []entity.BookingStatus{entity.BookingStatusCancelled}).
		Where(
			"(check_in_date < ? AND check_out_date > ?) OR "+
				"(check_in_date >= ? AND check_in_date < ?) OR "+
				"(check_out_date > ? AND check_out_date <= ?)",
			checkOut, checkIn,
			checkIn, checkOut,
			checkIn, checkOut,
		)

	if excludeBookingID != nil {
		query = query.Where("id != ?", *excludeBookingID)
	}

	if err := query.Find(&bookings).Error; err != nil {
		return nil, apperrors.NewInternalError(err)
	}

	return bookings, nil
}
