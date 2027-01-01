package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"github.com/jackc/pgx/v5"
)

func (r *UsersRepository) DeleteUser(
	ctx context.Context,
	userID int64,
	passwordHash string,
) error {
	ctxSQLQuery, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tx, err := r.pool.Begin(ctxSQLQuery)
	if err != nil {
		return fmt.Errorf("begin delete user transaction: %w", err)
	}
	defer tx.Rollback(ctxSQLQuery)

	query := `
		SELECT role
		FROM gomarket.users
		WHERE id = $1
			AND password_hash = $2
			AND status = 'active'
		FOR UPDATE; 
	` // FOR UPDATE - блокирует изменение найденной строки пользователя до завершения транзакции для других транзакций и запросов

	var role string

	row := tx.QueryRow(
		ctxSQLQuery,
		query,
		userID,
		passwordHash,
	)

	err = row.Scan(&role)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return core_errors.ErrConflict
		}
		return fmt.Errorf("select user for update: %w", err)
	}

	switch role {
	case "buyer":
		query = `
			SELECT EXISTS (
				SELECT 1
				FROM gomarket.orders
				WHERE buyer_id = $1
					AND status NOT IN ('delivered', 'cancelled')
			);
		`

	case "seller":
		query = `
			SELECT EXISTS (
				SELECT 1
				FROM gomarket.order_items
				WHERE seller_id = $1
					AND status = 'created'
			);
		`
	default:
		return fmt.Errorf("unexpected user role: %s", role)
	}

	var hasActiveOrders bool

	err = tx.QueryRow(
		ctxSQLQuery,
		query,
		userID,
	).Scan(&hasActiveOrders)
	if err != nil {
		return fmt.Errorf("check active orders: %w", err)
	}

	if hasActiveOrders {
		return core_errors.ErrConflict
	}

	switch role {
	case "buyer":
		query := `
			DELETE FROM gomarket.cart_items
			WHERE buyer_id = $1;
		`

		_, err := tx.Exec(ctxSQLQuery, query, userID)
		if err != nil {
			return fmt.Errorf("clear buyer cart: %w", err)
		}
	case "seller":
		query := `
			UPDATE gomarket.products
			SET status = 'deleted',
				updated_at = NOW()
			WHERE seller_id = $1
				AND status = 'active';
		`
		_, err := tx.Exec(ctxSQLQuery, query, userID)
		if err != nil {
			return fmt.Errorf("delete seller products: %w", err)
		}

		query = `
			DELETE FROM gomarket.cart_items
			WHERE product_id IN (
				SELECT id
				FROM gomarket.products
				WHERE seller_id = $1
			);
		`

		_, err = tx.Exec(ctxSQLQuery, query, userID)
		if err != nil {
			return fmt.Errorf("remove seller products from carts: %w", err)
		}
	}

	query = `
		UPDATE gomarket.users
		SET status = 'deleted',
			updated_at = NOW()
		WHERE id = $1;
	`

	_, err = tx.Exec(ctxSQLQuery, query, userID)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	if err := tx.Commit(ctxSQLQuery); err != nil {
		return fmt.Errorf("commit delete user transaction: %w", err)
	}

	return nil
}
