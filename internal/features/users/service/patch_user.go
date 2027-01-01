package users_service

import (
	"context"
	"errors"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"golang.org/x/crypto/bcrypt"
)

func (s *UsersService) PatchUser(
	ctx context.Context,
	userID int64,
	input PatchUserInput,
) (core_domain.User, error) {
	if err := input.Validate(); err != nil {
		return core_domain.User{}, err
	}

	userDomain, err := s.usersRepository.GetUserByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			return core_domain.User{}, core_errors.ErrUnauthorized
		}
		return core_domain.User{}, err
	}

	if userDomain.Status != "active" {
		return core_domain.User{}, core_errors.ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(userDomain.PasswordHash),
		[]byte(input.Password),
	); err != nil {
		return core_domain.User{}, core_errors.ErrUnauthorized
	}

	userPatch := core_domain.UserPatch{
		Email:            input.Email,
		EmailIsSet:       input.EmailIsSet,
		Name:             input.Name,
		NameIsSet:        input.NameIsSet,
		PhoneNumber:      input.PhoneNumber,
		PhoneNumberIsSet: input.PhoneNumberIsSet,
	}

	userDomain, err = s.usersRepository.PatchUser(
		ctx,
		userID,
		userDomain.PasswordHash,
		userPatch,
	)
	if err != nil {
		return core_domain.User{}, err
	}

	return userDomain, nil
}
