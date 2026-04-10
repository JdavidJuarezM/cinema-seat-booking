package booking

import "errors"

var (
	ErrSeatsAlreadyExists = errors.New("Seats already exists")
)

type MemoryStore struct {
	bookings map[string]Booking
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		bookings: map[string]Booking{},
	}
}

func (s *MemoryStore) Book(b Booking) error {
	if _, exists := s.bookings[b.SeatID]; exists {
		return ErrSeatsAlreadyExists
	}

	s.bookings[b.SeatID] = b
	return nil
}
func (s *MemoryStore) ListBookings(movieID string) []Booking {
	var result []Booking
	for _, b := range s.bookings {
		if b.SeatID == movieID {
			result = append(result, b)
		}
	}
	return result
}
