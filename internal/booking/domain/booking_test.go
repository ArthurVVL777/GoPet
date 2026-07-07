package domain_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"clean-arch-coworking/internal/booking/domain"
)

func validSlot(t *testing.T) domain.DateRange {
	t.Helper()
	from := time.Now().Add(24 * time.Hour)
	to := from.Add(2 * time.Hour)
	slot, err := domain.NewDateRange(from, to)
	if err != nil {
		t.Fatalf("unexpected error creating date range: %v", err)
	}
	return slot
}

func TestBooking_NewBooking(t *testing.T) {
	price := domain.NewMoney(500, "USD")

	tests := []struct {
		name       string
		slot       func(t *testing.T) domain.DateRange
		wantErr    error
		wantStatus domain.BookingStatus
		wantEvents int
	}{
		{
			name:       "success",
			slot:       validSlot,
			wantErr:    nil,
			wantStatus: domain.Pending,
			wantEvents: 1,
		},
		{
			name:    "error_invalid_slot",
			slot:    func(t *testing.T) domain.DateRange { return domain.DateRange{} },
			wantErr: domain.ErrInvalidRange,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			booking, err := domain.NewBooking(uuid.New(), uuid.New(), tt.slot(t), price)

			if err != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr != nil {
				return
			}
			if booking.Status() != tt.wantStatus {
				t.Errorf("expected status %v, got %v", tt.wantStatus, booking.Status())
			}
			if len(booking.PullEvents()) != tt.wantEvents {
				t.Errorf("expected %d event(s), got %d", tt.wantEvents, len(booking.PullEvents()))
			}
		})
	}
}

func TestBooking_ConfirmPayment(t *testing.T) {
	slot := validSlot(t)
	price := domain.NewMoney(100, "USD")

	tests := []struct {
		name    string
		setup   func() *domain.Booking
		txID    string
		wantErr error
		wantSt  domain.BookingStatus
	}{
		{
			name: "success",
			setup: func() *domain.Booking {
				b, _ := domain.NewBooking(uuid.New(), uuid.New(), slot, price)
				_ = b.PullEvents()
				return b
			},
			txID:    "tx-123",
			wantErr: nil,
			wantSt:  domain.Paid,
		},
		{
			name: "error_empty_tx_id",
			setup: func() *domain.Booking {
				b, _ := domain.NewBooking(uuid.New(), uuid.New(), slot, price)
				return b
			},
			txID:    "   ",
			wantErr: domain.ErrInvalidTransaction,
			wantSt:  domain.Pending,
		},
		{
			name: "error_already_paid",
			setup: func() *domain.Booking {
				b, _ := domain.NewBooking(uuid.New(), uuid.New(), slot, price)
				_ = b.ConfirmPayment("tx-001")
				return b
			},
			txID:    "tx-002",
			wantErr: domain.ErrWrongState,
			wantSt:  domain.Paid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := tt.setup()
			err := b.ConfirmPayment(tt.txID)

			if err != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if b.Status() != tt.wantSt {
				t.Errorf("expected status %v, got %v", tt.wantSt, b.Status())
			}
		})
	}
}

func TestBooking_Cancel(t *testing.T) {
	slot := validSlot(t)
	price := domain.NewMoney(100, "USD")

	tests := []struct {
		name    string
		setup   func() *domain.Booking
		wantErr error
		wantSt  domain.BookingStatus
	}{
		{
			name: "success_pending_to_cancelled",
			setup: func() *domain.Booking {
				b, _ := domain.NewBooking(uuid.New(), uuid.New(), slot, price)
				return b
			},
			wantErr: nil,
			wantSt:  domain.Cancelled,
		},
		{
			name: "error_paid_booking",
			setup: func() *domain.Booking {
				b, _ := domain.NewBooking(uuid.New(), uuid.New(), slot, price)
				_ = b.ConfirmPayment("tx-123")
				return b
			},
			wantErr: domain.ErrBookingAlreadyPaid,
			wantSt:  domain.Paid,
		},
		{
			name: "error_already_cancelled",
			setup: func() *domain.Booking {
				b, _ := domain.NewBooking(uuid.New(), uuid.New(), slot, price)
				_ = b.Cancel()
				return b
			},
			wantErr: domain.ErrAlreadyCancelled,
			wantSt:  domain.Cancelled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := tt.setup()
			err := b.Cancel()

			if err != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if b.Status() != tt.wantSt {
				t.Errorf("expected status %v, got %v", tt.wantSt, b.Status())
			}
		})
	}
}
