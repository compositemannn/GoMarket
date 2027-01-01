package users_postgres_repository

// Проверка создания пользователя, сохранения данных в БД,
// поддержки NULL для телефона и обработки дубликатов email и телефона.

import (
	"context"
	"testing"

	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"github.com/stretchr/testify/require"
)

func TestCreateUser(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		resetDB(t)

		user := testUser()

		created, err := testRepo.CreateUser(ctx, user)

		require.NoError(t, err)
		require.NotZero(t, created.ID)
		require.NotZero(t, created.CreatedAt)

		require.Equal(t, user.Name, created.Name)
		require.Equal(t, user.Email, created.Email)
		require.Equal(t, user.Role, created.Role)
		require.Equal(t, user.Status, created.Status)
		require.Equal(t, user.PasswordHash, created.PasswordHash)
		require.Equal(t, user.PhoneNumber, created.PhoneNumber)

		require.Equal(t, created, readUser(t, created.ID))
	})

	t.Run("without phone", func(t *testing.T) {
		resetDB(t)

		user := testUser()
		user.PhoneNumber = nil

		created, err := testRepo.CreateUser(ctx, user)

		require.NoError(t, err)
		require.Nil(t, created.PhoneNumber)
		require.Nil(t, readUser(t, created.ID).PhoneNumber)
	})

	t.Run("duplicate email", func(t *testing.T) {
		resetDB(t)

		user := testUser()
		insertUser(t, user)

		user.PhoneNumber = nil

		_, err := testRepo.CreateUser(ctx, user)

		require.ErrorIs(t, err, core_errors.ErrConflict)
	})

	t.Run("duplicate phone", func(t *testing.T) {
		resetDB(t)

		user := testUser()
		insertUser(t, user)

		user.Email = "another@example.com"

		_, err := testRepo.CreateUser(ctx, user)

		require.ErrorIs(t, err, core_errors.ErrConflict)
	})
}
