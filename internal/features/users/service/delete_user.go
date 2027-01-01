package users_service

import (
	"context"
	"errors"

	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"golang.org/x/crypto/bcrypt"
)

func (s *UsersService) DeleteUser(
	ctx context.Context,
	userID int64,
	input DeleteUserInput,
) error {
	err := input.Validate()
	if err != nil {
		return err
	}

	userDomain, err := s.usersRepository.GetUserByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			return core_errors.ErrUnauthorized
		}
		return err
	}

	if userDomain.Status != "active" {
		return core_errors.ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(userDomain.PasswordHash),
		[]byte(input.Password),
	); err != nil {
		return core_errors.ErrUnauthorized
	}

	return s.usersRepository.DeleteUser(
		ctx,
		userID,
		userDomain.PasswordHash,
	)
}
