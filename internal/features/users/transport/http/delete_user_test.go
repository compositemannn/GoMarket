package users_transport_http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	core_auth_jwt "github.com/compositemannn/GoMarket/internal/core/auth"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	users_service "github.com/compositemannn/GoMarket/internal/features/users/service"
	"github.com/stretchr/testify/require"
)

func TestDeleteUser(t *testing.T) {
	validBody := `{"password":"password123"}`

	testCases := []struct {
		name         string
		body         string
		authorized   bool
		serviceErr   error
		expectCall   bool
		expectedCode int
		expectedBody string
	}{
		{
			name:         "success",
			body:         validBody,
			authorized:   true,
			expectCall:   true,
			expectedCode: http.StatusNoContent,
		},
		{
			name:         "invalid_json",
			body:         `{`,
			authorized:   true,
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"message":"invalid argument"}`,
		},
		{
			name:         "missing_password",
			body:         `{}`,
			authorized:   true,
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"message":"invalid argument"}`,
		},
		{
			name:         "missing_user_id",
			body:         validBody,
			expectedCode: http.StatusUnauthorized,
			expectedBody: `{"message":"unauthorized"}`,
		},
		{
			name:         "wrong_password",
			body:         validBody,
			authorized:   true,
			serviceErr:   core_errors.ErrUnauthorized,
			expectCall:   true,
			expectedCode: http.StatusUnauthorized,
			expectedBody: `{"message":"unauthorized"}`,
		},
		{
			name:         "conflict",
			body:         validBody,
			authorized:   true,
			serviceErr:   core_errors.ErrConflict,
			expectCall:   true,
			expectedCode: http.StatusConflict,
			expectedBody: `{"message":"conflict"}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			called := false

			service := MockUsersService{
				DeleteUserFunc: func(
					ctx context.Context,
					userID int64,
					input users_service.DeleteUserInput,
				) error {
					called = true

					require.Equal(t, int64(1), userID)
					require.Equal(t, "password123", input.Password)

					return tc.serviceErr
				},
			}

			handler := NewUsersHTTPHandler(&service, nil)

			r := httptest.NewRequest(
				http.MethodDelete,
				"/users/me",
				strings.NewReader(tc.body),
			)

			r.Header.Set("Content-Type", "application/json")
			r = withTestLogger(r)

			if tc.authorized {
				r = r.WithContext(
					core_auth_jwt.WithUserID(r.Context(), 1),
				)
			}

			w := httptest.NewRecorder()

			handler.DeleteUser(w, r)

			require.Equal(t, tc.expectCall, called)
			require.Equal(t, tc.expectedCode, w.Code)

			if tc.expectedCode == http.StatusNoContent {
				require.Empty(t, w.Body.String())
			} else {
				require.Equal(t, "application/json", w.Header().Get("Content-Type"))
				require.JSONEq(t, tc.expectedBody, w.Body.String())
			}
		})
	}
}
