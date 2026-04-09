// internal/infrastructure/database/seeder.go
package database

import (
	"context"
	"log"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/config"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
)

// Seeder handles database seeding
type Seeder struct {
	db     *Database
	config *config.Config
}

// NewSeeder creates a new seeder
func NewSeeder(db *Database, config *config.Config) *Seeder {
	return &Seeder{
		db:     db,
		config: config,
	}
}

// SeedAdmin creates the default admin user if it doesn't exist
func (s *Seeder) SeedAdmin(ctx context.Context) error {
	var existingAdmin entity.User

	result := s.db.WithContext(ctx).Where("email = ?", s.config.Admin.Email).First(&existingAdmin)
	if result.Error == nil {
		log.Println("Admin user already exists, skipping seed")
		return nil
	}

	admin, err := entity.NewUser(
		s.config.Admin.Email,
		s.config.Admin.Password,
		"System",
		"Admin",
		"",
		entity.RoleAdmin,
	)
	if err != nil {
		return err
	}

	if err := s.db.WithContext(ctx).Create(admin).Error; err != nil {
		return err
	}

	log.Printf("Admin user created with email: %s", s.config.Admin.Email)
	return nil
}

// SeedSampleData creates sample hotels and rooms for development
func (s *Seeder) SeedSampleData(ctx context.Context) error {
	if !s.config.Server.IsDevelopment() {
		return nil
	}

	// Check if data already exists
	var hotelCount int64
	s.db.WithContext(ctx).Model(&entity.Hotel{}).Count(&hotelCount)
	if hotelCount > 0 {
		log.Println("Sample data already exists, skipping seed")
		return nil
	}

	// Sample hotels
	hotels := []entity.Hotel{
		{
			Name:        "Grand Plaza Hotel",
			Description: "A luxurious 5-star hotel in the heart of downtown",
			Address:     "123 Main Street",
			City:        "New York",
			Country:     "USA",
			Rating:      4.8,
			IsActive:    true,
		},
		{
			Name:        "Seaside Resort",
			Description: "Beautiful beachfront resort with stunning ocean views",
			Address:     "456 Beach Road",
			City:        "Miami",
			Country:     "USA",
			Rating:      4.5,
			IsActive:    true,
		},
		{
			Name:        "Mountain Lodge",
			Description: "Cozy mountain retreat perfect for skiing and hiking",
			Address:     "789 Mountain View Drive",
			City:        "Denver",
			Country:     "USA",
			Rating:      4.3,
			IsActive:    true,
		},
	}

	for i := range hotels {
		hotels[i].BaseEntity.BeforeCreate()
		if err := s.db.WithContext(ctx).Create(&hotels[i]).Error; err != nil {
			return err
		}

		// Create rooms for each hotel
		rooms := []entity.Room{
			{
				HotelID:       hotels[i].ID,
				RoomNumber:    "101",
				RoomType:      entity.RoomTypeSingle,
				Description:   "Comfortable single room",
				PricePerNight: 99.99,
				Capacity:      1,
				IsAvailable:   true,
			},
			{
				HotelID:       hotels[i].ID,
				RoomNumber:    "102",
				RoomType:      entity.RoomTypeDouble,
				Description:   "Spacious double room",
				PricePerNight: 149.99,
				Capacity:      2,
				IsAvailable:   true,
			},
			{
				HotelID:       hotels[i].ID,
				RoomNumber:    "201",
				RoomType:      entity.RoomTypeSuite,
				Description:   "Luxury suite with city views",
				PricePerNight: 299.99,
				Capacity:      4,
				IsAvailable:   true,
			},
		}

		for j := range rooms {
			rooms[j].BaseEntity.BeforeCreate()
			if err := s.db.WithContext(ctx).Create(&rooms[j]).Error; err != nil {
				return err
			}
		}
	}

	log.Println("Sample data seeded successfully")
	return nil
}

// Run runs all seeders
func (s *Seeder) Run(ctx context.Context) error {
	if err := s.SeedAdmin(ctx); err != nil {
		return err
	}

	if err := s.SeedSampleData(ctx); err != nil {
		return err
	}

	return nil
}
