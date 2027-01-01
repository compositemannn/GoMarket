package users_postgres_repository

// Настройка тестового окружения: запуск PostgreSQL через
// Testcontainers, создание пула соединений, применение миграций,
// очистка БД между тестами и удаление контейнера.

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	core_postgres_pool "github.com/compositemannn/GoMarket/internal/core/repository/postgres/pool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

var (
	testPool *core_postgres_pool.ConnectionPool
	testRepo *UsersRepository
)

func TestMain(m *testing.M) { // автоматичеси вызовется при запуске go test
	os.Exit(runTests(m))
}

func runTests(m *testing.M) (code int) {
	fmt.Println("Setup")

	ctx := context.Background()

	postgresContainer, err := postgres.Run(
		ctx,
		"postgres:17",
		postgres.WithDatabase("gomarket_test"),
		postgres.WithUsername("test_user"),
		postgres.WithPassword("test_password"),
		postgres.BasicWaitStrategies(),
	)

	defer func() {
		if err := testcontainers.TerminateContainer(postgresContainer); err != nil {
			fmt.Printf("terminate container: %v\n", err)
			code = 1
		}

		fmt.Println("Cleanup")
	}()

	if err != nil {
		fmt.Printf("start container: %v\n", err)
		return 1
	}

	host, err := postgresContainer.Host(ctx)
	if err != nil {
		fmt.Printf("get host: %v\n", err)
		return 1
	}

	natPort, err := postgresContainer.MappedPort(ctx, "5432/tcp")
	if err != nil {
		fmt.Printf("get port: %v\n", err)
		return 1
	}

	config := core_postgres_pool.Config{
		Host:     host,
		Port:     natPort.Port(),
		User:     "test_user",
		Password: "test_password",
		Database: "gomarket_test",
		Timeout:  5 * time.Second,
	}

	pool, err := core_postgres_pool.NewConnectionPool(ctx, config)
	if err != nil {
		fmt.Printf("create pool: %v\n", err)
		return 1
	}

	defer pool.Close()

	migration, err := os.ReadFile(
		"../../../../../migrations/000001_init.up.sql",
	)
	if err != nil {
		fmt.Printf("read migration: %v\n", err)
		return 1
	}

	_, err = pool.Exec(ctx, string(migration))
	if err != nil {
		fmt.Printf("execute migration: %v\n", err)
		return 1
	}

	fmt.Println("Migration applied successfully")

	testPool = pool
	testRepo = NewUsersRepository(pool)

	return m.Run()
}

func resetDB(t *testing.T) { // перед каждым тестовым сценарием вызывается
	t.Helper()

	_, err := testPool.Exec(
		context.Background(),
		"TRUNCATE TABLE gomarket.users RESTART IDENTITY CASCADE",
	)
	if err != nil {
		t.Fatalf("reset database: %v", err)
	}
}
