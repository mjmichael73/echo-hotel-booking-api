// internal/infrastructure/repository/hotel_repository.go
package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/repository"
	"gorm.io/gorm"

	apperrors "github.com/mjmichael73/echo-hotel-booking-api/pkg/errors"
)

// hotelRepository implements repository.HotelRepository
type hotelRepository struct {
	db *gorm.DB
}

// NewHotelRepository creates a new hotel repository
func NewHotelRepository(db *gorm.DB) repository.HotelRepository {
	return &hotelRepository{db: db}
}

// Create creates a new hotel
func (r *hotelRepository) Create(ctx context.Context, hotel *entity.Hotel) error {
	if err := hotel.BaseEntity.BeforeCreate(); err != nil {
		return err
	}

	result := r.db.WithContext(ctx).Create(hotel)
	if result.Error != nil {
		return apperrors.NewInternalError(result.Error)
	}
	return nil
}

// GetByID retrieves a hotel by ID
func (r *hotelRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Hotel, error) {
	var hotel entity.Hotel
	result := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&hotel)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError("Hotel")
		}
		return nil, apperrors.NewInternalError(result.Error)
	}
	return &hotel, nil
}

// GetByIDWithRooms retrieves a hotel by ID with its rooms
func (r *hotelRepository) GetByIDWithRooms(ctx context.Context, id uuid.UUID) (*entity.Hotel, error) {
	var hotel entity.Hotel
	result := r.db.WithContext(ctx).
		Preload("Rooms", "deleted_at IS NULL").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&hotel)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError("Hotel")
		}
		return nil, apperrors.NewInternalError(result.Error)
	}
	return &hotel, nil
}

// Update updates an existing hotel
func (r *hotelRepository) Update(ctx context.Context, hotel *entity.Hotel) error {
	result := r.db.WithContext(ctx).Save(hotel)
	if result.Error != nil {
		return apperrors.NewInternalError(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.NewNotFoundError("Hotel")
	}
	return nil
}

// Delete soft deletes a hotel
func (r *hotelRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.Hotel{})
	if result.Error != nil {
		return apperrors.NewInternalError(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.NewNotFoundError("Hotel")
	}
	return nil
}

// List retrieves hotels with pagination
func (r *hotelRepository) List(ctx context.Context, offset, limit int) ([]*entity.Hotel, int64, error) {
	var hotels []*entity.Hotel
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Hotel{}).Where("deleted_at IS NULL")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	if err := query.Offset(offset).Limit(limit).Order("rating DESC, created_at DESC").Find(&hotels).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	return hotels, total, nil
}

// Search searches hotels with filters
func (r *hotelRepository) Search(ctx context.Context, filter repository.HotelFilter, offset, limit int) ([]*entity.Hotel, int64, error) {
	var hotels []*entity.Hotel
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Hotel{}).Where("deleted_at IS NULL")

	// Apply filters
	if filter.City != "" {
		query = query.Where("LOWER(city) = ?", strings.ToLower(filter.City))
	}

	if filter.Country != "" {
		query = query.Where("LOWER(country) = ?", strings.ToLower(filter.Country))
	}

	if filter.MinRating > 0 {
		query = query.Where("rating >= ?", filter.MinRating)
	}

	if filter.MaxRating > 0 {
		query = query.Where("rating <= ?", filter.MaxRating)
	}

	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}

	if filter.SearchTerm != "" {
		searchTerm := "%" + strings.ToLower(filter.SearchTerm) + "%"
		query = query.Where(
			"LOWER(name) LIKE ? OR LOWER(description) LIKE ? OR LOWER(address) LIKE ?",
			searchTerm, searchTerm, searchTerm,
		)
	}

	if filter.MinPrice > 0 || filter.MaxPrice > 0 {
		sub := r.db.WithContext(ctx).Model(&entity.Room{}).Select("DISTINCT hotel_id").Where("deleted_at IS NULL")
		if filter.MinPrice > 0 {
			sub = sub.Where("price_per_night >= ?", filter.MinPrice)
		}
		if filter.MaxPrice > 0 {
			sub = sub.Where("price_per_night <= ?", filter.MaxPrice)
		}
		query = query.Where("id IN (?)", sub)
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	// Get paginated results
	if err := query.Offset(offset).Limit(limit).Order("rating DESC, created_at DESC").Find(&hotels).Error; err != nil {
		return nil, 0, apperrors.NewInternalError(err)
	}

	return hotels, total, nil
}

// GetCities retrieves unique cities
func (r *hotelRepository) GetCities(ctx context.Context) ([]string, error) {
	var cities []string
	result := r.db.WithContext(ctx).Model(&entity.Hotel{}).
		Where("deleted_at IS NULL AND is_active = true").
		Distinct("city").
		Order("city").
		Pluck("city", &cities)
	if result.Error != nil {
		return nil, apperrors.NewInternalError(result.Error)
	}
	return cities, nil
}

// GetCountries retrieves unique countries
func (r *hotelRepository) GetCountries(ctx context.Context) ([]string, error) {
	var countries []string
	result := r.db.WithContext(ctx).Model(&entity.Hotel{}).
		Where("deleted_at IS NULL AND is_active = true").
		Distinct("country").
		Order("country").
		Pluck("country", &countries)
	if result.Error != nil {
		return nil, apperrors.NewInternalError(result.Error)
	}
	return countries, nil
}
