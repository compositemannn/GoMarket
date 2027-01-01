package users_transport_http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	users_service "github.com/compositemannn/GoMarket/internal/features/users/service"
	"github.com/stretchr/testify/require"
)

func TestCreateUser(t *testing.T) {
	phone := "+79994532112"

	validBody := `{
		"role":"seller",
		"email":"test@example.ru",
		"password":"1234567890",
		"phone":"+79994532112",
		"name":"Ali"
	}`

	expectedUser := core_domain.User{
		ID:           1,
		Role:         "seller",
		Email:        "test@example.ru",
		PhoneNumber:  &phone,
		Name:         "Ali",
		Status:       "active",
		PasswordHash: "secret_hash",
	}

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
			expectedCode: http.StatusCreated,
			expectedBody: `{
				"id":1,
				"role":"seller",
				"email":"test@example.ru",
				"phone":"+79994532112",
				"name":"Ali",
				"status":"active"
			}`,
		},
		{
			name:         "invalid_json",
			body:         `{`,
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"message":"invalid argument"}`,
		},
		{
			name:         "invalid_role",
			body:         `{"role":"admin","email":"test@example.ru","password":"1234567890","name":"Ali"}`,
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"message":"invalid argument"}`,
		},
		{
			name:         "invalid_email",
			body:         `{"role":"seller","email":"invalid","password":"1234567890","name":"Ali"}`,
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"message":"invalid argument"}`,
		},
		{
			name:         "conflict",
			body:         validBody,
			serviceErr:   core_errors.ErrConflict,
			expectCall:   true,
			expectedCode: http.StatusConflict,
			expectedBody: `{"message":"conflict"}`,
		},
		{
			name:         "internal_error",
			body:         validBody,
			serviceErr:   errors.New("database unavailable"),
			expectCall:   true,
			expectedCode: http.StatusInternalServerError,
			expectedBody: `{"message":"internal server error"}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			called := false

			service := MockUsersService{
				CreateUserFunc: func(
					ctx context.Context,
					input users_service.CreateUserInput,
				) (core_domain.User, error) {
					called = true

					require.Equal(t, "seller", input.Role)
					require.Equal(t, "test@example.ru", input.Email)
					require.Equal(t, "1234567890", input.Password)
					require.Equal(t, &phone, input.PhoneNumber)
					require.Equal(t, "Ali", input.Name)

					return expectedUser, tc.serviceErr
				},
			}

			handler := NewUsersHTTPHandler(&service, nil)

			r := httptest.NewRequest(
				http.MethodPost,
				"/auth/register",
				strings.NewReader(tc.body),
			)

			r.Header.Set("Content-Type", "application/json")
			r = withTestLogger(r)

			w := httptest.NewRecorder()

			handler.CreateUser(w, r)

			require.Equal(t, tc.expectCall, called)
			require.Equal(t, tc.expectedCode, w.Code)
			require.Equal(t, "application/json", w.Header().Get("Content-Type"))
			require.JSONEq(t, tc.expectedBody, w.Body.String())
		})
	}
}
