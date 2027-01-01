package users_postgres_repository

// Проверка поиска пользователя по email и номеру телефона,
// а также обработки отсутствующего пользователя.

import (
	"context"
	"testing"

	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"github.com/stretchr/testify/require"
)

func TestGetUserByLogin(t *testing.T) {
	ctx := context.Background()

	t.Run("by email", func(t *testing.T) {
		resetDB(t)

		user := testUser()
		id := insertUser(t, user)

		found, err := testRepo.GetUserByLogin(ctx, user.Email)

		require.NoError(t, err)
		require.Equal(t, readUser(t, id), found)
	})

	t.Run("by phone", func(t *testing.T) {
		resetDB(t)

		user := testUser()
		id := insertUser(t, user)

		found, err := testRepo.GetUserByLogin(
			ctx, *user.PhoneNumber,
		)

		require.NoError(t, err)
		require.Equal(t, readUser(t, id), found)
	})

	t.Run("not found", func(t *testing.T) {
		resetDB(t)

		_, err := testRepo.GetUserByLogin(
			ctx, "unknown@example.com",
		)

		require.ErrorIs(t, err, core_errors.ErrNotFound)
	})
}
