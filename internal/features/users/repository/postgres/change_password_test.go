package users_postgres_repository

// Проверка изменения пароля и обработки конфликтов:
// неверный пароль, отсутствующий или удалённый пользователь.

import (
	"context"
	"testing"

	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"github.com/stretchr/testify/require"
)

func TestChangePassword(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		resetDB(t)

		user := testUser()
		id := insertUser(t, user)

		err := testRepo.ChangePassword(
			ctx, id, user.PasswordHash, "new_hash",
		)

		require.NoError(t, err)
		require.Equal(t, "new_hash", readUser(t, id).PasswordHash)
	})

	t.Run("wrong password", func(t *testing.T) {
		resetDB(t)

		user := testUser()
		id := insertUser(t, user)

		err := testRepo.ChangePassword(
			ctx, id, "wrong_hash", "new_hash",
		)

		require.ErrorIs(t, err, core_errors.ErrConflict)
		require.Equal(t, user.PasswordHash, readUser(t, id).PasswordHash)
	})

	t.Run("user not found", func(t *testing.T) {
		resetDB(t)

		err := testRepo.ChangePassword(
			ctx, 999, "test_hash", "new_hash",
		)

		require.ErrorIs(t, err, core_errors.ErrConflict)
	})

	t.Run("deleted user", func(t *testing.T) {
		resetDB(t)

		user := testUser()
		user.Status = "deleted"

		id := insertUser(t, user)

		err := testRepo.ChangePassword(
			ctx, id, user.PasswordHash, "new_hash",
		)

		require.ErrorIs(t, err, core_errors.ErrConflict)
		require.Equal(t, user.PasswordHash, readUser(t, id).PasswordHash)
	})
}
