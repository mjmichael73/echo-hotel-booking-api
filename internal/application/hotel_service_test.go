package application

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/dto"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/ports"
	apperrors "github.com/mjmichael73/echo-hotel-booking-api/internal/shared/apperrors"
	"github.com/mjmichael73/echo-hotel-booking-api/tests/mocks"
)

func TestHotelService_SearchPublic(t *testing.T) {
	ctx := context.Background()
	m := &mocks.MockHotelRepository{}
	svc := NewHotelService(m)

	h := &entity.Hotel{BaseEntity: entity.BaseEntity{ID: uuid.New()}, Name: "H", IsActive: true}
	m.On("Search", ctx, mock.MatchedBy(func(f ports.HotelFilter) bool {
		return f.IsActive != nil && *f.IsActive
	}), 0, 20).Return([]*entity.Hotel{h}, int64(1), nil)

	list, total, err := svc.SearchPublic(ctx, dto.HotelSearchRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, list, 1)
}

func TestHotelService_GetPublic_Inactive(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	m := &mocks.MockHotelRepository{}
	svc := NewHotelService(m)
	m.On("GetByIDWithRooms", ctx, id).Return(&entity.Hotel{
		BaseEntity: entity.BaseEntity{ID: id},
		Name:       "X",
		IsActive:   false,
	}, nil)

	_, err := svc.GetPublic(ctx, id)
	require.Error(t, err)
	var app *apperrors.AppError
	require.ErrorAs(t, err, &app)
	require.Equal(t, 404, app.StatusCode)
}

func TestHotelService_GetPublic_Success(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	m := &mocks.MockHotelRepository{}
	svc := NewHotelService(m)
	m.On("GetByIDWithRooms", ctx, id).Return(&entity.Hotel{
		BaseEntity: entity.BaseEntity{ID: id},
		Name:       "Active",
		IsActive:   true,
	}, nil)

	h, err := svc.GetPublic(ctx, id)
	require.NoError(t, err)
	require.True(t, h.IsActive)
}

func TestHotelService_ListAdmin(t *testing.T) {
	ctx := context.Background()
	m := &mocks.MockHotelRepository{}
	svc := NewHotelService(m)
	m.On("List", ctx, 0, 20).Return([]*entity.Hotel{}, int64(0), nil)

	_, total, err := svc.ListAdmin(ctx, 1, 20)
	require.NoError(t, err)
	require.Zero(t, total)
}

func TestHotelService_GetAdmin_WithAndWithoutRooms(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	m := &mocks.MockHotelRepository{}
	svc := NewHotelService(m)

	m.On("GetByIDWithRooms", ctx, id).Return(&entity.Hotel{BaseEntity: entity.BaseEntity{ID: id}}, nil)
	h, err := svc.GetAdmin(ctx, id, true)
	require.NoError(t, err)
	require.Equal(t, id, h.ID)

	m.On("GetByID", ctx, id).Return(&entity.Hotel{BaseEntity: entity.BaseEntity{ID: id}}, nil)
	h, err = svc.GetAdmin(ctx, id, false)
	require.NoError(t, err)
	require.Equal(t, id, h.ID)
}

func TestHotelService_Create(t *testing.T) {
	ctx := context.Background()
	m := &mocks.MockHotelRepository{}
	svc := NewHotelService(m)

	t.Run("invalid name", func(t *testing.T) {
		_, err := svc.Create(ctx, &dto.CreateHotelRequest{
			Name:        "x",
			Address:     "Addr",
			City:        "C",
			Country:     "K",
			Description: "",
		})
		require.Error(t, err)
		var app *apperrors.AppError
		require.ErrorAs(t, err, &app)
		require.Equal(t, 400, app.StatusCode)
	})

	t.Run("invalid rating", func(t *testing.T) {
		r := 6.0
		_, err := svc.Create(ctx, &dto.CreateHotelRequest{
			Name:    "Good Hotel",
			Address: "A",
			City:    "C",
			Country: "K",
			Rating:  r,
		})
		require.Error(t, err)
	})

	t.Run("success", func(t *testing.T) {
		m.On("Create", ctx, mock.Anything).Return(nil).Once()
		h, err := svc.Create(ctx, &dto.CreateHotelRequest{
			Name:    "Good Hotel",
			Address: "A",
			City:    "C",
			Country: "K",
			Rating:  4,
		})
		require.NoError(t, err)
		require.Equal(t, "Good Hotel", h.Name)
		require.InDelta(t, 4.0, h.Rating, 0.01)
	})

	t.Run("repository error", func(t *testing.T) {
		m.On("Create", ctx, mock.Anything).Return(errors.New("fail")).Once()
		_, err := svc.Create(ctx, &dto.CreateHotelRequest{
			Name: "N2", Address: "A", City: "C", Country: "K",
		})
		require.ErrorContains(t, err, "fail")
	})
}

func TestHotelService_Update(t *testing.T) {
	ctx := context.Background()
	m := &mocks.MockHotelRepository{}
	svc := NewHotelService(m)
	id := uuid.New()
	existing, err := entity.NewHotel("Old", "d", "addr", "city", "country")
	require.NoError(t, err)
	existing.ID = id

	t.Run("not found", func(t *testing.T) {
		m.On("GetByID", ctx, id).Return(nil, apperrors.NewNotFoundError("Hotel")).Once()
		_, err := svc.Update(ctx, id, &dto.UpdateHotelRequest{Name: "N"})
		require.Error(t, err)
	})

	t.Run("invalid rating", func(t *testing.T) {
		m.On("GetByID", ctx, id).Return(existing, nil).Once()
		bad := 10.0
		_, err := svc.Update(ctx, id, &dto.UpdateHotelRequest{Rating: &bad})
		require.Error(t, err)
	})

	t.Run("activate deactivate", func(t *testing.T) {
		h, ierr := entity.NewHotel("Old", "d", "addr", "city", "country")
		require.NoError(t, ierr)
		h.ID = id
		m.On("GetByID", ctx, id).Return(h, nil).Once()
		off := false
		m.On("Update", ctx, mock.MatchedBy(func(x *entity.Hotel) bool {
			return !x.IsActive
		})).Return(nil)
		out, err := svc.Update(ctx, id, &dto.UpdateHotelRequest{IsActive: &off})
		require.NoError(t, err)
		require.False(t, out.IsActive)
	})

	t.Run("success", func(t *testing.T) {
		h, ierr := entity.NewHotel("Old", "d", "addr", "city", "country")
		require.NoError(t, ierr)
		h.ID = id
		m.On("GetByID", ctx, id).Return(h, nil).Once()
		m.On("Update", ctx, mock.MatchedBy(func(x *entity.Hotel) bool {
			return x.Name == "New"
		})).Return(nil)
		_, err := svc.Update(ctx, id, &dto.UpdateHotelRequest{Name: "New"})
		require.NoError(t, err)
	})
}

func TestHotelService_Delete(t *testing.T) {
	ctx := context.Background()
	m := &mocks.MockHotelRepository{}
	svc := NewHotelService(m)
	id := uuid.New()
	m.On("Delete", ctx, id).Return(nil)
	require.NoError(t, svc.Delete(ctx, id))
}

func TestHotelService_GetPublic_GetByIDError(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	m := &mocks.MockHotelRepository{}
	svc := NewHotelService(m)
	m.On("GetByIDWithRooms", ctx, id).Return(nil, apperrors.NewNotFoundError("Hotel"))

	_, err := svc.GetPublic(ctx, id)
	require.Error(t, err)
}
