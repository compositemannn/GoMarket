package users_service

import (
	"context"
	"errors"
	"testing"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"golang.org/x/crypto/bcrypt"
)

func TestDeleteUser(t *testing.T) {
	password := "Password123"

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password), bcrypt.MinCost,
	)
	if err != nil {
		t.Fatal(err)
	}

	buyer := core_domain.User{
		ID:           1,
		Role:         "buyer",
		Status:       "active",
		PasswordHash: string(hash),
	}

	seller := buyer
	seller.Role = "seller"

	deletedUser := buyer
	deletedUser.Status = "deleted"

	validInput := DeleteUserInput{
		Password: password,
	}

	wrongPasswordInput := DeleteUserInput{
		Password: "WrongPassword123",
	}

	repoErr := errors.New("database error")

	testCases := []struct {
		name            string
		input           DeleteUserInput
		repoUser        core_domain.User
		getErr          error
		deleteErr       error
		wantErr         error
		wantGetCalls    int
		wantDeleteCalls int
	}{
		{
			name:    "invalid input",
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name:         "user not found",
			input:        validInput,
			getErr:       core_errors.ErrNotFound,
			wantErr:      core_errors.ErrUnauthorized,
			wantGetCalls: 1,
		},
		{
			name:         "repository lookup error",
			input:        validInput,
			getErr:       repoErr,
			wantErr:      repoErr,
			wantGetCalls: 1,
		},
		{
			name:         "already deleted user",
			input:        validInput,
			repoUser:     deletedUser,
			wantErr:      core_errors.ErrUnauthorized,
			wantGetCalls: 1,
		},
		{
			name:         "wrong password",
			input:        wrongPasswordInput,
			repoUser:     buyer,
			wantErr:      core_errors.ErrUnauthorized,
			wantGetCalls: 1,
		},
		{
			name:            "repository delete error",
			input:           validInput,
			repoUser:        buyer,
			deleteErr:       repoErr,
			wantErr:         repoErr,
			wantGetCalls:    1,
			wantDeleteCalls: 1,
		},
		{
			name:            "buyer deletion conflict",
			input:           validInput,
			repoUser:        buyer,
			deleteErr:       core_errors.ErrConflict,
			wantErr:         core_errors.ErrConflict,
			wantGetCalls:    1,
			wantDeleteCalls: 1,
		},
		{
			name:            "seller deletion conflict",
			input:           validInput,
			repoUser:        seller,
			deleteErr:       core_errors.ErrConflict,
			wantErr:         core_errors.ErrConflict,
			wantGetCalls:    1,
			wantDeleteCalls: 1,
		},
		{
			name:            "successful buyer deletion",
			input:           validInput,
			repoUser:        buyer,
			wantGetCalls:    1,
			wantDeleteCalls: 1,
		},
		{
			name:            "successful seller deletion",
			input:           validInput,
			repoUser:        seller,
			wantGetCalls:    1,
			wantDeleteCalls: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			getCalls := 0
			deleteCalls := 0

			repo := &MockUsersRepository{
				GetUserByUserIDFunc: func(
					ctx context.Context,
					userID int64,
				) (core_domain.User, error) {
					getCalls++

					if userID != 1 {
						t.Errorf("unexpected user ID: %d", userID)
					}

					return tc.repoUser, tc.getErr
				},

				DeleteUserFunc: func(
					ctx context.Context,
					userID int64,
					passwordHash string,
				) error {
					deleteCalls++

					if userID != 1 {
						t.Errorf("unexpected user ID: %d", userID)
					}

					if passwordHash != tc.repoUser.PasswordHash {
						t.Error("unexpected password hash")
					}

					return tc.deleteErr
				},
			}

			service := NewUsersService(repo, nil)

			err := service.DeleteUser(
				context.Background(),
				1,
				tc.input,
			)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("expected error %v, got %v", tc.wantErr, err)
			}

			if getCalls != tc.wantGetCalls {
				t.Errorf("expected %d get calls, got %d",
					tc.wantGetCalls, getCalls)
			}

			if deleteCalls != tc.wantDeleteCalls {
				t.Errorf("expected %d delete calls, got %d",
					tc.wantDeleteCalls, deleteCalls)
			}
		})
	}
}
