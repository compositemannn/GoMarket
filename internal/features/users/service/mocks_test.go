package users_service

import (
	"context"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
)

// поля внутри структуры заменяют поведение слоя Repository
type MockUsersRepository struct {
	CreateUserFunc      func(context.Context, core_domain.User) (core_domain.User, error)
	GetUserByLoginFunc  func(context.Context, string) (core_domain.User, error)
	GetUserByUserIDFunc func(context.Context, int64) (core_domain.User, error)
	ChangePasswordFunc  func(context.Context, int64, string, string) error
	PatchUserFunc       func(context.Context, int64, string, core_domain.UserPatch) (core_domain.User, error)
	DeleteUserFunc      func(context.Context, int64, string) error
}

func (m *MockUsersRepository) CreateUser(
	ctx context.Context,
	user core_domain.User,
) (core_domain.User, error) {
	return m.CreateUserFunc(ctx, user)
}

func (m *MockUsersRepository) GetUserByLogin(
	ctx context.Context,
	login string,
) (core_domain.User, error) {
	return m.GetUserByLoginFunc(ctx, login)
}

func (m *MockUsersRepository) GetUserByUserID(
	ctx context.Context,
	userID int64,
) (core_domain.User, error) {
	return m.GetUserByUserIDFunc(ctx, userID)
}

func (m *MockUsersRepository) ChangePassword(
	ctx context.Context,
	userID int64,
	oldPasswordHash string,
	newPasswordHash string,
) error {
	return m.ChangePasswordFunc(
		ctx,
		userID,
		oldPasswordHash,
		newPasswordHash,
	)
}

func (m *MockUsersRepository) PatchUser(
	ctx context.Context,
	userID int64,
	passwordHash string,
	patch core_domain.UserPatch,
) (core_domain.User, error) {
	return m.PatchUserFunc(ctx, userID, passwordHash, patch)
}

func (m *MockUsersRepository) DeleteUser(
	ctx context.Context,
	userID int64,
	passwordHash string,
) error {
	return m.DeleteUserFunc(ctx, userID, passwordHash)
}

type MockTokenIssuer struct {
	GenerateAccessTokenFunc func(int64) (string, error)
}

func (m *MockTokenIssuer) GenerateAccessToken(
	userID int64,
) (string, error) {
	return m.GenerateAccessTokenFunc(userID)
}

var _ UsersRepository = (*MockUsersRepository)(nil)
var _ TokenIssuer = (*MockTokenIssuer)(nil)
