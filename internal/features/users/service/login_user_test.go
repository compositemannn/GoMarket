package users_service

import (
	"context"
	"errors"
	"testing"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"golang.org/x/crypto/bcrypt"
)

func TestLoginUser(t *testing.T) {
	password := "Password123"

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password), bcrypt.MinCost,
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

	validInput := LoginUserInput{
		Login:    "test@example.com",
		Password: password,
	}

	wrongPasswordInput := validInput
	wrongPasswordInput.Password = "WrongPassword123"

	repoErr := errors.New("database error")
	tokenErr := errors.New("token generation error")

	testCases := []struct {
		name           string
		input          LoginUserInput
		repoUser       core_domain.User
		repoErr        error
		tokenErr       error
		wantToken      string
		wantErr        error
		wantRepoCalls  int
		wantTokenCalls int
	}{
		{
			name:    "invalid input",
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name:          "user not found",
			input:         validInput,
			repoErr:       core_errors.ErrNotFound,
			wantErr:       core_errors.ErrUnauthorized,
			wantRepoCalls: 1,
		},
		{
			name:          "repository error",
			input:         validInput,
			repoErr:       repoErr,
			wantErr:       repoErr,
			wantRepoCalls: 1,
		},
		{
			name:          "deleted user",
			input:         validInput,
			repoUser:      deletedUser,
			wantErr:       core_errors.ErrUnauthorized,
			wantRepoCalls: 1,
		},
		{
			name:          "wrong password",
			input:         wrongPasswordInput,
			repoUser:      activeUser,
			wantErr:       core_errors.ErrUnauthorized,
			wantRepoCalls: 1,
		},
		{
			name:           "token generation error",
			input:          validInput,
			repoUser:       activeUser,
			tokenErr:       tokenErr,
			wantErr:        tokenErr,
			wantRepoCalls:  1,
			wantTokenCalls: 1,
		},
		{
			name:           "successful login",
			input:          validInput,
			repoUser:       activeUser,
			wantToken:      "test-access-token",
			wantRepoCalls:  1,
			wantTokenCalls: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repoCalls := 0
			tokenCalls := 0

			repo := &MockUsersRepository{
				GetUserByLoginFunc: func(
					ctx context.Context,
					login string,
				) (core_domain.User, error) {
					repoCalls++

					if login != tc.input.Login {
						t.Errorf("unexpected login: %s", login)
					}

					return tc.repoUser, tc.repoErr
				},
			}

			tokenIssuer := &MockTokenIssuer{
				GenerateAccessTokenFunc: func(
					userID int64,
				) (string, error) {
					tokenCalls++

					if userID != tc.repoUser.ID {
						t.Errorf("unexpected user ID: %d", userID)
					}

					if tc.tokenErr != nil {
						return "", tc.tokenErr
					}

					return "test-access-token", nil
				},
			}

			service := NewUsersService(repo, tokenIssuer)

			token, err := service.LoginUser(
				context.Background(),
				tc.input,
			)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("expected error %v, got %v", tc.wantErr, err)
			}

			if token != tc.wantToken {
				t.Errorf("expected token %q, got %q", tc.wantToken, token)
			}

			if repoCalls != tc.wantRepoCalls {
				t.Errorf("expected %d repo calls, got %d",
					tc.wantRepoCalls, repoCalls)
			}

			if tokenCalls != tc.wantTokenCalls {
				t.Errorf("expected %d token calls, got %d",
					tc.wantTokenCalls, tokenCalls)
			}
		})
	}
}
