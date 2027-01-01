package users_service

import (
	"context"
	"errors"

	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"golang.org/x/crypto/bcrypt"
)

func (s *UsersService) LoginUser(
	ctx context.Context,
	input LoginUserInput,
) (string, error) {
	if err := input.Validate(); err != nil {
		return "", err
	}

	user, err := s.usersRepository.GetUserByLogin(ctx, input.Login)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			return "", core_errors.ErrUnauthorized
		}
		return "", err
	}

	if user.Status != "active" {
		return "", core_errors.ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(input.Password),
	); err != nil {
		return "", core_errors.ErrUnauthorized
	}

	accessToken, err := s.tokenIssuer.GenerateAccessToken(user.ID)
	if err != nil {
		return "", err
	}

	return accessToken, nil
}
