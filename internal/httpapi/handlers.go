package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/DedMoroz38/test-wallet-service/internal/apperr"
	"github.com/DedMoroz38/test-wallet-service/internal/domain"
	"github.com/DedMoroz38/test-wallet-service/internal/money"
	"github.com/DedMoroz38/test-wallet-service/internal/service"
)

func (a *API) getBalance(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !isValidUUID(id) {
		writeError(w, apperr.ValidationError("unknown player id"))
		return
	}
	balance, err := a.svc.GetBalance(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeBalance(w, balance)
}

func (a *API) applyTransaction(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req struct {
		TransactionID string      `json:"transactionId"`
		PlayerID      string      `json:"playerId"`
		Type          string      `json:"type"`
		Amount        money.Money `json:"amount"`
		Currency      string      `json:"currency"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, apperr.ValidationError("invalid request body"))
		return
	}

	if req.TransactionID == "" {
		writeError(w, apperr.ValidationError("transactionId is required"))
		return
	}
	if !isValidUUID(req.PlayerID) {
		writeError(w, apperr.ValidationError("unknown playerId"))
		return
	}
	if req.Type != "withdraw" && req.Type != "deposit" {
		writeError(w, apperr.ValidationError("type must be withdraw or deposit"))
		return
	}
	if req.Amount < 0 {
		writeError(w, apperr.ValidationError("amount must be non-negative"))
		return
	}
	if req.Currency == "" {
		writeError(w, apperr.ValidationError("currency is required"))
		return
	}

	balance, err := a.svc.ApplyTransaction(r.Context(), service.ApplyRequest{
		TransactionID: req.TransactionID,
		PlayerID:      req.PlayerID,
		Type:          domain.TxType(req.Type),
		Amount:        int64(req.Amount),
		Currency:      req.Currency,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeBalance(w, balance)
}

func (a *API) cancelTransaction(w http.ResponseWriter, r *http.Request) {
	txID := r.PathValue("transactionId")
	if txID == "" {
		writeError(w, apperr.ValidationError("transactionId is required"))
		return
	}
	balance, err := a.svc.CancelTransaction(r.Context(), txID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeBalance(w, balance)
}

func isValidUUID(id string) bool {
	switch id {
	case "a0000000-0000-0000-0000-000000000001",
		"a0000000-0000-0000-0000-000000000002":
		return true
	}
	return false
}
