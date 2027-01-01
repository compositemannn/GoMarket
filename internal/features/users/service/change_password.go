package users_service

import (
	"context"

	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"golang.org/x/crypto/bcrypt"
)

func (s *UsersService) ChangePassword(
	ctx context.Context,
	userID int64,
	input ChangePasswordInput,
) error {
	if err := input.Validate(); err != nil {
		return err
	}

	userDomain, err := s.usersRepository.GetUserByUserID(ctx, userID)
	if err != nil {
		return err
	}

	if userDomain.Status != "active" {
		return core_errors.ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(userDomain.PasswordHash),
		[]byte(input.OldPassword),
	); err != nil {
		return core_errors.ErrUnauthorized
	}

	newPasswordHash, err := HashPassword(input.NewPassword)
	if err != nil {
		return err
	}

	return s.usersRepository.ChangePassword(
		ctx,
		userID,
		userDomain.PasswordHash,
		newPasswordHash,
	)
}
