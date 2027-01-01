package users_service

import (
	"context"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	"golang.org/x/crypto/bcrypt"
)

type UsersService struct {
	usersRepository UsersRepository
	tokenIssuer     TokenIssuer
}

type TokenIssuer interface {
	GenerateAccessToken(
		userID int64,
	) (string, error)
}

type UsersRepository interface {
	CreateUser(
		ctx context.Context,
		user core_domain.User,
	) (core_domain.User, error)

	GetUserByLogin(
		ctx context.Context,
		login string,
	) (core_domain.User, error)

	GetUserByUserID(
		ctx context.Context,
		userID int64,
	) (core_domain.User, error)

	ChangePassword(
		ctx context.Context,
		userID int64,
		oldPasswordHash string,
		newPasswordHash string,
	) error

	PatchUser(
		ctx context.Context,
		userID int64,
		passwordHash string,
		patch core_domain.UserPatch,
	) (core_domain.User, error)

	DeleteUser(
		ctx context.Context,
		userID int64,
		passwordHash string,
	) error
}

func NewUsersService(
	usersRepository UsersRepository,
	tokenIssuer TokenIssuer,
) *UsersService {
	return &UsersService{
		usersRepository: usersRepository,
		tokenIssuer:     tokenIssuer,
	}
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}
