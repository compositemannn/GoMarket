package users_postgres_repository

// Вспомогательные функции для подготовки тестовых данных
// и независимой проверки состояния базы данных.

import (
	"context"
	"testing"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	"github.com/stretchr/testify/require"
)

func strPtr(value string) *string {
	return &value
}

func testUser() core_domain.User {
	return core_domain.User{
		Name:         "Test User",
		Email:        "test@example.com",
		PasswordHash: "test_hash",
		Role:         "buyer",
		Status:       "active",
		PhoneNumber:  strPtr("+79991234567"),
	}
}

func insertUser(t *testing.T, user core_domain.User) int64 {
	t.Helper()

	var id int64

	err := testPool.QueryRow(
		context.Background(),
		`INSERT INTO gomarket.users
		(role, name, status, email, password_hash, phone)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`,
		user.Role,
		user.Name,
		user.Status,
		user.Email,
		user.PasswordHash,
		user.PhoneNumber,
	).Scan(&id)

	require.NoError(t, err)

	return id
}

func readUser(t *testing.T, id int64) core_domain.User {
	t.Helper()

	var user core_domain.User

	err := testPool.QueryRow(
		context.Background(),
		`SELECT id, role, password_hash, email, phone,
		        status, name, created_at, updated_at
		FROM gomarket.users WHERE id = $1`,
		id,
	).Scan(
		&user.ID,
		&user.Role,
		&user.PasswordHash,
		&user.Email,
		&user.PhoneNumber,
		&user.Status,
		&user.Name,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	require.NoError(t, err)

	return user
}
