package users_postgres_repository

// Проверка получения пользователя по ID
// и обработки отсутствующей записи в БД.

import (
	"context"
	"testing"

	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"github.com/stretchr/testify/require"
)

func TestGetUserByUserID(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		resetDB(t)

		id := insertUser(t, testUser())

		found, err := testRepo.GetUserByUserID(ctx, id)

		require.NoError(t, err)
		require.Equal(t, readUser(t, id), found)
	})

	t.Run("not found", func(t *testing.T) {
		resetDB(t)

		_, err := testRepo.GetUserByUserID(ctx, 999)

		require.ErrorIs(t, err, core_errors.ErrNotFound)
	})
}
