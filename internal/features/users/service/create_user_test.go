package users_service

import (
	"context"
	"errors"
	"reflect"
	"testing"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"golang.org/x/crypto/bcrypt"
)

func TestCreateUser(t *testing.T) {
	repoErr := errors.New("database error")

	buyerInput := CreateUserInput{
		Role:     "buyer",
		Email:    "buyer@example.com",
		Password: "Password123",
		Name:     "Test Buyer",
	}

	sellerInput := CreateUserInput{
		Role:     "seller",
		Email:    "seller@example.com",
		Password: "Password123",
		Name:     "Test Seller",
	}

	invalidInput := buyerInput
	invalidInput.Email = ""

	testCases := []struct {
		name      string
		input     CreateUserInput
		repoErr   error
		wantErr   error
		wantCalls int
	}{
		{
			name:      "invalid input",
			input:     invalidInput,
			wantErr:   core_errors.ErrInvalidArgument,
			wantCalls: 0,
		},
		{
			name:      "repository error",
			input:     buyerInput,
			repoErr:   repoErr,
			wantErr:   repoErr,
			wantCalls: 1,
		},
		{
			name:      "user already exists",
			input:     buyerInput,
			repoErr:   core_errors.ErrConflict,
			wantErr:   core_errors.ErrConflict,
			wantCalls: 1,
		},
		{
			name:      "create buyer successfully",
			input:     buyerInput,
			wantCalls: 1,
		},
		{
			name:      "create seller successfully",
			input:     sellerInput,
			wantCalls: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repoCalls := 0
			var expectedUser core_domain.User

			repo := &MockUsersRepository{
				CreateUserFunc: func(
					ctx context.Context,
					user core_domain.User,
				) (core_domain.User, error) {
					repoCalls++

					if user.Role != tc.input.Role {
						t.Errorf("unexpected role: %s", user.Role)
					}

					if user.Email != tc.input.Email {
						t.Errorf("unexpected email: %s", user.Email)
					}

					if user.Name != tc.input.Name {
						t.Errorf("unexpected name: %s", user.Name)
					}

					if !reflect.DeepEqual(
						user.PhoneNumber,
						tc.input.PhoneNumber,
					) {
						t.Error("unexpected phone number")
					}

					if user.Status != "active" {
						t.Errorf("unexpected status: %s", user.Status)
					}

					if user.PasswordHash == tc.input.Password {
						t.Error("password was not hashed")
					}

					err := bcrypt.CompareHashAndPassword(
						[]byte(user.PasswordHash),
						[]byte(tc.input.Password),
					)

					if err != nil {
						t.Errorf("invalid password hash: %v", err)
					}

					if tc.repoErr != nil {
						return core_domain.User{}, tc.repoErr
					}

					user.ID = 1
					expectedUser = user

					return user, nil
				},
			}

			service := NewUsersService(repo, nil)

			user, err := service.CreateUser(
				context.Background(),
				tc.input,
			)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf(
					"expected error %v, got %v",
					tc.wantErr,
					err,
				)
			}

			if !reflect.DeepEqual(user, expectedUser) {
				t.Error("returned user does not match expected user")
			}

			if repoCalls != tc.wantCalls {
				t.Errorf(
					"expected %d repository calls, got %d",
					tc.wantCalls,
					repoCalls,
				)
			}
		})
	}
}
