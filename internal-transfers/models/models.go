package models

import "github.com/shopspring/decimal"

type Account struct {
    AccountID int64           `json:"account_id"`
    Balance   decimal.Decimal `json:"balance"`
}

type CreateAccountRequest struct {
    AccountID      int64  `json:"account_id"`
    InitialBalance string `json:"initial_balance"`
}

type TransactionRequest struct {
    SourceAccountID      int64  `json:"source_account_id"`
    DestinationAccountID int64  `json:"destination_account_id"`
    Amount               string `json:"amount"`
}

type ErrorResponse struct {
    Error string `json:"error"`
}
