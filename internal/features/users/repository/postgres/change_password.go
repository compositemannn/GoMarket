package users_postgres_repository

import (
	"context"
	"fmt"

	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
)

func (r *UsersRepository) ChangePassword(
	ctx context.Context,
	userID int64,
	oldPasswordHash string,
	newPasswordHash string,
) error {
	ctxSQLQuery, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	UPDATE gomarket.users
	SET password_hash = $1
	WHERE id = $3 AND password_hash = $2 AND status = 'active';
	`

	result, err := r.pool.Exec(
		ctxSQLQuery,
		query,
		newPasswordHash,
		oldPasswordHash,
		userID,
	)

	if err != nil {
		return fmt.Errorf("change password: %w", err)
	}

	if result.RowsAffected() == 0 { // измененные строки
		return core_errors.ErrConflict
	}

	return nil
}
