package users_service

import (
	"context"
	"errors"
	"reflect"
	"testing"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
)

func TestGetUser(t *testing.T) {
	repoErr := errors.New("database error")

	activeUser := core_domain.User{
		ID:     1,
		Status: "active",
	}

	deletedUser := core_domain.User{
		ID:     1,
		Status: "deleted",
	}

	testCases := []struct {
		name         string
		userID       int64
		repoUser     core_domain.User
		repoErr      error
		wantUser     core_domain.User
		wantErr      error
		wantRepoCall bool
	}{
		{
			name:    "zero user ID",
			userID:  0,
			wantErr: core_errors.ErrUnauthorized,
		},
		{
			name:    "negative user ID",
			userID:  -1,
			wantErr: core_errors.ErrUnauthorized,
		},
		{
			name:         "user not found",
			userID:       1,
			repoErr:      core_errors.ErrNotFound,
			wantErr:      core_errors.ErrUnauthorized,
			wantRepoCall: true,
		},
		{
			name:         "repository error",
			userID:       1,
			repoErr:      repoErr,
			wantErr:      repoErr,
			wantRepoCall: true,
		},
		{
			name:         "deleted user",
			userID:       1,
			repoUser:     deletedUser,
			wantErr:      core_errors.ErrUnauthorized,
			wantRepoCall: true,
		},
		{
			name:         "active user",
			userID:       1,
			repoUser:     activeUser,
			wantUser:     activeUser,
			wantRepoCall: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repoCalls := 0 // проверяем количество обращений к репозиторию
			// При невалидном ID сервис вообще не должен обращаться к нему

			repo := &MockUsersRepository{
				GetUserByUserIDFunc: func(
					ctx context.Context,
					userID int64,
				) (core_domain.User, error) {
					repoCalls++

					if userID != tc.userID {
						t.Errorf(
							"expected userID %d, got %d",
							tc.userID,
							userID,
						)
					}

					return tc.repoUser, tc.repoErr
				},
			}

			service := NewUsersService(repo, nil)

			user, err := service.GetUser(
				context.Background(),
				tc.userID,
			)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("expected error %v, got %v", tc.wantErr, err)
			}

			if !reflect.DeepEqual(user, tc.wantUser) {
				t.Errorf("expected user %+v, got %+v", tc.wantUser, user)
			}

			wantCalls := 0
			if tc.wantRepoCall {
				wantCalls = 1
			}

			if repoCalls != wantCalls {
				t.Errorf(
					"expected %d repository calls, got %d",
					wantCalls,
					repoCalls,
				)
			}
		})
	}
}
