package users_service

import (
	"context"
	"errors"
	"testing"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"golang.org/x/crypto/bcrypt"
)

func TestChangePassword(t *testing.T) {
	oldPassword := "OldPassword123"
	newPassword := "NewPassword123"

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(oldPassword), bcrypt.MinCost,
	)
	if err != nil {
		t.Fatal(err)
	}

	activeUser := core_domain.User{
		ID:           1,
		Status:       "active",
		PasswordHash: string(hash),
	}

	deletedUser := activeUser
	deletedUser.Status = "deleted"

	validInput := ChangePasswordInput{
		OldPassword: oldPassword,
		NewPassword: newPassword,
	}

	wrongPasswordInput := validInput
	wrongPasswordInput.OldPassword = "WrongPassword123"

	repoErr := errors.New("database error")

	testCases := []struct {
		name            string
		input           ChangePasswordInput
		repoUser        core_domain.User
		getErr          error
		changeErr       error
		wantErr         error
		wantGetCalls    int
		wantChangeCalls int
	}{
		{
			name:    "invalid input",
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name:         "user not found",
			input:        validInput,
			getErr:       core_errors.ErrNotFound,
			wantErr:      core_errors.ErrNotFound,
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
			name:         "deleted user",
			input:        validInput,
			repoUser:     deletedUser,
			wantErr:      core_errors.ErrUnauthorized,
			wantGetCalls: 1,
		},
		{
			name:         "wrong old password",
			input:        wrongPasswordInput,
			repoUser:     activeUser,
			wantErr:      core_errors.ErrUnauthorized,
			wantGetCalls: 1,
		},
		{
			name:            "repository update error",
			input:           validInput,
			repoUser:        activeUser,
			changeErr:       repoErr,
			wantErr:         repoErr,
			wantGetCalls:    1,
			wantChangeCalls: 1,
		},
		{
			name:            "password update conflict",
			input:           validInput,
			repoUser:        activeUser,
			changeErr:       core_errors.ErrConflict,
			wantErr:         core_errors.ErrConflict,
			wantGetCalls:    1,
			wantChangeCalls: 1,
		},
		{
			name:            "successful password change",
			input:           validInput,
			repoUser:        activeUser,
			wantGetCalls:    1,
			wantChangeCalls: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			getCalls := 0
			changeCalls := 0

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

				ChangePasswordFunc: func(
					ctx context.Context,
					userID int64,
					oldPasswordHash string,
					newPasswordHash string,
				) error {
					changeCalls++

					if userID != 1 {
						t.Errorf("unexpected user ID: %d", userID)
					}

					if oldPasswordHash != tc.repoUser.PasswordHash {
						t.Error("unexpected old password hash")
					}

					if newPasswordHash == oldPasswordHash {
						t.Error("password hash was not changed")
					}

					err := bcrypt.CompareHashAndPassword(
						[]byte(newPasswordHash),
						[]byte(tc.input.NewPassword),
					)
					if err != nil {
						t.Errorf("invalid new password hash: %v", err)
					}

					return tc.changeErr
				},
			}

			service := NewUsersService(repo, nil)

			err := service.ChangePassword(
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

			if changeCalls != tc.wantChangeCalls {
				t.Errorf("expected %d change calls, got %d",
					tc.wantChangeCalls, changeCalls)
			}
		})
	}
}
