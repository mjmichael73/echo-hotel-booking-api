// internal/application/hotel_service.go
package application

import (
	"context"

	"github.com/google/uuid"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/repository"
	apperrors "github.com/mjmichael73/echo-hotel-booking-api/pkg/errors"
)

// HotelService coordinates hotel use cases
type HotelService struct {
	hotels repository.HotelRepository
}

// NewHotelService constructs HotelService
func NewHotelService(hotels repository.HotelRepository) *HotelService {
	return &HotelService{hotels: hotels}
}

// SearchPublic lists active hotels with filters (for guests)
func (s *HotelService) SearchPublic(ctx context.Context, req dto.HotelSearchRequest) ([]*entity.Hotel, int64, error) {
	active := true
	filter := repository.HotelFilter{
		City:       req.City,
		Country:    req.Country,
		MinRating:  req.MinRating,
		MaxRating:  req.MaxRating,
		MinPrice:   req.MinPrice,
		MaxPrice:   req.MaxPrice,
		SearchTerm: req.SearchTerm,
		IsActive:   &active,
	}
	offset, limit := paginationValues(req.Page, req.PageSize)
	return s.hotels.Search(ctx, filter, offset, limit)
}

// GetPublic returns an active hotel with rooms
func (s *HotelService) GetPublic(ctx context.Context, id uuid.UUID) (*entity.Hotel, error) {
	h, err := s.hotels.GetByIDWithRooms(ctx, id)
	if err != nil {
		return nil, err
	}
	if !h.IsActive {
		return nil, apperrors.NewNotFoundError("Hotel")
	}
	return h, nil
}

// ListAdmin returns hotels for admin listing
func (s *HotelService) ListAdmin(ctx context.Context, page, pageSize int) ([]*entity.Hotel, int64, error) {
	offset, limit := paginationValues(page, pageSize)
	return s.hotels.List(ctx, offset, limit)
}

// GetAdmin returns a hotel, optionally with rooms
func (s *HotelService) GetAdmin(ctx context.Context, id uuid.UUID, withRooms bool) (*entity.Hotel, error) {
	if withRooms {
		return s.hotels.GetByIDWithRooms(ctx, id)
	}
	return s.hotels.GetByID(ctx, id)
}

// Create persists a new hotel
func (s *HotelService) Create(ctx context.Context, req *dto.CreateHotelRequest) (*entity.Hotel, error) {
	h, err := entity.NewHotel(req.Name, req.Description, req.Address, req.City, req.Country)
	if err != nil {
		return nil, apperrors.NewBadRequestError(err.Error())
	}
	if req.Rating > 0 {
		if err := h.UpdateRating(req.Rating); err != nil {
			return nil, apperrors.NewBadRequestError(err.Error())
		}
	}
	h.Amenities = req.Amenities
	h.Images = req.Images
	if err := s.hotels.Create(ctx, h); err != nil {
		return nil, err
	}
	return h, nil
}

// Update patches a hotel from admin request
func (s *HotelService) Update(ctx context.Context, id uuid.UUID, req *dto.UpdateHotelRequest) (*entity.Hotel, error) {
	h, err := s.hotels.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		h.Name = req.Name
	}
	if req.Description != "" {
		h.Description = req.Description
	}
	if req.Address != "" {
		h.Address = req.Address
	}
	if req.City != "" {
		h.City = req.City
	}
	if req.Country != "" {
		h.Country = req.Country
	}
	if req.Rating != nil {
		if err := h.UpdateRating(*req.Rating); err != nil {
			return nil, apperrors.NewBadRequestError(err.Error())
		}
	}
	if req.Amenities != "" {
		h.Amenities = req.Amenities
	}
	if req.Images != "" {
		h.Images = req.Images
	}
	if req.IsActive != nil {
		if *req.IsActive {
			h.Activate()
		} else {
			h.Deactivate()
		}
	}
	if err := h.Validate(); err != nil {
		return nil, apperrors.NewBadRequestError(err.Error())
	}
	if err := s.hotels.Update(ctx, h); err != nil {
		return nil, err
	}
	return h, nil
}

func paginationValues(page, pageSize int) (int, int) {
	const (
		defaultPageSize = 20
		maxPageSize     = 100
	)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	return (page - 1) * pageSize, pageSize
}

// Delete soft-deletes a hotel
func (s *HotelService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.hotels.Delete(ctx, id)
}
