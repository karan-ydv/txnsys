package test

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"txnsys/internal/db"
	"txnsys/internal/server"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

var testServer *http.Server

func RunMigrationsUp() error {
	sqlDB, err := db.GetDB().DB()
	if err != nil {
		return fmt.Errorf("failed to get sql db: %w", err)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("failed to set goose dialect: %w", err)
	}

	// Set the embedded filesystem as the base for migrations
	goose.SetBaseFS(db.Migrations)

	if err := goose.Up(sqlDB, "migrations"); err != nil {
		return fmt.Errorf("failed to run migrations up: %w", err)
	}

	return nil
}

func RunMigrationsDown() error {
	sqlDB, err := db.GetDB().DB()
	if err != nil {
		return fmt.Errorf("failed to get sql db: %w", err)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("failed to set goose dialect: %w", err)
	}

	// Set the embedded filesystem as the base for migrations
	goose.SetBaseFS(db.Migrations)

	if err := goose.DownTo(sqlDB, "migrations", 0); err != nil {
		return fmt.Errorf("failed to run migrations down: %w", err)
	}

	return nil
}

// StartTestServer starts the test server in a goroutine
// Note: This function should be called after setting test environment variables
// The config and db packages will be initialized when server.BuildRouter() is called
// (since server imports controllers which import services which import db)
// IMPORTANT: SetupTestEnvironment() must be called BEFORE this function to set env vars
func StartTestServer() error {
	router := server.BuildRouter()
	addr := server.GetServerAddress()
	testServer = server.BuildHTTPServer(addr, router)

	// Start server in a goroutine
	go func() {
		if err := testServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Test server error: %v\n", err)
		}
	}()

	// Give server a moment to start
	time.Sleep(100 * time.Millisecond)

	return nil
}

func StopTestServer() error {
	if testServer == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := testServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to shutdown test server: %w", err)
	}

	return nil
}

func GetTestServer() *http.Server {
	return testServer
}
