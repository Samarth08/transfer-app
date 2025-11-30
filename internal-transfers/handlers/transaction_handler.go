package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/shopspring/decimal"

	"internal-transfers/database"
	"internal-transfers/models"
)

type TransactionHandler struct {
	TransactionRepo *database.TransactionRepository
}

func NewTransactionHandler(repo *database.TransactionRepository) *TransactionHandler {
	return &TransactionHandler{TransactionRepo: repo}
}

// RegisterRoutes registers transaction endpoints on the provided router.
func (h *TransactionHandler) RegisterRoutes(r interface {
	Post(string, http.HandlerFunc)
}) {
	r.Post("/transactions", h.CreateTransaction)
}

// POST /transactions
func (h *TransactionHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var req models.TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.SourceAccountID <= 0 || req.DestinationAccountID <= 0 {
		writeError(w, http.StatusBadRequest, "account IDs must be positive")
		return
	}

	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid amount format")
		return
	}

	if amount.LessThanOrEqual(decimal.Zero) {
		writeError(w, http.StatusBadRequest, "amount must be positive")
		return
	}

	err = h.TransactionRepo.Transfer(r.Context(), req.SourceAccountID, req.DestinationAccountID, amount)
	if err != nil {
		switch err {
		case database.ErrAccountNotFound:
			writeError(w, http.StatusNotFound, "one or both accounts not found")
		case database.ErrInsufficientBalance:
			writeError(w, http.StatusBadRequest, "insufficient balance")
		case database.ErrSameAccountTransfer:
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "failed to process transaction")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
