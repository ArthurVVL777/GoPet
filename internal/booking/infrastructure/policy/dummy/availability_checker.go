package dummy

import (
	"clean-arch-coworking/internal/booking/application"
	"clean-arch-coworking/internal/booking/domain"
	"context"
	"github.com/google/uuid"
)

// TODO: replace with real availability check against booking repository.
// Current implementation always returns nil, allowing double-bookings.
type AvailabilityChecker struct {
	repo application.BookingRepo
}

func NewAvailabilityChecker(repo application.BookingRepo) *AvailabilityChecker {
	return &AvailabilityChecker{repo: repo}
}
func (a *AvailabilityChecker) CheckAvailability(ctx context.Context, roomID uuid.UUID, slot domain.DateRange) error {
	bookings, err := a.repo.GetByRoom(ctx, roomID, slot)
	if err != nil {
		return err
	}

	for _, b := range bookings {
		
		if b.IsCancelled() {
			continue
		}

		if b.Slot().IsOverlapping(slot) {
			return domain.ErrRoomNotAvailable
		}
	}
	return nil
}
