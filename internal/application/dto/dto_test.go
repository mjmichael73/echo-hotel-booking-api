package dto

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
)

func TestHotelFromEntity_WithRooms(t *testing.T) {
	id := uuid.New()
	h := &entity.Hotel{
		BaseEntity: entity.BaseEntity{ID: id, CreatedAt: time.Unix(100, 0).UTC()},
		Name:       "N", Address: "A", City: "C", Country: "K",
		Rating: 4, IsActive: true,
		Rooms: []entity.Room{{BaseEntity: entity.BaseEntity{ID: uuid.New()}, HotelID: id}},
	}
	out := HotelFromEntity(h)
	require.Equal(t, id.String(), out.ID)
	require.Len(t, out.Rooms, 1)
}

func TestBookingFromEntity_WithRelations(t *testing.T) {
	bid := uuid.New()
	uid := uuid.New()
	rid := uuid.New()
	hid := uuid.New()
	b := &entity.Booking{
		BaseEntity:      entity.BaseEntity{ID: bid, CreatedAt: time.Unix(1, 0).UTC()},
		UserID:         uid,
		RoomID:         rid,
		HotelID:        hid,
		CheckInDate:    time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
		CheckOutDate:   time.Date(2030, 1, 3, 0, 0, 0, 0, time.UTC),
		TotalPrice:     200,
		Status:         entity.BookingStatusConfirmed,
		GuestCount:     2,
		Room:           &entity.Room{BaseEntity: entity.BaseEntity{ID: rid}, HotelID: hid},
		Hotel:          &entity.Hotel{BaseEntity: entity.BaseEntity{ID: hid}, Name: "H", City: "C"},
		User:           &entity.User{BaseEntity: entity.BaseEntity{ID: uid}, Email: "u@x.com"},
	}
	out := BookingFromEntity(b)
	require.NotNil(t, out.Room)
	require.NotNil(t, out.Hotel)
	require.NotNil(t, out.User)
	require.Equal(t, "H", out.Hotel.Name)
	require.Equal(t, "u@x.com", out.User.Email)
}

func TestUserFromEntity(t *testing.T) {
	id := uuid.New()
	u := &entity.User{
		BaseEntity: entity.BaseEntity{ID: id, CreatedAt: time.Unix(2, 0).UTC()},
		Email: "e@e.com", FirstName: "F", Role: entity.RoleAdmin, IsActive: true,
	}
	out := UserFromEntity(u)
	require.Equal(t, id.String(), out.ID)
	require.Equal(t, "admin", out.Role)
}

func TestHotelsFromEntitiesAndBookingsFromEntities(t *testing.T) {
	id := uuid.New()
	hlist := []*entity.Hotel{{BaseEntity: entity.BaseEntity{ID: id}, Name: "A"}}
	hr := HotelsFromEntities(hlist)
	require.Len(t, hr, 1)

	bid := uuid.New()
	uid := uuid.New()
	blist := []*entity.Booking{{BaseEntity: entity.BaseEntity{ID: bid}, UserID: uid, RoomID: id, HotelID: id}}
	br := BookingsFromEntities(blist)
	require.Len(t, br, 1)
}

func TestRoomPointersToResponse(t *testing.T) {
	id := uuid.New()
	hid := uuid.New()
	list := []*entity.Room{{BaseEntity: entity.BaseEntity{ID: id}, HotelID: hid, RoomNumber: "1", RoomType: entity.RoomTypeDouble}}
	out := RoomPointersToResponse(list)
	require.Len(t, out, 1)
	require.Equal(t, "double", out[0].RoomType)
}

func TestRoomFromEntity(t *testing.T) {
	id := uuid.New()
	hid := uuid.New()
	r := &entity.Room{
		BaseEntity: entity.BaseEntity{ID: id, CreatedAt: time.Unix(3, 0).UTC()},
		HotelID: hid, RoomNumber: "1", RoomType: entity.RoomTypeSingle,
		PricePerNight: 50, Capacity: 1, IsAvailable: true,
	}
	out := RoomFromEntity(r)
	require.Equal(t, id.String(), out.ID)
	require.Equal(t, "single", out.RoomType)
}
