package users_transport_http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	users_service "github.com/compositemannn/GoMarket/internal/features/users/service"
	"github.com/stretchr/testify/require"
)

func TestLoginUser(t *testing.T) {
	validBody := `{
		"login":"test@example.ru",
		"password":"1234567890"
	}`

	testCases := []struct {
		name         string
		body         string
		serviceErr   error
		expectCall   bool
		expectedCode int
		expectedBody string
	}{
		{
			name:         "success",
			body:         validBody,
			expectCall:   true,
			expectedCode: http.StatusOK,
			expectedBody: `{"access_token":"test_token","token_type":"Bearer"}`,
		},
		{
			name:         "invalid_json",
			body:         `{`,
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"message":"invalid argument"}`,
		},
		{
			name:         "missing_password",
			body:         `{"login":"test@example.ru"}`,
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"message":"invalid argument"}`,
		},
		{
			name:         "unauthorized",
			body:         validBody,
			serviceErr:   core_errors.ErrUnauthorized,
			expectCall:   true,
			expectedCode: http.StatusUnauthorized,
			expectedBody: `{"message":"unauthorized"}`,
		},
		{
			name:         "internal_error",
			body:         validBody,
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
				LoginUserFunc: func(
					ctx context.Context,
					input users_service.LoginUserInput,
				) (string, error) {
					called = true

					require.Equal(t, "test@example.ru", input.Login)
					require.Equal(t, "1234567890", input.Password)

					return "test_token", tc.serviceErr
				},
			}

			handler := NewUsersHTTPHandler(&service, nil)

			r := httptest.NewRequest(
				http.MethodPost,
				"/auth/login",
				strings.NewReader(tc.body),
			)

			r.Header.Set("Content-Type", "application/json")
			r = withTestLogger(r)

			w := httptest.NewRecorder()

			handler.LoginUser(w, r)

			require.Equal(t, tc.expectCall, called)
			require.Equal(t, tc.expectedCode, w.Code)
			require.Equal(t, "application/json", w.Header().Get("Content-Type"))
			require.JSONEq(t, tc.expectedBody, w.Body.String())
		})
	}
}
