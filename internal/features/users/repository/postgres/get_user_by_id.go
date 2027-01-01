package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"github.com/jackc/pgx/v5"
)

func (r *UsersRepository) GetUserByUserID(
	ctx context.Context,
	userID int64,
) (core_domain.User, error) {
	ctxSQLQuery, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT id, role, password_hash, email, phone, status, name, created_at, updated_at
		FROM gomarket.users
		WHERE id = $1;
	`

	row := r.pool.QueryRow(
		ctxSQLQuery,
		query,
		userID,
	)

	var userModel UserModel
	err := row.Scan(
		&userModel.ID,
		&userModel.Role,
		&userModel.PasswordHash,
		&userModel.Email,
		&userModel.PhoneNumber,
		&userModel.Status,
		&userModel.Name,
		&userModel.CreatedAt,
		&userModel.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return core_domain.User{}, core_errors.ErrNotFound
		}

		return core_domain.User{}, fmt.Errorf("get user by id: %w", err)
	}

	userDomain := core_domain.NewUser(
		userModel.ID,
		userModel.Role,
		userModel.PasswordHash,
		userModel.Email,
		userModel.PhoneNumber,
		userModel.Status,
		userModel.Name,
		userModel.CreatedAt,
		userModel.UpdatedAt,
	)

	return userDomain, nil
}
