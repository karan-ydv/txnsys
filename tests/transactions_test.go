package tests

import (
	"fmt"
	"net/http"
	"testing"

	"txnsys/internal/dto"
	"txnsys/internal/server"

	"github.com/go-resty/resty/v2"
	"github.com/shopspring/decimal"
)

func TestCreateTransaction(t *testing.T) {
	teardown := setupTest(t)
	defer teardown()

	serverAddress := server.GetServerAddress()
	client := resty.New()

	// Setup: Create two accounts for testing
	account1 := dto.CreateAccountRequest{
		AccountId: 10,
		Balance:   decimal.NewFromFloat(1000.00),
	}
	account2 := dto.CreateAccountRequest{
		AccountId: 11,
		Balance:   decimal.NewFromFloat(500.00),
	}

	_, err := client.R().
		SetHeader("Content-Type", "application/json").
		SetBody(account1).
		Post(fmt.Sprintf("http://%s/accounts", serverAddress))
	if err != nil {
		t.Fatalf("Failed to create account 1: %v", err)
	}

	_, err = client.R().
		SetHeader("Content-Type", "application/json").
		SetBody(account2).
		Post(fmt.Sprintf("http://%s/accounts", serverAddress))
	if err != nil {
		t.Fatalf("Failed to create account 2: %v", err)
	}

	t.Run("successful transaction creation", func(t *testing.T) {
		req := dto.TransactionRequest{
			SourceAccountID:      10,
			DestinationAccountID: 11,
			Amount:               decimal.NewFromFloat(100.50),
		}

		response, err := client.R().
			SetHeader("Content-Type", "application/json").
			SetBody(req).
			Post(fmt.Sprintf("http://%s/transactions", serverAddress))

		if err != nil {
			t.Fatalf("Failed to create transaction: %v", err)
		}
		if response.StatusCode() != http.StatusCreated {
			t.Fatalf("Expected status code %d, got %d", http.StatusCreated, response.StatusCode())
		}
	})

	t.Run("transaction with zero amount should fail", func(t *testing.T) {
		req := dto.TransactionRequest{
			SourceAccountID:      10,
			DestinationAccountID: 11,
			Amount:               decimal.Zero,
		}

		response, err := client.R().
			SetHeader("Content-Type", "application/json").
			SetBody(req).
			Post(fmt.Sprintf("http://%s/transactions", serverAddress))

		if err != nil {
			t.Fatalf("Failed to create transaction: %v", err)
		}
		if response.StatusCode() != http.StatusBadRequest {
			t.Fatalf("Expected status code %d, got %d", http.StatusBadRequest, response.StatusCode())
		}
	})

	t.Run("transaction with negative amount should fail", func(t *testing.T) {
		req := dto.TransactionRequest{
			SourceAccountID:      10,
			DestinationAccountID: 11,
			Amount:               decimal.NewFromFloat(-50.00),
		}

		response, err := client.R().
			SetHeader("Content-Type", "application/json").
			SetBody(req).
			Post(fmt.Sprintf("http://%s/transactions", serverAddress))

		if err != nil {
			t.Fatalf("Failed to create transaction: %v", err)
		}
		if response.StatusCode() != http.StatusBadRequest {
			t.Fatalf("Expected status code %d, got %d", http.StatusBadRequest, response.StatusCode())
		}
	})

	t.Run("transaction with same source and destination should fail", func(t *testing.T) {
		req := dto.TransactionRequest{
			SourceAccountID:      10,
			DestinationAccountID: 10,
			Amount:               decimal.NewFromFloat(50.00),
		}

		response, err := client.R().
			SetHeader("Content-Type", "application/json").
			SetBody(req).
			Post(fmt.Sprintf("http://%s/transactions", serverAddress))

		if err != nil {
			t.Fatalf("Failed to create transaction: %v", err)
		}
		if response.StatusCode() != http.StatusBadRequest {
			t.Fatalf("Expected status code %d, got %d", http.StatusBadRequest, response.StatusCode())
		}
	})

	t.Run("transaction with non-existent source account should fail", func(t *testing.T) {
		req := dto.TransactionRequest{
			SourceAccountID:      999,
			DestinationAccountID: 11,
			Amount:               decimal.NewFromFloat(50.00),
		}

		response, err := client.R().
			SetHeader("Content-Type", "application/json").
			SetBody(req).
			Post(fmt.Sprintf("http://%s/transactions", serverAddress))

		if err != nil {
			t.Fatalf("Failed to create transaction: %v", err)
		}
		if response.StatusCode() != http.StatusBadRequest {
			t.Fatalf("Expected status code %d, got %d", http.StatusBadRequest, response.StatusCode())
		}
	})

	t.Run("transaction with insufficient balance should fail", func(t *testing.T) {
		// Account 10 should have around 900 after previous transaction
		req := dto.TransactionRequest{
			SourceAccountID:      10,
			DestinationAccountID: 11,
			Amount:               decimal.NewFromFloat(10000.00), // More than available
		}

		response, err := client.R().
			SetHeader("Content-Type", "application/json").
			SetBody(req).
			Post(fmt.Sprintf("http://%s/transactions", serverAddress))

		if err != nil {
			t.Fatalf("Failed to create transaction: %v", err)
		}
		if response.StatusCode() != http.StatusBadRequest {
			t.Fatalf("Expected status code %d, got %d", http.StatusBadRequest, response.StatusCode())
		}
	})
}
