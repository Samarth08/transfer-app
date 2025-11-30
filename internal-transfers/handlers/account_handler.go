package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/shopspring/decimal"

	"internal-transfers/database"
	"internal-transfers/models"
)

type AccountHandler struct {
	AccountRepo *database.AccountRepository
}

func NewAccountHandler(repo *database.AccountRepository) *AccountHandler {
	return &AccountHandler{AccountRepo: repo}
}

// RegisterRoutes registers account-related endpoints on the given router.
func (h *AccountHandler) RegisterRoutes(r chi.Router) {
	r.Post("/accounts", h.CreateAccount)
	r.Get("/accounts/{accountID}", h.GetAccount)
}

// POST /accounts
func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var req models.CreateAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.AccountID <= 0 {
		writeError(w, http.StatusBadRequest, "account_id must be positive")
		return
	}

	bal, err := decimal.NewFromString(req.InitialBalance)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid initial_balance format")
		return
	}
	if bal.LessThan(decimal.Zero) {
		writeError(w, http.StatusBadRequest, "initial_balance must be >= 0")
		return
	}

	if err := h.AccountRepo.CreateAccount(r.Context(), req.AccountID, bal); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// GET /accounts/{accountID}
func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	accountIDStr := chi.URLParam(r, "accountID")
	if accountIDStr == "" {
		writeError(w, http.StatusBadRequest, "account_id is required")
		return
	}

	id, err := strconv.ParseInt(accountIDStr, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid account_id")
		return
	}

	acc, err := h.AccountRepo.GetAccount(r.Context(), id)
	if err != nil {
		switch err {
		case database.ErrAccountNotFound:
			writeError(w, http.StatusNotFound, "account not found")
		default:
			writeError(w, http.StatusInternalServerError, "failed to fetch account")
		}
		return
	}

	writeJSON(w, http.StatusOK, acc)
}
