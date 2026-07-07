package domain_test

import (
	"testing"
	"time"

	"clean-arch-coworking/internal/booking/domain"
)

func mustDateRange(t *testing.T, from, to time.Time) domain.DateRange {
	t.Helper()
	dr, err := domain.NewDateRange(from, to)
	if err != nil {
		t.Fatalf("unexpected error creating date range: %v", err)
	}
	return dr
}

func TestNewDateRange(t *testing.T) {
	tests := []struct {
		name    string
		from    time.Time
		to      time.Time
		wantErr error
	}{
		{
			name: "valid",
			from: time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC),
			to:   time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC),
		},
		{
			name:    "reversed",
			from:    time.Date(2026, 3, 1, 14, 0, 0, 0, time.UTC),
			to:      time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC),
			wantErr: domain.ErrInvalidRange,
		},
		{
			name:    "zero_from",
			from:    time.Time{},
			to:      time.Now(),
			wantErr: domain.ErrInvalidRange,
		},
		{
			name:    "zero_to",
			from:    time.Now(),
			to:      time.Time{},
			wantErr: domain.ErrInvalidRange,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dr, err := domain.NewDateRange(tt.from, tt.to)

			if err != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr != nil {
				return
			}
			if dr.From != tt.from || dr.To != tt.to {
				t.Error("date range fields do not match inputs")
			}
		})
	}
}

func TestDateRange_IsOverlapping(t *testing.T) {
	tests := []struct {
		name string
		a    domain.DateRange
		b    domain.DateRange
		want bool
	}{
		{
			name: "overlapping",
			a: mustDateRange(t,
				time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC),
				time.Date(2026, 3, 1, 14, 0, 0, 0, time.UTC),
			),
			b: mustDateRange(t,
				time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC),
				time.Date(2026, 3, 1, 16, 0, 0, 0, time.UTC),
			),
			want: true,
		},
		{
			name: "adjacent_not_overlapping",
			a: mustDateRange(t,
				time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC),
				time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC),
			),
			b: mustDateRange(t,
				time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC),
				time.Date(2026, 3, 1, 14, 0, 0, 0, time.UTC),
			),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.IsOverlapping(tt.b); got != tt.want {
				t.Errorf("expected IsOverlapping=%v, got %v", tt.want, got)
			}
		})
	}
}
