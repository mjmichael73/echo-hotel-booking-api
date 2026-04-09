// tests/mocks/token_service_mock.go
package mocks

import (
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"github.com/mjmichael73/echo-hotel-booking-api/internal/application/port"
	"github.com/mjmichael73/echo-hotel-booking-api/internal/domain/entity"
)

// MockTokenService is a mock implementation of port.TokenService
type MockTokenService struct {
	mock.Mock
}

func (m *MockTokenService) Generate(userID uuid.UUID, email string, role entity.Role) (string, int64, error) {
	args := m.Called(userID, email, role)
	return args.String(0), args.Get(1).(int64), args.Error(2)
}

func (m *MockTokenService) Parse(tokenString string) (*port.TokenClaims, error) {
	args := m.Called(tokenString)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*port.TokenClaims), args.Error(1)
}
