package domain_test

import (
	"testing"

	"clean-arch-coworking/internal/booking/domain"
)

func TestNewMoney(t *testing.T) {
	tests := []struct {
		name         string
		amount       int64
		currency     string
		wantAmount   int64
		wantCurrency string
	}{
		{
			name:         "basic",
			amount:       1500,
			currency:     "EUR",
			wantAmount:   1500,
			wantCurrency: "EUR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := domain.NewMoney(tt.amount, tt.currency)
			if m.Amount != tt.wantAmount {
				t.Errorf("expected amount %d, got %d", tt.wantAmount, m.Amount)
			}
			if m.Currency != tt.wantCurrency {
				t.Errorf("expected currency %s, got %s", tt.wantCurrency, m.Currency)
			}
		})
	}
}

func TestMoney_Add(t *testing.T) {
	tests := []struct {
		name         string
		a            domain.Money
		b            domain.Money
		wantPanic    bool
		wantAmount   int64
		wantCurrency string
	}{
		{
			name:         "same_currency",
			a:            domain.NewMoney(100, "USD"),
			b:            domain.NewMoney(250, "USD"),
			wantAmount:   350,
			wantCurrency: "USD",
		},
		{
			name:      "currency_mismatch_panics",
			a:         domain.NewMoney(100, "USD"),
			b:         domain.NewMoney(200, "EUR"),
			wantPanic: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantPanic {
				defer func() {
					if r := recover(); r == nil {
						t.Error("expected panic on currency mismatch, got none")
					}
				}()
			}

			result := tt.a.Add(tt.b)

			if tt.wantPanic {
				t.Fatal("expected panic, but Add returned normally")
			}
			if result.Amount != tt.wantAmount {
				t.Errorf("expected amount %d, got %d", tt.wantAmount, result.Amount)
			}
			if result.Currency != tt.wantCurrency {
				t.Errorf("expected currency %s, got %s", tt.wantCurrency, result.Currency)
			}
		})
	}
}
