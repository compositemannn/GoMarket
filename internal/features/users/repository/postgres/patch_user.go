package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *UsersRepository) PatchUser(
	ctx context.Context,
	userID int64,
	passwordHash string,
	patch core_domain.UserPatch,
) (core_domain.User, error) {
	ctxSQLQuery, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	var setParts []string // части SQL-запроса
	var args []any        // значения дя параметров $1, $2 и тд

	if patch.EmailIsSet {
		args = append(args, patch.Email)
		setParts = append(setParts, fmt.Sprintf("email = $%d", len(args))) // len(args) - позволяет определить и подставить номер параметра
	}

	if patch.NameIsSet {
		args = append(args, patch.Name)
		setParts = append(setParts, fmt.Sprintf("name = $%d", len(args)))
	}

	if patch.PhoneNumberIsSet {
		args = append(args, patch.PhoneNumber)
		setParts = append(setParts, fmt.Sprintf("phone = $%d", len(args)))
	}

	setParts = append(setParts, "updated_at = NOW()")
	args = append(args, userID, passwordHash)

	query := fmt.Sprintf(`
		UPDATE gomarket.users
		SET %s
		WHERE id = $%d
		AND password_hash = $%d
		AND status = 'active'
		RETURNING id, role, password_hash, email, phone,
				status, name, created_at, updated_at;
	`,
		strings.Join(setParts, ", "),
		len(args)-1,
		len(args),
	)

	row := r.pool.QueryRow(ctxSQLQuery, query, args...)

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
			return core_domain.User{}, core_errors.ErrConflict
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return core_domain.User{}, core_errors.ErrConflict
		}

		return core_domain.User{}, fmt.Errorf("patch user: %w", err)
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
