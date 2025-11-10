package service

import (
	"context"
	"errors"
	"fmt"
	"txnsys/internal/dto"
	"txnsys/internal/models"

	"txnsys/internal/db"

	"gorm.io/gorm"
)

type AccountsService struct{}

func (s *AccountsService) CreateAccount(ctx context.Context, req *dto.CreateAccountRequest) (*models.Account, error) {
	account := &models.Account{
		ID:      req.AccountId,
		Balance: req.Balance,
	}
	err := db.GetDB().WithContext(ctx).Create(account).Error
	if err != nil {
		return nil, fmt.Errorf("failed to create account: %w", err)
	}
	return account, err
}

func (s *AccountsService) GetAccount(ctx context.Context, id int) (*models.Account, error) {
	var account models.Account
	err := db.GetDB().WithContext(ctx).Where("id = ?", id).First(&account).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("account not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get account: %w", err)
	}
	return &account, nil
}
