package database

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/shopspring/decimal"
	"internal-transfers/models"
)

type AccountRepository struct {
	DB *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{DB: db}
}

func (r *AccountRepository) CreateAccount(ctx context.Context, id int64, initialBalance decimal.Decimal) error {
	_, err := r.DB.ExecContext(ctx,
		`INSERT INTO accounts (account_id, balance) VALUES ($1, $2)`,
		id, initialBalance,
	)
	if err != nil {
		return fmt.Errorf("create account: %w", err)
	}
	return nil
}

func (r *AccountRepository) GetAccount(ctx context.Context, id int64) (*models.Account, error) {
	var balanceStr string
	err := r.DB.QueryRowContext(ctx,
		`SELECT balance FROM accounts WHERE account_id = $1`,
		id,
	).Scan(&balanceStr)

	if err == sql.ErrNoRows {
		return nil, ErrAccountNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}

	bal, err := decimal.NewFromString(balanceStr)
	if err != nil {
		return nil, fmt.Errorf("parse balance: %w", err)
	}

	return &models.Account{
		AccountID: id,
		Balance:   bal,
	}, nil
}
