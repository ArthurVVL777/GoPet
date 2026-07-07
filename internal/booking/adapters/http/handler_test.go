package http

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"clean-arch-coworking/internal/booking/application/mocks"
	"clean-arch-coworking/internal/booking/domain"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

func TestBookingHandler_CancelBooking(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockBookingService(ctrl)
	h := &BookingHandler{svc: mockSvc, logger: slog.Default()}

	id := uuid.New()

	tests := []struct {
		name           string
		bookingID      string
		setupMock      func()
		expectedStatus int
	}{
		{
			name:      "success",
			bookingID: id.String(),
			setupMock: func() {
				mockSvc.EXPECT().
					CancelBooking(gomock.Any(), id).
					Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:      "error_not_found",
			bookingID: id.String(),
			setupMock: func() {
				mockSvc.EXPECT().
					CancelBooking(gomock.Any(), id).
					Return(domain.ErrBookingNotFound)
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:      "error_already_paid",
			bookingID: id.String(),
			setupMock: func() {
				mockSvc.EXPECT().
					CancelBooking(gomock.Any(), id).
					Return(domain.ErrWrongState)
			},
			expectedStatus: http.StatusConflict,
		},
		{
			name:      "invalid_uuid",
			bookingID: "bad-id",
			setupMock: func() {

			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			req := httptest.NewRequest("POST", "/bookings/"+tt.bookingID+"/cancel", nil)
			req.SetPathValue("id", tt.bookingID)
			w := httptest.NewRecorder()

			h.CancelBooking(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}
