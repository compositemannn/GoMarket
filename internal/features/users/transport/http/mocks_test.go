package users_transport_http

import (
	"context"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	users_service "github.com/compositemannn/GoMarket/internal/features/users/service"
)

type MockUsersService struct {
	CreateUserFunc func(
		context.Context,
		users_service.CreateUserInput,
	) (core_domain.User, error)

	LoginUserFunc func(
		context.Context,
		users_service.LoginUserInput,
	) (string, error)

	GetUserFunc func(
		context.Context,
		int64,
	) (core_domain.User, error)

	ChangePasswordFunc func(
		context.Context,
		int64,
		users_service.ChangePasswordInput,
	) error

	PatchUserFunc func(
		context.Context,
		int64,
		users_service.PatchUserInput,
	) (core_domain.User, error)

	DeleteUserFunc func(
		context.Context,
		int64,
		users_service.DeleteUserInput,
	) error
}

func (m *MockUsersService) CreateUser(
	ctx context.Context,
	input users_service.CreateUserInput,
) (core_domain.User, error) {
	return m.CreateUserFunc(ctx, input)
}

func (m *MockUsersService) LoginUser(
	ctx context.Context,
	input users_service.LoginUserInput,
) (string, error) {
	return m.LoginUserFunc(ctx, input)
}

func (m *MockUsersService) GetUser(
	ctx context.Context,
	userID int64,
) (core_domain.User, error) {
	return m.GetUserFunc(ctx, userID)
}

func (m *MockUsersService) ChangePassword(
	ctx context.Context,
	userID int64,
	input users_service.ChangePasswordInput,
) error {
	return m.ChangePasswordFunc(ctx, userID, input)
}

func (m *MockUsersService) PatchUser(
	ctx context.Context,
	userID int64,
	input users_service.PatchUserInput,
) (core_domain.User, error) {
	return m.PatchUserFunc(ctx, userID, input)
}

func (m *MockUsersService) DeleteUser(
	ctx context.Context,
	userID int64,
	input users_service.DeleteUserInput,
) error {
	return m.DeleteUserFunc(ctx, userID, input)
}

var _ UsersService = (*MockUsersService)(nil) // проверка состояния соответсвования интерфейсу на этапе компиляции
