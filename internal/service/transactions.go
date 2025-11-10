package service

import (
	"context"
	"fmt"
	"txnsys/internal/db"
	"txnsys/internal/dto"
	"txnsys/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TransactionsService struct{}

func (s *TransactionsService) CreateTransaction(ctx context.Context, req *dto.TransactionRequest) error {
	transaction := &models.Transaction{
		SourceAccountID:      req.SourceAccountID,
		DestinationAccountID: req.DestinationAccountID,
		Status:               models.TransactionStatusCompleted,
		Amount:               req.Amount,
		Description:          "Transaction created",
	}

	db := db.GetDB().WithContext(ctx)
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(transaction).Error; err != nil {
			return err
		}

		sourceAccount := &models.Account{ID: req.SourceAccountID}
		err := tx.Model(&sourceAccount).Clauses(clause.Returning{}).
			UpdateColumn("balance", gorm.Expr("balance - ?", req.Amount)).
			Scan(&sourceAccount).Error

		if err != nil {
			return err
		}

		destinationAccount := &models.Account{ID: req.DestinationAccountID}
		err = tx.Model(&destinationAccount).Clauses(clause.Returning{}).
			UpdateColumn("balance", gorm.Expr("balance + ?", req.Amount)).
			Scan(&destinationAccount).Error
		if err != nil {
			return err
		}

		transactionHistories := []models.TransactionHistory{{
			TransactionID: transaction.ID,
			AccountID:     req.SourceAccountID,
			Amount:        req.Amount.Neg(), // Negative for source account (debit)
			BalanceAfter:  sourceAccount.Balance,
		}, {
			TransactionID: transaction.ID,
			AccountID:     req.DestinationAccountID,
			Amount:        req.Amount, // Positive for destination account (credit)
			BalanceAfter:  destinationAccount.Balance,
		}}

		if err := tx.Create(transactionHistories).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		transaction.Status = models.TransactionStatusFailed
		transaction.Description = "Transaction failed"
		if err := db.Save(transaction).Error; err != nil {
			return err
		}
		return fmt.Errorf("failed to create transaction: %w", err)
	}
	return nil
}
