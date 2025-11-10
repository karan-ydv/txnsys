package dto

import (
	"github.com/shopspring/decimal"
)

type GetAccountResponse struct {
	AccountId uint            `json:"account_id"`
	Balance   decimal.Decimal `json:"balance"`
}

/*
{
"account_id": 123,
"balance": "100.23344"
}
*/
