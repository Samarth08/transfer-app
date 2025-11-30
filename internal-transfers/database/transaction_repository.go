package database

import (
    "context"
    "database/sql"
    "fmt"

    "github.com/shopspring/decimal"
)

type TransactionRepository struct {
    DB *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
    return &TransactionRepository{DB: db}
}

// Transfer moves funds from sourceID to destID atomically with row-level locks.
func (r *TransactionRepository) Transfer(ctx context.Context, sourceID, destID int64, amount decimal.Decimal) error {
    if sourceID == destID {
        return ErrSameAccountTransfer
    }
    if amount.LessThanOrEqual(decimal.Zero) {
        return fmt.Errorf("amount must be positive")
    }

    tx, err := r.DB.BeginTx(ctx, &sql.TxOptions{
        Isolation: sql.LevelSerializable,
    })
    if err != nil {
        return fmt.Errorf("begin tx: %w", err)
    }
    defer func() { _ = tx.Rollback() }()

    // Lock source account
    var srcBalanceStr string
    err = tx.QueryRowContext(ctx,
        `SELECT balance FROM accounts WHERE account_id = $1 FOR UPDATE`,
        sourceID,
    ).Scan(&srcBalanceStr)
    if err == sql.ErrNoRows {
        return ErrAccountNotFound
    }
    if err != nil {
        return fmt.Errorf("select source: %w", err)
    }
    srcBalance, err := decimal.NewFromString(srcBalanceStr)
    if err != nil {
        return fmt.Errorf("parse source balance: %w", err)
    }

    // Lock destination account
    var dstBalanceStr string
    err = tx.QueryRowContext(ctx,
        `SELECT balance FROM accounts WHERE account_id = $1 FOR UPDATE`,
        destID,
    ).Scan(&dstBalanceStr)
    if err == sql.ErrNoRows {
        return ErrAccountNotFound
    }
    if err != nil {
        return fmt.Errorf("select destination: %w", err)
    }
    dstBalance, err := decimal.NewFromString(dstBalanceStr)
    if err != nil {
        return fmt.Errorf("parse destination balance: %w", err)
    }

    if srcBalance.LessThan(amount) {
        return ErrInsufficientBalance
    }

    newSrc := srcBalance.Sub(amount)
    newDst := dstBalance.Add(amount)

    if _, err := tx.ExecContext(ctx,
        `UPDATE accounts SET balance = $1 WHERE account_id = $2`,
        newSrc, sourceID,
    ); err != nil {
        return fmt.Errorf("update source: %w", err)
    }

    if _, err := tx.ExecContext(ctx,
        `UPDATE accounts SET balance = $1 WHERE account_id = $2`,
        newDst, destID,
    ); err != nil {
        return fmt.Errorf("update destination: %w", err)
    }

    if _, err := tx.ExecContext(ctx,
        `INSERT INTO transactions (source_account_id, destination_account_id, amount, status)
         VALUES ($1, $2, $3, $4)`,
        sourceID, destID, amount, "COMPLETED",
    ); err != nil {
        return fmt.Errorf("insert transaction: %w", err)
    }

    if err := tx.Commit(); err != nil {
        return fmt.Errorf("commit tx: %w", err)
    }

    return nil
}
