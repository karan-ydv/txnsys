package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusCompleted TransactionStatus = "completed"
	TransactionStatusFailed    TransactionStatus = "failed"
)

// Transaction represents a transaction between two accounts
type Transaction struct {
	ID                   uint              `gorm:"primaryKey" json:"id"`
	SourceAccountID      uint              `gorm:"not null;index" json:"source_account_id"`
	DestinationAccountID uint              `gorm:"not null;index" json:"destination_account_id"`
	Amount               decimal.Decimal   `gorm:"type:numeric(24,10);not null" json:"amount"`
	Status               TransactionStatus `gorm:"type:transaction_status;not null" json:"status"`
	Description          string            `gorm:"type:text;not null" json:"description"`
	CreatedAt            time.Time         `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt            time.Time         `gorm:"autoUpdateTime" json:"updated_at"`

	SourceAccount      Account `gorm:"foreignKey:SourceAccountID" json:"source_account"`
	DestinationAccount Account `gorm:"foreignKey:DestinationAccountID" json:"destination_account"`
}

func (Transaction) TableName() string {
	return "transactions"
}
