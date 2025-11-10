package tests

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	"txnsys/internal/server"
	"txnsys/internal/test"

	"github.com/go-resty/resty/v2"
)

func setupTest(_ *testing.T) func() {
	fmt.Println("Setup for test")
	if err := test.RunMigrationsUp(); err != nil {
		fmt.Printf("Failed to run migrations up: %v\n", err)
		os.Exit(1)
	}

	return func() {
		fmt.Println("Teardown for test")
		if err := test.RunMigrationsDown(); err != nil {
			fmt.Printf("Failed to run migrations down: %v\n", err)
			os.Exit(1)
		}
	}
}

func TestMain(m *testing.M) {

	if err := test.StartTestServer(); err != nil {
		fmt.Printf("Failed to start test server: %v\n", err)
		os.Exit(1)
	}

	code := m.Run()

	if err := test.StopTestServer(); err != nil {
		fmt.Printf("Failed to stop test server: %v\n", err)
	}

	os.Exit(code)
}

func TestHealthEndpoint(t *testing.T) {
	teardown := setupTest(t)
	defer teardown()

	serverAddress := server.GetServerAddress()

	response, err := resty.New().R().Get(fmt.Sprintf("http://%s/health", serverAddress))
	if err != nil {
		t.Fatalf("Failed to get health: %v", err)
	}

	if response.StatusCode() != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, response.StatusCode())
	}

	if string(response.Body()) != "ok" {
		t.Fatalf("Expected body %s, got %s", "ok", response.Body())
	}
}
