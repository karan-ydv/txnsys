package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type TransactionHistory struct {
	ID            uint            `gorm:"primaryKey" json:"id"`
	TransactionID uint            `gorm:"not null;index" json:"transaction_id"`
	AccountID     uint            `gorm:"not null;index" json:"account_id"`
	Amount        decimal.Decimal `gorm:"type:numeric(24,10);not null" json:"amount"`
	BalanceAfter  decimal.Decimal `gorm:"type:numeric(24,10);not null" json:"balance_after"`
	CreatedAt     time.Time       `json:"created_at"`
}

func (TransactionHistory) TableName() string {
	return "transaction_history"
}
