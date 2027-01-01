package users_service

import (
	"context"
	"errors"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
)

func (s *UsersService) GetUser(
	ctx context.Context,
	userID int64,
) (core_domain.User, error) {
	if userID <= 0 {
		return core_domain.User{}, core_errors.ErrUnauthorized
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

	return userDomain, nil
}
