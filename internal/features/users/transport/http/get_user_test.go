package users_transport_http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	core_auth_jwt "github.com/compositemannn/GoMarket/internal/core/auth"
	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"github.com/stretchr/testify/require"
)

func TestGetUser(t *testing.T) {
	phone := "+79994532112"

	expectedUser := core_domain.User{
		ID:           1,
		Role:         "buyer",
		Name:         "Ali",
		Email:        "test@example.ru",
		PhoneNumber:  &phone,
		Status:       "active",
		PasswordHash: "secret_hash",
		CreatedAt: time.Date(
			2027, 1, 1, 12, 0, 0, 0, time.UTC,
		),
	}

	testCases := []struct {
		name         string
		authorized   bool
		serviceErr   error
		expectCall   bool
		expectedCode int
		expectedBody string
	}{
		{
			name:         "success",
			authorized:   true,
			expectCall:   true,
			expectedCode: http.StatusOK,
			expectedBody: `{
				"id":1,
				"role":"buyer",
				"name":"Ali",
				"email":"test@example.ru",
				"phone":"+79994532112",
				"status":"active",
				"created_at":"2027-01-01T12:00:00Z"
			}`,
		},
		{
			name:         "missing_user_id",
			expectedCode: http.StatusUnauthorized,
			expectedBody: `{"message":"unauthorized"}`,
		},
		{
			name:         "unauthorized",
			authorized:   true,
			serviceErr:   core_errors.ErrUnauthorized,
			expectCall:   true,
			expectedCode: http.StatusUnauthorized,
			expectedBody: `{"message":"unauthorized"}`,
		},
		{
			name:         "not_found",
			authorized:   true,
			serviceErr:   core_errors.ErrNotFound,
			expectCall:   true,
			expectedCode: http.StatusNotFound,
			expectedBody: `{"message":"not found"}`,
		},
		{
			name:         "internal_error",
			authorized:   true,
			serviceErr:   errors.New("unexpected error"),
			expectCall:   true,
			expectedCode: http.StatusInternalServerError,
			expectedBody: `{"message":"internal server error"}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			called := false

			service := MockUsersService{
				GetUserFunc: func(
					ctx context.Context,
					userID int64,
				) (core_domain.User, error) {
					called = true

					require.Equal(t, int64(1), userID)

					return expectedUser, tc.serviceErr
				},
			}

			handler := NewUsersHTTPHandler(&service, nil)

			r := httptest.NewRequest(
				http.MethodGet,
				"/users/me",
				nil,
			)

			r = withTestLogger(r)

			if tc.authorized {
				r = r.WithContext(
					core_auth_jwt.WithUserID(r.Context(), 1),
				)
			}

			w := httptest.NewRecorder()

			handler.GetUser(w, r)

			require.Equal(t, tc.expectCall, called)
			require.Equal(t, tc.expectedCode, w.Code)
			require.Equal(t, "application/json", w.Header().Get("Content-Type"))
			require.JSONEq(t, tc.expectedBody, w.Body.String())
		})
	}
}
