package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/DedMoroz38/test-wallet-service/internal/apperr"
)

type balanceResp struct {
	Balance json.Number `json:"balance"`
}

type errBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errResp struct {
	Error errBody `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	var ae *apperr.AppError
	if !errors.As(err, &ae) {
		ae = apperr.TransactionFailed("internal error")
	}
	writeJSON(w, ae.HTTPStatus, errResp{Error: errBody{Code: ae.Code, Message: ae.Message}})
}

func writeBalance(w http.ResponseWriter, minor int64) {
	writeJSON(w, http.StatusOK, balanceResp{Balance: formatBalance(minor)})
}

func formatBalance(minor int64) json.Number {
	return json.Number(fmt.Sprintf("%d.%02d", minor/100, minor%100))
}
