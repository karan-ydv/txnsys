package dto

import "github.com/shopspring/decimal"

/*
{
"account_id": 123,
"balance": "100.23344"
}
*/

type CreateAccountRequest struct {
	AccountId uint            `json:"account_id" binding:"required"`
	Balance   decimal.Decimal `json:"initial_balance"`
}

/*
{
"source_account_id": 123,
"destination_account_id": 456,
"amount": "100.12345"
}
*/

type TransactionRequest struct {
	SourceAccountID      uint            `json:"source_account_id" binding:"required"`
	DestinationAccountID uint            `json:"destination_account_id" binding:"required,nefield=SourceAccountID"`
	Amount               decimal.Decimal `json:"amount" binding:"required"`
}

type GetAccountRequest struct {
	AccountId int `uri:"account_id" binding:"required"`
}
