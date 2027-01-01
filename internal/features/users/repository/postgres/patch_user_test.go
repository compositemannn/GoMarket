package users_postgres_repository

// Проверка частичного обновления данных пользователя,
// сохранения неизменяемых полей и обработки конфликтов.

import (
	"context"
	"testing"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"github.com/stretchr/testify/require"
)

func TestPatchUser(t *testing.T) {
	ctx := context.Background()

	t.Run("update name", func(t *testing.T) {
		resetDB(t)

		user := testUser()
		id := insertUser(t, user)

		patch := core_domain.UserPatch{
			Name:      strPtr("New Name"),
			NameIsSet: true,
		}

		updated, err := testRepo.PatchUser(
			ctx, id, user.PasswordHash, patch,
		)

		require.NoError(t, err)
		require.Equal(t, "New Name", updated.Name)
		require.Equal(t, user.Email, updated.Email)
		require.Equal(t, user.PhoneNumber, updated.PhoneNumber)
		require.NotNil(t, updated.UpdatedAt)
		require.Equal(t, updated, readUser(t, id))
	})

	t.Run("update all fields", func(t *testing.T) {
		resetDB(t)

		user := testUser()
		id := insertUser(t, user)

		patch := core_domain.UserPatch{
			Name:             strPtr("New Name"),
			NameIsSet:        true,
			Email:            strPtr("new@example.com"),
			EmailIsSet:       true,
			PhoneNumber:      strPtr("+79997654321"),
			PhoneNumberIsSet: true,
		}

		updated, err := testRepo.PatchUser(
			ctx, id, user.PasswordHash, patch,
		)

		require.NoError(t, err)
		require.Equal(t, *patch.Name, updated.Name)
		require.Equal(t, *patch.Email, updated.Email)
		require.Equal(t, patch.PhoneNumber, updated.PhoneNumber)
		require.Equal(t, updated, readUser(t, id))
	})

	t.Run("remove phone", func(t *testing.T) {
		resetDB(t)

		user := testUser()
		id := insertUser(t, user)

		patch := core_domain.UserPatch{
			PhoneNumber:      nil,
			PhoneNumberIsSet: true,
		}

		updated, err := testRepo.PatchUser(
			ctx, id, user.PasswordHash, patch,
		)

		require.NoError(t, err)
		require.Nil(t, updated.PhoneNumber)
		require.Nil(t, readUser(t, id).PhoneNumber)
	})

	t.Run("duplicate email", func(t *testing.T) {
		resetDB(t)

		user := testUser()
		id := insertUser(t, user)

		another := testUser()
		another.Email = "another@example.com"
		another.PhoneNumber = nil

		insertUser(t, another)

		patch := core_domain.UserPatch{
			Email:      &another.Email,
			EmailIsSet: true,
		}

		_, err := testRepo.PatchUser(
			ctx, id, user.PasswordHash, patch,
		)

		require.ErrorIs(t, err, core_errors.ErrConflict)
		require.Equal(t, user.Email, readUser(t, id).Email)
	})

	t.Run("wrong password", func(t *testing.T) {
		resetDB(t)

		user := testUser()
		id := insertUser(t, user)

		patch := core_domain.UserPatch{
			Name:      strPtr("New Name"),
			NameIsSet: true,
		}

		_, err := testRepo.PatchUser(
			ctx, id, "wrong_hash", patch,
		)

		require.ErrorIs(t, err, core_errors.ErrConflict)
		require.Equal(t, user.Name, readUser(t, id).Name)
	})

	t.Run("deleted user", func(t *testing.T) {
		resetDB(t)

		user := testUser()
		user.Status = "deleted"

		id := insertUser(t, user)

		patch := core_domain.UserPatch{
			Name:      strPtr("New Name"),
			NameIsSet: true,
		}

		_, err := testRepo.PatchUser(
			ctx, id, user.PasswordHash, patch,
		)

		require.ErrorIs(t, err, core_errors.ErrConflict)
		require.Equal(t, user.Name, readUser(t, id).Name)
	})
}
