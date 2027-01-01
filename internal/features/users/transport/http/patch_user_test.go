package users_transport_http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	core_auth_jwt "github.com/compositemannn/GoMarket/internal/core/auth"
	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	users_service "github.com/compositemannn/GoMarket/internal/features/users/service"
	"github.com/stretchr/testify/require"
)

func TestPatchUser(t *testing.T) {
	newName := "New Name"
	newEmail := "new@example.ru"
	newPhone := "+79994532112"

	expectedUser := core_domain.User{
		ID:           1,
		Role:         "buyer",
		Name:         newName,
		Email:        newEmail,
		PhoneNumber:  &newPhone,
		Status:       "active",
		PasswordHash: "secret_hash",
		CreatedAt: time.Date(
			2027, 1, 1, 12, 0, 0, 0, time.UTC,
		),
	}

	validBody := `{
		"password":"password123",
		"name":"New Name"
	}`

	validInput := users_service.PatchUserInput{
		Password:  "password123",
		Name:      &newName,
		NameIsSet: true,
	}

	successBody := `{
		"id":1,
		"role":"buyer",
		"name":"New Name",
		"email":"new@example.ru",
		"phone":"+79994532112",
		"status":"active",
		"created_at":"2027-01-01T12:00:00Z"
	}`

	testCases := []struct {
		name          string
		body          string
		authorized    bool
		expectedInput users_service.PatchUserInput
		serviceErr    error
		expectCall    bool
		expectedCode  int
		expectedBody  string
	}{
		{
			name:          "update_name",
			body:          validBody,
			authorized:    true,
			expectedInput: validInput,
			expectCall:    true,
			expectedCode:  http.StatusOK,
			expectedBody:  successBody,
		},
		{
			name: "update_all_fields",
			body: `{
				"password":"password123",
				"name":"New Name",
				"email":"new@example.ru",
				"phone":"+79994532112"
			}`,
			authorized: true,
			expectedInput: users_service.PatchUserInput{
				Password:         "password123",
				Name:             &newName,
				NameIsSet:        true,
				Email:            &newEmail,
				EmailIsSet:       true,
				PhoneNumber:      &newPhone,
				PhoneNumberIsSet: true,
			},
			expectCall:   true,
			expectedCode: http.StatusOK,
			expectedBody: successBody,
		},
		{
			name: "remove_phone",
			body: `{
				"password":"password123",
				"phone":null
			}`,
			authorized: true,
			expectedInput: users_service.PatchUserInput{
				Password:         "password123",
				PhoneNumber:      nil,
				PhoneNumberIsSet: true,
			},
			expectCall:   true,
			expectedCode: http.StatusOK,
			expectedBody: `{
				"id":1,
				"role":"buyer",
				"name":"New Name",
				"email":"new@example.ru",
				"phone":null,
				"status":"active",
				"created_at":"2027-01-01T12:00:00Z"
			}`,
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
			body:         `{"name":"New Name"}`,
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
			name:          "wrong_password",
			body:          validBody,
			authorized:    true,
			expectedInput: validInput,
			serviceErr:    core_errors.ErrUnauthorized,
			expectCall:    true,
			expectedCode:  http.StatusUnauthorized,
			expectedBody:  `{"message":"unauthorized"}`,
		},
		{
			name:          "conflict",
			body:          validBody,
			authorized:    true,
			expectedInput: validInput,
			serviceErr:    core_errors.ErrConflict,
			expectCall:    true,
			expectedCode:  http.StatusConflict,
			expectedBody:  `{"message":"conflict"}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			called := false

			service := MockUsersService{
				PatchUserFunc: func(
					ctx context.Context,
					userID int64,
					input users_service.PatchUserInput,
				) (core_domain.User, error) {
					called = true

					require.Equal(t, int64(1), userID)
					require.Equal(t, tc.expectedInput, input)

					user := expectedUser

					if input.PhoneNumberIsSet {
						user.PhoneNumber = input.PhoneNumber
					}

					return user, tc.serviceErr
				},
			}

			handler := NewUsersHTTPHandler(&service, nil)

			r := httptest.NewRequest(
				http.MethodPatch,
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

			handler.PatchUser(w, r)

			require.Equal(t, tc.expectCall, called)
			require.Equal(t, tc.expectedCode, w.Code)
			require.Equal(t, "application/json", w.Header().Get("Content-Type"))
			require.JSONEq(t, tc.expectedBody, w.Body.String())
		})
	}
}
