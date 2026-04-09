// internal/infrastructure/repository/room_repository.go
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

// roomRepository implements repository.RoomRepository
type roomRepository struct {
	db *gorm.DB
}

// NewRoomRepository creates a new room repository
func NewRoomRepository(db *gorm.DB) repository.RoomRepository {
	return &roomRepository{db: db}
}

// Create creates a new room
func (r *roomRepository) Create(ctx context.Context, room *entity.Room) error {
	if err := room.BaseEntity.BeforeCreate(); err != nil {
		return err
	}

	result := r.db.WithContext(ctx).Create(room)
	if result.Error != nil {
		return apperrors.NewInternalError(result.Error)
	}
	return nil
}

// GetByID retrieves a room by ID
func (r *roomRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Room, error) {
	var room entity.Room
	result := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&room)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError("Room")
		}
		return nil, apperrors.NewInternalError(result.Error)
	}
	return &room, nil
}

// GetByIDWithHotel retrieves a room by ID with its hotel
func (r *roomRepository) GetByIDWithHotel(ctx context.Context, id uuid.UUID) (*entity.Room, error) {
	var room entity.Room
	result := r.db.WithContext(ctx).
		Preload("Hotel").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&room)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError("Room")
		}
		return nil, apperrors.NewInternalError(result.Error)
	}
	return &room, nil
}

// Update updates an existing room
func (r *roomRepository) Update(ctx context.Context, room *entity.Room) error {
	result := r.db.WithContext(ctx).Save(room)
	if result.Error != nil {
		return apperrors.NewInternalError(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.NewNotFoundError("Room")
	}
	return nil
}

// Delete soft deletes a room
func (r *roomRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.Room{})
	if result.Error != nil {
		return apperrors.NewInternalError(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.NewNotFoundError("Room")
	}
	return nil
}

// ListByHotelID retrieves rooms for a specific hotel
func (r *roomRepository) ListByHotelID(ctx context.Context, hotelID uuid.UUID, offset, limit int) ([]*entity.Room, int64, error) {
	var rooms []*entity.Room
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Room{}).
		Where("hotel_id = ? AND deleted_at IS NULL", hotelID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	if err := query.Offset(offset).Limit(limit).Order("room_number ASC").Find(&rooms).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	return rooms, total, nil
}

// Search searches rooms with filters
func (r *roomRepository) Search(ctx context.Context, filter repository.RoomFilter, offset, limit int) ([]*entity.Room, int64, error) {
	var rooms []*entity.Room
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Room{}).Where("deleted_at IS NULL")

	if filter.HotelID != uuid.Nil {
		query = query.Where("hotel_id = ?", filter.HotelID)
	}

	if filter.RoomType != "" {
		query = query.Where("room_type = ?", filter.RoomType)
	}

	if filter.MinPrice > 0 {
		query = query.Where("price_per_night >= ?", filter.MinPrice)
	}

	if filter.MaxPrice > 0 {
		query = query.Where("price_per_night <= ?", filter.MaxPrice)
	}

	if filter.MinCapacity > 0 {
		query = query.Where("capacity >= ?", filter.MinCapacity)
	}

	if filter.IsAvailable != nil {
		query = query.Where("is_available = ?", *filter.IsAvailable)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	if err := query.Offset(offset).Limit(limit).Order("price_per_night ASC").Find(&rooms).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	return rooms, total, nil
}

// CheckAvailability checks if a room is available for given dates
func (r *roomRepository) CheckAvailability(ctx context.Context, roomID uuid.UUID, checkIn, checkOut time.Time) (bool, error) {
	var count int64

	// Check for conflicting bookings
	result := r.db.WithContext(ctx).Model(&entity.Booking{}).
		Where("room_id = ? AND deleted_at IS NULL", roomID).
		Where("status NOT IN ?", []entity.BookingStatus{entity.BookingStatusCancelled}).
		Where(
			"(check_in_date < ? AND check_out_date > ?) OR "+
				"(check_in_date >= ? AND check_in_date < ?) OR "+
				"(check_out_date > ? AND check_out_date <= ?)",
			checkOut, checkIn,
			checkIn, checkOut,
			checkIn, checkOut,
		).
		Count(&count)

	if result.Error != nil {
		return false, apperrors.NewInternalError(result.Error)
	}

	return count == 0, nil
}

// GetAvailableRooms retrieves available rooms for a hotel during given dates
func (r *roomRepository) GetAvailableRooms(ctx context.Context, hotelID uuid.UUID, checkIn, checkOut time.Time, offset, limit int) ([]*entity.Room, int64, error) {
	var rooms []*entity.Room
	var total int64

	// Subquery to get rooms with conflicting bookings
	subQuery := r.db.WithContext(ctx).Model(&entity.Booking{}).
		Select("room_id").
		Where("hotel_id = ? AND deleted_at IS NULL", hotelID).
		Where("status NOT IN ?", []entity.BookingStatus{entity.BookingStatusCancelled}).
		Where(
			"(check_in_date < ? AND check_out_date > ?) OR "+
				"(check_in_date >= ? AND check_in_date < ?) OR "+
				"(check_out_date > ? AND check_out_date <= ?)",
			checkOut, checkIn,
			checkIn, checkOut,
			checkIn, checkOut,
		)

	query := r.db.WithContext(ctx).Model(&entity.Room{}).
		Where("hotel_id = ? AND deleted_at IS NULL AND is_available = true", hotelID).
		Where("id NOT IN (?)", subQuery)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	if err := query.Offset(offset).Limit(limit).Order("price_per_night ASC").Find(&rooms).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	return rooms, total, nil
}
