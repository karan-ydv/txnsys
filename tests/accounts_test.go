package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"txnsys/internal/dto"
	"txnsys/internal/server"

	"github.com/go-resty/resty/v2"
	"github.com/shopspring/decimal"
)

func TestCreateAccount(t *testing.T) {
	teardown := setupTest(t)
	defer teardown()

	serverAddress := server.GetServerAddress()
	client := resty.New()

	t.Run("successful account creation", func(t *testing.T) {
		req := dto.CreateAccountRequest{
			AccountId: 1,
			Balance:   decimal.NewFromFloat(100.50),
		}

		response, err := client.R().
			SetHeader("Content-Type", "application/json").
			SetBody(req).
			Post(fmt.Sprintf("http://%s/accounts", serverAddress))

		if err != nil {
			t.Fatalf("Failed to create account: %v", err)
		}
		if response.StatusCode() != http.StatusCreated {
			t.Fatalf("Expected status code %d, got %d", http.StatusCreated, response.StatusCode())
		}

		var account dto.GetAccountResponse
		err = json.Unmarshal(response.Body(), &account)
		if err != nil {
			t.Fatalf("Failed to unmarshal response: %v", err)
		}
		if account.AccountId != 1 {
			t.Fatalf("Expected account ID 1, got %d", account.AccountId)
		}
		if !account.Balance.Equal(decimal.NewFromFloat(100.50)) {
			t.Fatalf("Expected balance 100.50, got %s", account.Balance.String())
		}
	})

	t.Run("duplicate account creation should fail", func(t *testing.T) {
		req := dto.CreateAccountRequest{
			AccountId: 1,
			Balance:   decimal.NewFromFloat(200.00),
		}

		response, err := client.R().
			SetHeader("Content-Type", "application/json").
			SetBody(req).
			Post(fmt.Sprintf("http://%s/accounts", serverAddress))

		if err != nil {
			t.Fatalf("Failed to create account: %v", err)
		}
		if response.StatusCode() != http.StatusBadRequest {
			t.Fatalf("Expected status code %d, got %d", http.StatusBadRequest, response.StatusCode())
		}
	})

	t.Run("missing required fields should fail", func(t *testing.T) {
		req := map[string]interface{}{
			"balance": "100.00",
		}

		response, err := client.R().
			SetHeader("Content-Type", "application/json").
			SetBody(req).
			Post(fmt.Sprintf("http://%s/accounts", serverAddress))

		if err != nil {
			t.Fatalf("Failed to create account: %v", err)
		}
		if response.StatusCode() != http.StatusBadRequest {
			t.Fatalf("Expected status code %d, got %d", http.StatusBadRequest, response.StatusCode())
		}
	})
}

func TestGetAccount(t *testing.T) {
	teardown := setupTest(t)
	defer teardown()

	serverAddress := server.GetServerAddress()
	client := resty.New()

	// First create an account
	createReq := dto.CreateAccountRequest{
		AccountId: 2,
		Balance:   decimal.NewFromFloat(500.75),
	}

	_, err := client.R().
		SetHeader("Content-Type", "application/json").
		SetBody(createReq).
		Post(fmt.Sprintf("http://%s/accounts", serverAddress))
	if err != nil {
		t.Fatalf("Failed to create account: %v", err)
	}

	t.Run("successful account retrieval", func(t *testing.T) {
		response, err := client.R().
			Get(fmt.Sprintf("http://%s/accounts/2", serverAddress))

		if err != nil {
			t.Fatalf("Failed to get account: %v", err)
		}
		if response.StatusCode() != http.StatusOK {
			t.Fatalf("Expected status code %d, got %d", http.StatusOK, response.StatusCode())
		}

		var account dto.GetAccountResponse
		err = json.Unmarshal(response.Body(), &account)
		if err != nil {
			t.Fatalf("Failed to unmarshal response: %v", err)
		}
		if account.AccountId != 2 {
			t.Fatalf("Expected account ID 2, got %d", account.AccountId)
		}
		if !account.Balance.Equal(decimal.NewFromFloat(500.75)) {
			t.Fatalf("Expected balance 500.75, got %s", account.Balance.String())
		}
	})

	t.Run("non-existent account should return 404", func(t *testing.T) {
		response, err := client.R().
			Get(fmt.Sprintf("http://%s/accounts/999", serverAddress))

		if err != nil {
			t.Fatalf("Failed to get account: %v", err)
		}
		if response.StatusCode() != http.StatusNotFound {
			t.Fatalf("Expected status code %d, got %d", http.StatusNotFound, response.StatusCode())
		}
	})

	t.Run("invalid account ID format should return 400", func(t *testing.T) {
		response, err := client.R().
			Get(fmt.Sprintf("http://%s/accounts/invalid", serverAddress))

		if err != nil {
			t.Fatalf("Failed to get account: %v", err)
		}
		if response.StatusCode() != http.StatusBadRequest {
			t.Fatalf("Expected status code %d, got %d", http.StatusBadRequest, response.StatusCode())
		}
	})
}
