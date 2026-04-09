// internal/application/dto/common_dto.go
package dto

// PaginatedMeta describes pagination for list responses
type PaginatedMeta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// PaginatedResponse wraps list data with pagination metadata
type PaginatedResponse struct {
	Data interface{}   `json:"data"`
	Meta PaginatedMeta `json:"meta"`
}

// HotelPage is the JSON shape for paginated hotel list responses (matches PaginatedResponse).
type HotelPage struct {
	Data []HotelResponse `json:"data"`
	Meta PaginatedMeta   `json:"meta"`
}

// RoomPage is the JSON shape for paginated room list responses.
type RoomPage struct {
	Data []RoomResponse `json:"data"`
	Meta PaginatedMeta  `json:"meta"`
}

// BookingPage is the JSON shape for paginated booking list responses.
type BookingPage struct {
	Data []BookingResponse `json:"data"`
	Meta PaginatedMeta     `json:"meta"`
}
