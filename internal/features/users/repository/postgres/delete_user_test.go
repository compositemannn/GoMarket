package users_postgres_repository

// Проверка мягкого удаления покупателей и продавцов,
// очистки корзин, удаления товаров продавца
// и ограничений при наличии активных заказов.

import (
	"context"
	"testing"

	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"github.com/stretchr/testify/require"
)

func insertProduct(t *testing.T, sellerID int64) int64 {
	t.Helper()

	var id int64

	err := testPool.QueryRow(
		context.Background(),
		`INSERT INTO gomarket.products
		(price, category, name, status, stock, seller_id)
		VALUES (100, 'electronics', 'Test Product', 'active', 10, $1)
		RETURNING id`,
		sellerID,
	).Scan(&id)

	require.NoError(t, err)

	return id
}

func insertCartItem(t *testing.T, buyerID, productID int64) {
	t.Helper()

	_, err := testPool.Exec(
		context.Background(),
		`INSERT INTO gomarket.cart_items
		(quantity, buyer_id, product_id)
		VALUES (1, $1, $2)`,
		buyerID,
		productID,
	)

	require.NoError(t, err)
}

func insertOrder(t *testing.T, buyerID int64, status string) int64 {
	t.Helper()

	var id int64

	err := testPool.QueryRow(
		context.Background(),
		`INSERT INTO gomarket.orders (buyer_id, status, price)
		VALUES ($1, $2, 100)
		RETURNING id`,
		buyerID,
		status,
	).Scan(&id)

	require.NoError(t, err)

	return id
}

func insertOrderItem(
	t *testing.T,
	sellerID, orderID, productID int64,
) {
	t.Helper()

	_, err := testPool.Exec(
		context.Background(),
		`INSERT INTO gomarket.order_items
		(seller_id, order_id, product_id, status,
		quantity, price, category, name)
		VALUES ($1, $2, $3, 'created',
		1, 100, 'electronics', 'Test Product')`,
		sellerID,
		orderID,
		productID,
	)

	require.NoError(t, err)
}

func countRows(t *testing.T, query string, args ...any) int64 {
	t.Helper()

	var count int64

	err := testPool.QueryRow(
		context.Background(),
		query,
		args...,
	).Scan(&count)

	require.NoError(t, err)

	return count
}

func insertSeller(t *testing.T) int64 {
	t.Helper()

	seller := testUser()
	seller.Role = "seller"
	seller.Email = "seller@example.com"
	seller.PhoneNumber = nil

	return insertUser(t, seller)
}

func TestDeleteUser(t *testing.T) {
	ctx := context.Background()

	t.Run("delete buyer and clear cart", func(t *testing.T) {
		resetDB(t)

		buyer := testUser()
		buyerID := insertUser(t, buyer)

		sellerID := insertSeller(t)
		productID := insertProduct(t, sellerID)

		insertCartItem(t, buyerID, productID)

		err := testRepo.DeleteUser(
			ctx, buyerID, buyer.PasswordHash,
		)

		require.NoError(t, err)

		deleted := readUser(t, buyerID)

		require.Equal(t, "deleted", deleted.Status)
		require.NotNil(t, deleted.UpdatedAt)

		require.Zero(t, countRows(t,
			"SELECT COUNT(*) FROM gomarket.cart_items WHERE buyer_id = $1",
			buyerID,
		))
	})

	t.Run("delete seller and products", func(t *testing.T) {
		resetDB(t)

		buyerID := insertUser(t, testUser())
		sellerID := insertSeller(t)

		productID := insertProduct(t, sellerID)
		insertCartItem(t, buyerID, productID)

		err := testRepo.DeleteUser(
			ctx, sellerID, "test_hash",
		)

		require.NoError(t, err)
		require.Equal(t, "deleted", readUser(t, sellerID).Status)

		var status string

		err = testPool.QueryRow(
			ctx,
			"SELECT status FROM gomarket.products WHERE id = $1",
			productID,
		).Scan(&status)

		require.NoError(t, err)
		require.Equal(t, "deleted", status)

		require.Zero(t, countRows(t,
			"SELECT COUNT(*) FROM gomarket.cart_items WHERE product_id = $1",
			productID,
		))
	})

	t.Run("buyer has active order", func(t *testing.T) {
		resetDB(t)

		buyerID := insertUser(t, testUser())
		sellerID := insertSeller(t)
		productID := insertProduct(t, sellerID)

		insertCartItem(t, buyerID, productID)
		insertOrder(t, buyerID, "created")

		err := testRepo.DeleteUser(
			ctx, buyerID, "test_hash",
		)

		require.ErrorIs(t, err, core_errors.ErrConflict)
		require.Equal(t, "active", readUser(t, buyerID).Status)

		require.Equal(t, int64(1), countRows(t,
			"SELECT COUNT(*) FROM gomarket.cart_items WHERE buyer_id = $1",
			buyerID,
		))
	})

	t.Run("seller has active order item", func(t *testing.T) {
		resetDB(t)

		buyerID := insertUser(t, testUser())
		sellerID := insertSeller(t)

		productID := insertProduct(t, sellerID)
		orderID := insertOrder(t, buyerID, "created")

		insertOrderItem(t, sellerID, orderID, productID)

		err := testRepo.DeleteUser(
			ctx, sellerID, "test_hash",
		)

		require.ErrorIs(t, err, core_errors.ErrConflict)
		require.Equal(t, "active", readUser(t, sellerID).Status)

		require.Equal(t, int64(1), countRows(t,
			"SELECT COUNT(*) FROM gomarket.products WHERE seller_id = $1 AND status = 'active'",
			sellerID,
		))
	})

	t.Run("buyer has completed orders", func(t *testing.T) {
		resetDB(t)

		buyerID := insertUser(t, testUser())

		insertOrder(t, buyerID, "delivered")
		insertOrder(t, buyerID, "cancelled")

		err := testRepo.DeleteUser(
			ctx, buyerID, "test_hash",
		)

		require.NoError(t, err)
		require.Equal(t, "deleted", readUser(t, buyerID).Status)

		require.Equal(t, int64(2), countRows(t,
			"SELECT COUNT(*) FROM gomarket.orders WHERE buyer_id = $1",
			buyerID,
		))
	})

	t.Run("wrong password", func(t *testing.T) {
		resetDB(t)

		id := insertUser(t, testUser())

		err := testRepo.DeleteUser(ctx, id, "wrong_hash")

		require.ErrorIs(t, err, core_errors.ErrConflict)
		require.Equal(t, "active", readUser(t, id).Status)
	})

	t.Run("user not found", func(t *testing.T) {
		resetDB(t)

		err := testRepo.DeleteUser(ctx, 999, "test_hash")

		require.ErrorIs(t, err, core_errors.ErrConflict)
	})

	t.Run("already deleted", func(t *testing.T) {
		resetDB(t)

		user := testUser()
		user.Status = "deleted"

		id := insertUser(t, user)

		err := testRepo.DeleteUser(ctx, id, user.PasswordHash)

		require.ErrorIs(t, err, core_errors.ErrConflict)
	})
}
